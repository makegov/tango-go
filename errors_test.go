package tango

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

func TestAPIErrorErrorMethod(t *testing.T) {
	e := &APIError{StatusCode: 404, Message: "not found"}
	got := e.Error()
	if got != "tango: not found (status 404)" {
		t.Errorf("unexpected: %q", got)
	}
}

func TestAPIErrorErrorMethodNoStatus(t *testing.T) {
	e := &APIError{Message: "network failure"}
	got := e.Error()
	if got != "tango: network failure" {
		t.Errorf("unexpected: %q", got)
	}
}

func TestAPIErrorNilSafe(t *testing.T) {
	var e *APIError
	got := e.Error()
	if got != "<nil tango.APIError>" {
		t.Errorf("unexpected nil: %q", got)
	}
}

func TestAuthErrorErrorMethod(t *testing.T) {
	e := &AuthError{&APIError{StatusCode: 401, Message: "invalid key"}}
	got := e.Error()
	if got == "" {
		t.Error("expected non-empty Error()")
	}
	// Also test Unwrap
	unwrapped := e.Unwrap()
	if unwrapped == nil {
		t.Error("expected non-nil Unwrap")
	}
	var apiErr *APIError
	if !errors.As(unwrapped, &apiErr) {
		t.Error("expected Unwrap to return *APIError")
	}
}

func TestNotFoundErrorErrorMethod(t *testing.T) {
	e := &NotFoundError{&APIError{StatusCode: 404, Message: "not found"}}
	got := e.Error()
	if got == "" {
		t.Error("expected non-empty Error()")
	}
	unwrapped := e.Unwrap()
	var apiErr *APIError
	if !errors.As(unwrapped, &apiErr) {
		t.Error("expected Unwrap to return *APIError")
	}
}

func TestValidationErrorErrorMethod(t *testing.T) {
	e := &ValidationError{&APIError{StatusCode: 400, Message: "bad request"}}
	got := e.Error()
	if got == "" {
		t.Error("expected non-empty Error()")
	}
}

func TestTimeoutErrorErrorMethod(t *testing.T) {
	e := &TimeoutError{&APIError{Message: "timed out"}}
	got := e.Error()
	if got == "" {
		t.Error("expected non-empty Error()")
	}
	unwrapped := e.Unwrap()
	var apiErr *APIError
	if !errors.As(unwrapped, &apiErr) {
		t.Error("expected Unwrap to return *APIError")
	}
}

func TestRateLimitErrorUnwrap(t *testing.T) {
	e := &RateLimitError{
		APIError:   &APIError{StatusCode: 429, Message: "rate limited"},
		RetryAfter: 5,
		LimitType:  "burst",
	}
	got := e.Error()
	if got == "" {
		t.Error("expected non-empty Error()")
	}
	unwrapped := e.Unwrap()
	var apiErr *APIError
	if !errors.As(unwrapped, &apiErr) {
		t.Error("expected Unwrap to return *APIError")
	}
}

func TestIsRetryableNonAPIError(t *testing.T) {
	// A plain Go error (not *APIError) should not be retryable
	err := errors.New("some other error")
	if IsRetryable(err) {
		t.Error("expected non-APIError to not be retryable")
	}
}

// Regression: callers should be able to errors.As through *APIError.Cause
// to identify the underlying transport/decode failure (F5 from the
// verifier's audit).
func TestAPIErrorUnwrapsCause(t *testing.T) {
	root := errors.New("kaboom")
	apiErr := &APIError{Message: "decode response", Cause: root}

	if !errors.Is(apiErr, root) {
		t.Error("errors.Is should match the Cause")
	}

	// Same traversal through a typed wrapper (404).
	wrapped := &NotFoundError{&APIError{StatusCode: 404, Message: "x", Cause: root}}
	if !errors.Is(wrapped, root) {
		t.Error("errors.Is should traverse *NotFoundError -> *APIError -> Cause")
	}
}

func TestAPIErrorUnwrapNilSafe(t *testing.T) {
	var e *APIError
	if got := e.Unwrap(); got != nil {
		t.Errorf("nil *APIError.Unwrap() should return nil, got %v", got)
	}
	noCause := &APIError{Message: "x"}
	if got := noCause.Unwrap(); got != nil {
		t.Errorf("*APIError with no Cause should Unwrap to nil, got %v", got)
	}
}

func TestErrorBodiesAsTheAPISendsThem(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		body       string
		wantType   any
		wantDetail string
		wantCode   string
		wantIssues []Issue
	}{
		{
			name:       "unknown query param",
			status:     400,
			body:       `{"error":"Unknown query parameter: 'awarding_agnecy'. Did you mean: 'awarding_agnecy' -> 'awarding_agency'?"}`,
			wantType:   &ValidationError{},
			wantDetail: "Unknown query parameter: 'awarding_agnecy'. Did you mean: 'awarding_agnecy' -> 'awarding_agency'?",
			wantIssues: []Issue{},
		},
		{
			name:       "shape error",
			status:     400,
			body:       `{"error":"Invalid shape","issues":[{"path":"recipient.uei_typo","reason":"unknown_field"}],"available_fields":{"fields":["award_date","key","piid","recipient"],"expands":{"recipient":{"fields":["display_name","uei"],"expands":{},"wildcard_fields":false}},"wildcard_fields":false}}`,
			wantType:   &ValidationError{},
			wantDetail: "Invalid shape",
			wantIssues: []Issue{{Path: "recipient.uei_typo", Reason: "unknown_field"}},
		},
		{
			name:       "tier gate",
			status:     403,
			body:       `{"error":"This endpoint requires Small tier or above. Your current tier is Free.","code":"tier_required","required_tier":"Small","current_tier":"Free","upgrade_url":"https://docs.makegov.com/getting-started/pricing/"}`,
			wantType:   &APIError{},
			wantDetail: "This endpoint requires Small tier or above. Your current tier is Free.",
			wantCode:   "tier_required",
			wantIssues: []Issue{},
		},
		{
			name:       "throttled",
			status:     429,
			body:       `{"detail":"Rate limit exceeded for daily. Please try again in 16 hours, 58 minutes.","wait_in_seconds":61080}`,
			wantType:   &RateLimitError{},
			wantDetail: "Rate limit exceeded for daily. Please try again in 16 hours, 58 minutes.",
			wantIssues: []Issue{},
		},
		{
			name:       "not found",
			status:     404,
			body:       `{"error":"No result found matching your query for entity."}`,
			wantType:   &NotFoundError{},
			wantDetail: "No result found matching your query for entity.",
			wantIssues: []Issue{},
		},
		{
			name:       "non-JSON body",
			status:     502,
			body:       `<html>Bad Gateway</html>`,
			wantType:   &APIError{},
			wantIssues: []Issue{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				w.Write([]byte(tc.body))
			}, WithRetries(0))
			_, err := c.ListAgencies(context.Background(), nil)
			if reflect.TypeOf(err) != reflect.TypeOf(tc.wantType) {
				t.Fatalf("error is %T, want %T: %v", err, tc.wantType, err)
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if apiErr.Detail != tc.wantDetail || apiErr.Code != tc.wantCode {
				t.Errorf("Detail=%q Code=%q, want %q %q", apiErr.Detail, apiErr.Code, tc.wantDetail, tc.wantCode)
			}
			if !reflect.DeepEqual(apiErr.Issues, tc.wantIssues) {
				t.Errorf("Issues = %#v, want %#v", apiErr.Issues, tc.wantIssues)
			}
		})
	}
}

func TestErrorCodeReadsAnIntegerAsItsDecimalString(t *testing.T) {
	if got := errorCode(float64(400)); got != "400" {
		t.Errorf("errorCode(400) = %q", got)
	}
}
