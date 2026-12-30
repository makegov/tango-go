package tango

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxBackoff       = 10 * time.Second
	apiKeyHeader     = "X-API-KEY"
	rateLimitRemHdr  = "X-RateLimit-Remaining"
	rateLimitLimHdr  = "X-RateLimit-Limit"
	rateLimitRsetHdr = "X-RateLimit-Reset"
	rateLimitTypeHdr = "X-RateLimit-Type"
	retryAfterHdr    = "Retry-After"
)

// RateLimitInfo is a snapshot of the rate-limit headers from the most
// recent response. Mirrors Python's RateLimitInfo dataclass.
type RateLimitInfo struct {
	Remaining  int    // -1 when header was absent or unparseable
	Limit      int    // -1 when absent
	ResetIn    int    // seconds; -1 when absent
	RetryAfter int    // seconds; -1 when absent
	LimitType  string // empty when absent
}

// rateLimitState is the mutable snapshot kept on the client.
type rateLimitState struct {
	mu      sync.RWMutex
	info    *RateLimitInfo
	headers http.Header
}

func (s *rateLimitState) set(info *RateLimitInfo, headers http.Header) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.info = info
	s.headers = headers
}

func (s *rateLimitState) get() (*RateLimitInfo, http.Header) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.info, s.headers
}

func parseIntHeader(h http.Header, key string) int {
	v := h.Get(key)
	if v == "" {
		return -1
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return -1
	}
	return n
}

func parseRateLimit(h http.Header) *RateLimitInfo {
	return &RateLimitInfo{
		Remaining:  parseIntHeader(h, rateLimitRemHdr),
		Limit:      parseIntHeader(h, rateLimitLimHdr),
		ResetIn:    parseIntHeader(h, rateLimitRsetHdr),
		RetryAfter: parseIntHeader(h, retryAfterHdr),
		LimitType:  h.Get(rateLimitTypeHdr),
	}
}

// parseRetryAfter returns the Retry-After delay, from either delta-seconds or an HTTP date; 0 when the header is absent, unparseable, or in the past.
func parseRetryAfter(h http.Header) time.Duration {
	raw := strings.TrimSpace(h.Get(retryAfterHdr))
	if raw == "" {
		return 0
	}
	if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
		return time.Duration(n) * time.Second
	}
	if t, err := http.ParseTime(raw); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

// rateLimitWait returns a 429's wait in whole seconds: the body's wait_in_seconds, else Retry-After, rounded up; 0 when neither says.
func rateLimitWait(data any, h http.Header) int {
	if obj, ok := data.(map[string]any); ok {
		if n, ok := obj["wait_in_seconds"].(float64); ok && n >= 0 {
			return int(math.Ceil(n))
		}
	}
	return int(math.Ceil(parseRetryAfter(h).Seconds()))
}

// requestSpec is the input to (*Client).do.
type requestSpec struct {
	method string
	path   string
	query  url.Values
	body   any

	// preset is the route's default shape, sent as shape under DefaultShapeModeMinimal when query carries none; "" for a route without one.
	preset string

	// noRedirect stops the client at a 3xx and returns its Location header as the body instead of following it.
	noRedirect bool
	// respHeader, when set, receives the headers of the successful response, so a caller can read them without racing other requests on the shared client.
	respHeader *http.Header
}

// do executes one HTTP request, retrying a GET or HEAD whose failure IsRetryable, and returns the raw response body.
func (c *Client) do(ctx context.Context, spec requestSpec) ([]byte, error) {
	if c.cfg.err != nil {
		return nil, c.cfg.err
	}
	if err := checkPath(spec.path); err != nil {
		return nil, err
	}
	spec.query = c.withPreset(spec.query, spec.preset)
	maxAttempts := 1
	if spec.method == http.MethodGet || spec.method == http.MethodHead {
		maxAttempts += c.cfg.retries
	}
	for attempt := 0; ; attempt++ {
		body, err := c.attempt(ctx, spec)
		if err == nil {
			return body, nil
		}
		if attempt+1 >= maxAttempts || !IsRetryable(err) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(c.retryWait(err, attempt)):
		}
	}
}

// withPreset returns q with shape set to the route's preset when the client's DefaultShapeMode sends presets and q has no shape of its own.
func (c *Client) withPreset(q url.Values, preset string) url.Values {
	if preset == "" || c.cfg.defaultShapeMode == DefaultShapeModeAPIDefault || q.Has("shape") {
		return q
	}
	out := maps.Clone(q)
	if out == nil {
		out = url.Values{}
	}
	out.Set("shape", preset)
	return out
}

// retryWait picks the pause before the next attempt: the server's own wait when it sent one, else exponential backoff, never past maxBackoff.
func (c *Client) retryWait(err error, attempt int) time.Duration {
	var rle *RateLimitError
	if errors.As(err, &rle) && rle.RetryAfter > 0 {
		return min(time.Duration(rle.RetryAfter)*time.Second, maxBackoff)
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.retryAfter > 0 {
		return min(apiErr.retryAfter, maxBackoff)
	}
	return min(c.cfg.retryBackoff*(1<<attempt), maxBackoff)
}

func (c *Client) attempt(ctx context.Context, spec requestSpec) ([]byte, error) {
	full, err := c.buildURL(spec.path, spec.query)
	if err != nil {
		return nil, &APIError{Message: "build url", Cause: err}
	}

	var bodyReader io.Reader
	if spec.body != nil {
		jsonBody, err := json.Marshal(spec.body)
		if err != nil {
			return nil, &APIError{Message: "encode body", Cause: err}
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	reqCtx := ctx
	var cancel context.CancelFunc
	if c.cfg.timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, c.cfg.timeout)
		defer cancel()
	}

	req, err := http.NewRequestWithContext(reqCtx, spec.method, full, bodyReader)
	if err != nil {
		return nil, &APIError{Message: "build request", Cause: err}
	}

	req.Header.Set("Accept", "application/json")
	if spec.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cfg.apiKey != "" {
		req.Header.Set(apiKeyHeader, c.cfg.apiKey)
	}
	if c.cfg.userAgent != "" {
		req.Header.Set("User-Agent", c.cfg.userAgent)
	}

	hc := c.cfg.httpClient
	if spec.noRedirect {
		stopAtRedirect := *hc
		stopAtRedirect.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		hc = &stopAtRedirect
	}

	resp, err := hc.Do(req)
	if err != nil {
		// Timeout vs other transport failure.
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(reqCtx.Err(), context.DeadlineExceeded) {
			return nil, &TimeoutError{&APIError{
				Message:   fmt.Sprintf("request timed out after %s", c.cfg.timeout),
				transport: true,
			}}
		}
		if errors.Is(err, context.Canceled) {
			return nil, ctx.Err()
		}
		return nil, &APIError{Message: "request failed", Cause: err, transport: true}
	}
	defer func() { _ = resp.Body.Close() }()

	raw, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return nil, &APIError{StatusCode: resp.StatusCode, Message: "read body", Cause: readErr, transport: true}
	}

	// Snapshot rate-limit / response headers for observability.
	c.rateLimit.set(parseRateLimit(resp.Header), resp.Header.Clone())

	if spec.noRedirect && resp.StatusCode >= 300 && resp.StatusCode < 400 {
		location := resp.Header.Get("Location")
		if location == "" {
			return nil, &APIError{StatusCode: resp.StatusCode, Message: "redirect response has no Location header"}
		}
		return []byte(location), nil
	}
	if spec.noRedirect && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Message: "expected a redirect, got a success response"}
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if spec.respHeader != nil {
			*spec.respHeader = resp.Header.Clone()
		}
		// Some endpoints (DELETE) return empty bodies — that's fine.
		return raw, nil
	}

	// Try to decode an error body. Server may return any JSON-y shape.
	var decoded any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &decoded)
	}

	base := newResponseError(resp.StatusCode, decoded)
	switch resp.StatusCode {
	case 401:
		base.Message = "invalid API key or authentication required"
		return nil, &AuthError{base}
	case 404:
		base.Message = "resource not found"
		return nil, &NotFoundError{base}
	case 400:
		base.Message = extractValidationMessage(decoded)
		return nil, &ValidationError{base}
	case 429:
		base.Message = "rate limit exceeded"
		limitType := resp.Header.Get(rateLimitTypeHdr)
		if limitType == "" {
			limitType = limitTypeFromBody(decoded)
		}
		return nil, &RateLimitError{
			APIError:   base,
			RetryAfter: rateLimitWait(decoded, resp.Header),
			LimitType:  limitType,
		}
	default:
		base.Message = fmt.Sprintf("API request failed with status %d", resp.StatusCode)
		if reason := errorReason(decoded); reason != "" {
			base.Message += ": " + reason
		}
		if resp.StatusCode >= 500 {
			base.retryAfter = parseRetryAfter(resp.Header)
		}
		return nil, base
	}
}

// newResponseError builds the *APIError for a non-2xx response from its body's detail (else error), code, and issues.
func newResponseError(status int, decoded any) *APIError {
	e := &APIError{StatusCode: status, ResponseData: decoded, Issues: []Issue{}}
	obj, ok := decoded.(map[string]any)
	if !ok {
		return e
	}
	e.Detail = bodyString(obj, "detail", "error")
	e.Code = errorCode(obj["code"])
	issues, _ := obj["issues"].([]any)
	for _, raw := range issues {
		if item, ok := raw.(map[string]any); ok {
			e.Issues = append(e.Issues, issueFromMap(item))
		}
	}
	return e
}

// bodyString returns the first of keys whose value in obj is a non-empty string, or "".
func bodyString(obj map[string]any, keys ...string) string {
	for _, key := range keys {
		if s, ok := obj[key].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

// errorCode reads a body's code, which most views send as a string and some as the integer HTTP status.
func errorCode(v any) string {
	switch c := v.(type) {
	case string:
		return c
	case float64:
		return strconv.FormatFloat(c, 'f', -1, 64)
	}
	return ""
}

func issueFromMap(m map[string]any) Issue {
	str := func(k string) string {
		s, _ := m[k].(string)
		return s
	}
	return Issue{
		Path:       str("path"),
		Location:   str("location"),
		Reason:     str("reason"),
		Expected:   m["expected"],
		Received:   m["received"],
		Suggestion: str("suggestion"),
	}
}

// errorReason returns the server's own explanation from an error body, e.g. why a 403 refused the request, or "" when it has none.
func errorReason(data any) string {
	obj, ok := data.(map[string]any)
	if !ok {
		return ""
	}
	return bodyString(obj, "detail", "error", "message")
}

// buildURL resolves a path against baseURL and appends query params.
func (c *Client) buildURL(path string, q url.Values) (string, error) {
	base := strings.TrimRight(c.cfg.baseURL, "/")
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u, err := url.Parse(base + path)
	if err != nil {
		return "", err
	}
	if len(q) > 0 {
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

// extractValidationMessage pulls a useful error string out of a 400 body.
// The Tango API surfaces validation errors in a handful of shapes:
//
//   - {"detail": "..."} or {"message": "..."} or {"error": "..."}
//     (DRF / generic envelope)
//   - {"<field>": ["..."]} (DRF field-error array, one or more keys)
//   - {"<field>": "..."} (single-string field error)
//
// Iteration over field-keyed shapes uses sorted keys so the surfaced
// message is deterministic for any given body — Go's map iteration is
// randomized, so naive walks would yield different errors across runs.
func extractValidationMessage(data any) string {
	const fallback = "invalid request parameters"
	obj, ok := data.(map[string]any)
	if !ok {
		return fallback
	}
	// Envelope keys first, in explicit priority order.
	for _, key := range []string{"detail", "message", "error"} {
		if s, ok := obj[key].(string); ok && s != "" {
			return "invalid request parameters: " + s
		}
	}
	// Field-error shape — walk keys in sorted order for determinism.
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		switch t := obj[k].(type) {
		case []any:
			if len(t) > 0 {
				if s, ok := t[0].(string); ok && s != "" {
					return "invalid request parameters: " + s
				}
			}
		case string:
			if t != "" {
				return "invalid request parameters: " + t
			}
		}
	}
	return fallback
}
