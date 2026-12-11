package tango

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// APIError is the base error type returned by the SDK for any HTTP-layer
// failure. Specific error types embed *APIError, so callers can use
// errors.As(err, &tango.AuthError{}) for the specific cases, or
// errors.As(err, &tango.APIError{}) for the catch-all.
type APIError struct {
	// StatusCode is the HTTP status code, or 0 for transport-level errors
	// (timeouts, DNS, connection refused).
	StatusCode int

	// Message is a human-readable description.
	Message string

	// ResponseData is the decoded JSON body of the error response, when
	// present. It is typed as any because the server returns a mix of
	// shapes (object, array, string, null).
	ResponseData any

	// Detail is the API's own explanation of the failure: the body's detail, else its error, the key most 4xx bodies use; empty when the body has neither.
	Detail string

	// Code is the API's machine-readable error code, such as "tier_required"; empty when the body has none, as most do.
	// An integer code reads as its decimal string ("400").
	Code string

	// Issues lists the body's structured issues; empty (never nil) on a response error that carried none.
	// The API sends them only on a shape error, with Path and Reason set.
	Issues []Issue

	// Cause is the underlying error, if any (e.g. a *json.SyntaxError
	// from a malformed response body or a *net.OpError from a network
	// failure). Preserved so callers can errors.As/Is through it.
	Cause error

	// transport marks a failure in transit, after the request left the client, which IsRetryable retries even without a status.
	transport bool
	// retryAfter is a 5xx response's Retry-After, which the retry loop waits instead of its own backoff.
	retryAfter time.Duration
}

// Issue is one structured problem the API found with a request, from an error body's issues list.
// The API fills only Path and Reason; Location, Expected, Received, and Suggestion stay empty until it sends them.
type Issue struct {
	// Path is the parameter, shape path, or body field the issue is about, as the caller sent it ("$" for the whole shape).
	Path string
	// Location is where Path lives: "query", "shape", or "body"; empty when the API didn't say.
	Location string
	// Reason is the machine-readable cause, such as "unknown_field" or "parse_error (...)".
	Reason string
	// Expected describes what the API would accept, as a string or a list of choices; nil when absent.
	Expected any
	// Received is the value the API rejected; nil when absent.
	Received any
	// Suggestion is the API's did-you-mean for Path; empty when it has none.
	Suggestion string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil tango.APIError>"
	}
	if e.StatusCode != 0 {
		return fmt.Sprintf("tango: %s (status %d)", e.Message, e.StatusCode)
	}
	return "tango: " + e.Message
}

// Unwrap returns the underlying cause, if any, so errors.Is / errors.As
// can traverse to wrapped errors (e.g. *json.SyntaxError).
func (e *APIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// AuthError is raised on HTTP 401.
type AuthError struct{ *APIError }

// Error implements the error interface.
func (e *AuthError) Error() string { return e.APIError.Error() }

// Unwrap returns the embedded *APIError so errors.As / errors.Is can
// traverse to the base error type.
func (e *AuthError) Unwrap() error { return e.APIError }

// NotFoundError is raised on HTTP 404.
type NotFoundError struct{ *APIError }

// Error implements the error interface.
func (e *NotFoundError) Error() string { return e.APIError.Error() }

// Unwrap returns the embedded *APIError so errors.As / errors.Is can
// traverse to the base error type.
func (e *NotFoundError) Unwrap() error { return e.APIError }

// ValidationError is raised on HTTP 400 (or other client-supplied invalid
// input that the SDK rejects locally).
type ValidationError struct{ *APIError }

// Error implements the error interface.
func (e *ValidationError) Error() string { return e.APIError.Error() }

// Unwrap returns the embedded *APIError so errors.As / errors.Is can
// traverse to the base error type.
func (e *ValidationError) Unwrap() error { return e.APIError }

// RateLimitError is raised on HTTP 429.
type RateLimitError struct {
	*APIError
	// RetryAfter is the server's wait before the request can succeed, in seconds: the body's wait_in_seconds, else the Retry-After header.
	// It is never capped, so a daily lockout reports hours; the client retries a 429 itself only when this is 10 seconds or less.
	// 0 when the server sent neither.
	RetryAfter int
	// LimitType is which limit was hit: "daily" or "burst" for the account's own caps, or "premium_daily" for a premium endpoint's per-scope daily budget.
	// It comes from the X-RateLimit-Type header when the server sends one, otherwise from the rate named in the 429 body's detail ("Rate limit exceeded for daily. ...").
	// Empty when neither names a limit the SDK recognizes.
	LimitType string
}

// The API names the tripped rate in its 429 detail: "Rate limit exceeded for daily. Please try again in 16 hours, 58 minutes."
var (
	rateNamePattern  = regexp.MustCompile(`(?i)exceeded for ([\w-]+)`)
	dailyWordPattern = regexp.MustCompile(`\bdaily\b`)
	burstWordPattern = regexp.MustCompile(`\bburst\b`)
)

// limitTypeFromBody returns "daily", "burst", or "premium_daily" from a decoded 429 body's detail, or "" when it names none of them.
func limitTypeFromBody(data any) string {
	obj, ok := data.(map[string]any)
	if !ok {
		return ""
	}
	detail, ok := obj["detail"].(string)
	if !ok || detail == "" {
		return ""
	}
	if m := rateNamePattern.FindStringSubmatch(detail); m != nil {
		switch name := strings.ToLower(m[1]); name {
		case "daily", "burst", "premium_daily":
			return name
		}
		return ""
	}
	// Whole words only: "minute" and "day" also appear in the wait text ("9 hours, 14 minutes"), so they can't name the limit.
	lower := strings.ToLower(detail)
	switch {
	case dailyWordPattern.MatchString(lower):
		return "daily"
	case burstWordPattern.MatchString(lower):
		return "burst"
	}
	return ""
}

// Error implements the error interface.
func (e *RateLimitError) Error() string { return e.APIError.Error() }

// Unwrap returns the embedded *APIError so errors.As / errors.Is can
// traverse to the base error type.
func (e *RateLimitError) Unwrap() error { return e.APIError }

// TimeoutError is raised when a request exceeds the configured timeout.
// StatusCode is 0.
type TimeoutError struct{ *APIError }

// Error implements the error interface.
func (e *TimeoutError) Error() string { return e.APIError.Error() }

// Unwrap returns the embedded *APIError so errors.As / errors.Is can
// traverse to the base error type.
func (e *TimeoutError) Unwrap() error { return e.APIError }

// IsRetryable reports whether a GET should be retried after err: a timeout, a transport failure after sending, a 408 or 5xx, or a 429 with RetryAfter ≤ 10s.
// An error raised before the request was sent (an unbuildable URL or body) is not retryable.
// The client retries only GET and HEAD; IsRetryable is exported for callers that drive their own retry policy.
func IsRetryable(err error) bool {
	var rle *RateLimitError
	if errors.As(err, &rle) {
		return time.Duration(rle.RetryAfter)*time.Second <= maxBackoff
	}
	var te *TimeoutError
	if errors.As(err, &te) {
		return true
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	if apiErr.transport {
		return true
	}
	return apiErr.StatusCode == 408 || apiErr.StatusCode == 429 || (apiErr.StatusCode >= 500 && apiErr.StatusCode < 600)
}
