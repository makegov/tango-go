package webhooks

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const vectorTimestamp = 1700000000

func vectorDigest(secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("1700000000.{}"))
	return hex.EncodeToString(mac.Sum(nil))
}

func at(unix int64) VerifyOption {
	return WithClock(func() time.Time { return time.Unix(unix, 0) })
}

func TestTimestampedDigestSignsTimestampDotBody(t *testing.T) {
	if got, want := TimestampedDigest([]byte("{}"), "s", vectorTimestamp), vectorDigest("s"); got != want {
		t.Errorf("TimestampedDigest = %s, want %s", got, want)
	}
	if TimestampedDigest([]byte("{}"), "s", vectorTimestamp) == TimestampedDigest([]byte("{}"), "s", vectorTimestamp+1) {
		t.Error("digest does not cover the timestamp")
	}
}

func TestGenerateTimestampedOneV1PerSecretInOrder(t *testing.T) {
	got := GenerateTimestamped([]byte("{}"), time.Unix(vectorTimestamp, 0), "new", "old")
	want := "t=1700000000,v1=" + vectorDigest("new") + ",v1=" + vectorDigest("old")
	if got != want {
		t.Errorf("GenerateTimestamped = %s, want %s", got, want)
	}
}

func TestVerifyTimestampedSpecVectors(t *testing.T) {
	good := vectorDigest("s")
	cases := []struct {
		name   string
		header string
		now    int64
		want   error
	}{
		{"valid", "t=1700000000,v1=" + good, vectorTimestamp, nil},
		{"v1 before t", "v1=" + good + ",t=1700000000", vectorTimestamp, nil},
		{"rotation second v1", "t=1700000000,v1=deadbeef,v1=" + good, vectorTimestamp, nil},
		{"unknown key ignored", "t=1700000000,v0=x,v1=" + good, vectorTimestamp, nil},
		{"whitespace around elements", " t=1700000000 , v1=" + good + " ", vectorTimestamp, nil},
		{"edge of tolerance late", "t=1700000000,v1=" + good, 1700000300, nil},
		{"edge of tolerance early", "t=1700000000,v1=" + good, 1699999700, nil},
		{"stale", "t=1700000000,v1=" + good, 1700000301, ErrTimestampOutOfTolerance},
		{"future", "t=1700000000,v1=" + good, 1699999699, ErrTimestampOutOfTolerance},
		{"wrong digest", "t=1700000000,v1=deadbeef", vectorTimestamp, ErrNoMatchingSignature},
		{"no v1", "t=1700000000", vectorTimestamp, ErrMalformedSignature},
		{"no t", "v1=" + good, vectorTimestamp, ErrMalformedSignature},
		{"non-integer t", "t=abc,v1=" + good, vectorTimestamp, ErrMalformedSignature},
		{"signed t", "t=+1700000000,v1=" + good, vectorTimestamp, ErrMalformedSignature},
		{"two t", "t=1700000000,t=1700000000,v1=" + good, vectorTimestamp, ErrMalformedSignature},
		{"uppercase v1", "t=1700000000,v1=" + strings.ToUpper(good), vectorTimestamp, nil},
		{"empty", "", vectorTimestamp, ErrMissingSignature},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := VerifyTimestamped([]byte("{}"), tc.header, "s", at(tc.now))
			if !errors.Is(err, tc.want) || (tc.want == nil) != (err == nil) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if err != nil && !errors.Is(err, ErrInvalidSignature) {
				t.Errorf("%v does not match ErrInvalidSignature", err)
			}
		})
	}
}

func TestVerifyTimestampedRejectsTamperedBodyAndWrongSecret(t *testing.T) {
	header := GenerateTimestamped([]byte(`{"a":1}`), time.Unix(vectorTimestamp, 0), "s")
	if err := VerifyTimestamped([]byte(`{"a":2}`), header, "s", at(vectorTimestamp)); !errors.Is(err, ErrNoMatchingSignature) {
		t.Errorf("tampered body: err = %v", err)
	}
	if err := VerifyTimestamped([]byte(`{"a":1}`), header, "other", at(vectorTimestamp)); !errors.Is(err, ErrNoMatchingSignature) {
		t.Errorf("wrong secret: err = %v", err)
	}
}

func TestVerifyTimestampedAdditionalSecretsCoverRotation(t *testing.T) {
	header := GenerateTimestamped([]byte("{}"), time.Unix(vectorTimestamp, 0), "old")
	if err := VerifyTimestamped([]byte("{}"), header, "new", at(vectorTimestamp)); !errors.Is(err, ErrNoMatchingSignature) {
		t.Fatalf("without the old secret: err = %v", err)
	}
	if err := VerifyTimestamped([]byte("{}"), header, "new", at(vectorTimestamp), WithAdditionalSecrets("old")); err != nil {
		t.Errorf("with the old secret: err = %v", err)
	}
}

func TestVerifyTimestampedCustomTolerance(t *testing.T) {
	header := "t=1700000000,v1=" + vectorDigest("s")
	if err := VerifyTimestamped([]byte("{}"), header, "s", at(vectorTimestamp+61), WithTolerance(time.Minute)); !errors.Is(err, ErrTimestampOutOfTolerance) {
		t.Errorf("61s past a 60s tolerance: err = %v", err)
	}
	if err := VerifyTimestamped([]byte("{}"), header, "s", at(vectorTimestamp+600), WithTolerance(time.Hour)); err != nil {
		t.Errorf("600s inside an hour: err = %v", err)
	}
}

func TestVerifyTimestampedRejectsNonPositiveTolerance(t *testing.T) {
	header := "t=1700000000,v1=" + vectorDigest("s")
	for _, d := range []time.Duration{0, -time.Second} {
		err := VerifyTimestamped([]byte("{}"), header, "s", at(vectorTimestamp), WithTolerance(d))
		if !errors.Is(err, ErrInvalidTolerance) || errors.Is(err, ErrInvalidSignature) {
			t.Errorf("tolerance %v: err = %v", d, err)
		}
	}
}

func TestParseTimestamped(t *testing.T) {
	got, err := ParseTimestamped("t=1700000000,v1=AA,v2=zz,v1=bb")
	if err != nil {
		t.Fatal(err)
	}
	if got.Timestamp != vectorTimestamp || strings.Join(got.Signatures, ",") != "aa,bb" {
		t.Errorf("ParseTimestamped = %+v", got)
	}
}

func signedRequest(body []byte, headers map[string]string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req
}

func TestVerifyRequestResetsBody(t *testing.T) {
	body := []byte(`{"hello":"world"}`)
	req := signedRequest(body, map[string]string{TimestampedSignatureHeader: GenerateTimestamped(body, time.Now(), "secret")})

	got, err := VerifyRequest(req, "secret")
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	again, _ := io.ReadAll(req.Body)
	if !bytes.Equal(got, body) || !bytes.Equal(again, body) {
		t.Errorf("returned %s, r.Body re-read %s", got, again)
	}
}

func TestVerifyRequestIgnoresLegacyHeaderByDefault(t *testing.T) {
	body := []byte("{}")
	req := signedRequest(body, map[string]string{LegacySignatureHeader: Generate(body, "secret")})
	if _, err := VerifyRequest(req, "secret"); !errors.Is(err, ErrMissingSignature) {
		t.Errorf("err = %v, want ErrMissingSignature", err)
	}
}

func TestVerifyRequestLegacyFallback(t *testing.T) {
	body := []byte("{}")
	cases := []struct {
		name    string
		headers map[string]string
		secrets []string
		want    error
	}{
		{"legacy only", map[string]string{LegacySignatureHeader: Generate(body, "secret")}, nil, nil},
		{"legacy under an additional secret", map[string]string{LegacySignatureHeader: Generate(body, "old")}, []string{"old"}, nil},
		{"legacy wrong secret", map[string]string{LegacySignatureHeader: Generate(body, "other")}, nil, ErrNoMatchingSignature},
		{"legacy malformed", map[string]string{LegacySignatureHeader: "sha256=zz"}, nil, ErrMalformedSignature},
		{"neither header", map[string]string{}, nil, ErrMissingSignature},
		{"timestamped header wins over a valid legacy one", map[string]string{
			TimestampedSignatureHeader: GenerateTimestamped(body, time.Now(), "other"),
			LegacySignatureHeader:      Generate(body, "secret"),
		}, nil, ErrNoMatchingSignature},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := VerifyRequest(signedRequest(body, tc.headers), "secret", WithLegacyFallback(), WithAdditionalSecrets(tc.secrets...))
			if !errors.Is(err, tc.want) || (tc.want == nil) != (err == nil) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestVerifyRequestRejectsStaleDelivery(t *testing.T) {
	body := []byte("{}")
	req := signedRequest(body, map[string]string{TimestampedSignatureHeader: GenerateTimestamped(body, time.Now().Add(-10*time.Minute), "secret")})
	if _, err := VerifyRequest(req, "secret"); !errors.Is(err, ErrTimestampOutOfTolerance) {
		t.Errorf("err = %v, want ErrTimestampOutOfTolerance", err)
	}
}

func serveThroughMiddleware(t *testing.T, headers map[string]string, opts ...VerifyOption) (int, bool) {
	t.Helper()
	called := false
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	rec := httptest.NewRecorder()
	Middleware("secret", inner, opts...).ServeHTTP(rec, signedRequest([]byte(`{"event":"ok"}`), headers))
	return rec.Code, called
}

func TestMiddlewareRejects401(t *testing.T) {
	code, called := serveThroughMiddleware(t, nil)
	if code != http.StatusUnauthorized || called {
		t.Errorf("code = %d, inner called = %v", code, called)
	}
}

func TestMiddlewareAcceptsValid(t *testing.T) {
	header := GenerateTimestamped([]byte(`{"event":"ok"}`), time.Now(), "secret")
	code, called := serveThroughMiddleware(t, map[string]string{TimestampedSignatureHeader: header})
	if code != http.StatusNoContent || !called {
		t.Errorf("code = %d, inner called = %v", code, called)
	}
}

func TestMiddlewareLegacyFallback(t *testing.T) {
	headers := map[string]string{LegacySignatureHeader: Generate([]byte(`{"event":"ok"}`), "secret")}
	if code, _ := serveThroughMiddleware(t, headers); code != http.StatusUnauthorized {
		t.Errorf("without fallback: code = %d", code)
	}
	if code, called := serveThroughMiddleware(t, headers, WithLegacyFallback()); code != http.StatusNoContent || !called {
		t.Errorf("with fallback: code = %d, inner called = %v", code, called)
	}
}

func TestMiddlewarePanicsOnInvalidTolerance(t *testing.T) {
	defer func() {
		if r := recover(); r != ErrInvalidTolerance {
			t.Errorf("recovered %v, want ErrInvalidTolerance", r)
		}
	}()
	Middleware("secret", http.NotFoundHandler(), WithTolerance(0))
}
