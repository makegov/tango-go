package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

const (
	// TimestampedSignatureHeader is the header Tango signs every delivery with: "t=<unix seconds>,v1=<hex>[,v1=<hex>]".
	TimestampedSignatureHeader = "X-Tango-Webhook-Signature"

	// LegacySignatureHeader is the deprecated body-only "sha256=<hex>" header Tango still sends alongside TimestampedSignatureHeader.
	LegacySignatureHeader = "X-Tango-Signature"

	// DefaultTolerance is how far a delivery's timestamp may sit from the receiver's clock, in either direction, before it is rejected.
	DefaultTolerance = 300 * time.Second
)

// signatureError is a specific verification failure that still matches ErrInvalidSignature under errors.Is.
type signatureError struct{ msg string }

func (e *signatureError) Error() string { return e.msg }

// Is makes every specific failure match ErrInvalidSignature under errors.Is.
func (e *signatureError) Is(target error) bool { return target == ErrInvalidSignature }

// Each of these fails verification and matches ErrInvalidSignature under errors.Is.
var (
	// ErrMissingSignature means the request carries no signature header to verify.
	ErrMissingSignature error = &signatureError{"tango/webhooks: missing signature header"}
	// ErrMalformedSignature means the header has no integer t or no v1 value.
	ErrMalformedSignature error = &signatureError{"tango/webhooks: malformed signature header"}
	// ErrTimestampOutOfTolerance means t is further from now than the tolerance, so the delivery is stale or future-dated.
	ErrTimestampOutOfTolerance error = &signatureError{"tango/webhooks: signature timestamp outside tolerance"}
	// ErrNoMatchingSignature means no v1 value matches any configured secret.
	ErrNoMatchingSignature error = &signatureError{"tango/webhooks: no matching signature"}
)

// ErrInvalidTolerance is returned when WithTolerance is given zero or a negative duration; it is a caller error, not a verification failure.
var ErrInvalidTolerance = errors.New("tango/webhooks: tolerance must be positive")

// VerifyOption configures VerifyTimestamped, VerifyRequest, and Middleware.
type VerifyOption func(*verifyConfig)

type verifyConfig struct {
	tolerance      time.Duration
	now            func() time.Time
	extraSecrets   []string
	legacyFallback bool
}

func newVerifyConfig(opts []VerifyOption) (verifyConfig, error) {
	cfg := verifyConfig{tolerance: DefaultTolerance, now: time.Now}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.tolerance <= 0 {
		return cfg, ErrInvalidTolerance
	}
	return cfg, nil
}

// WithTolerance sets how far t may be from now; the default is DefaultTolerance, and zero or less makes verification return ErrInvalidTolerance.
func WithTolerance(d time.Duration) VerifyOption {
	return func(c *verifyConfig) { c.tolerance = d }
}

// WithClock replaces time.Now as the verifier's clock.
func WithClock(now func() time.Time) VerifyOption {
	return func(c *verifyConfig) { c.now = now }
}

// WithAdditionalSecrets also accepts these secrets, so a receiver holding the old and new secret verifies across a rotation.
func WithAdditionalSecrets(secrets ...string) VerifyOption {
	return func(c *verifyConfig) { c.extraSecrets = append(c.extraSecrets, secrets...) }
}

// WithLegacyFallback makes VerifyRequest and Middleware verify the deprecated X-Tango-Signature header when X-Tango-Webhook-Signature is absent.
// That header carries no timestamp, so accepting it lets a captured delivery be replayed indefinitely.
func WithLegacyFallback() VerifyOption {
	return func(c *verifyConfig) { c.legacyFallback = true }
}

// TimestampedSignature is the decomposed form of an X-Tango-Webhook-Signature header.
type TimestampedSignature struct {
	Timestamp  int64    // Unix seconds at which Tango built the request
	Signatures []string // every v1 value, in header order
}

// ParseTimestamped decomposes an X-Tango-Webhook-Signature value by key, ignoring keys other than t and v1.
// It returns ErrMissingSignature for an empty header, and ErrMalformedSignature unless there is exactly one integer t and at least one v1.
// Signatures holds each v1 lowercased.
func ParseTimestamped(header string) (TimestampedSignature, error) {
	if strings.TrimSpace(header) == "" {
		return TimestampedSignature{}, ErrMissingSignature
	}
	var parsed TimestampedSignature
	haveTimestamp := false
	for _, part := range strings.Split(header, ",") {
		key, value, _ := strings.Cut(strings.TrimSpace(part), "=")
		switch key {
		case "t":
			ts, ok := parseUnixSeconds(value)
			if !ok || haveTimestamp {
				return TimestampedSignature{}, ErrMalformedSignature
			}
			parsed.Timestamp, haveTimestamp = ts, true
		case "v1":
			parsed.Signatures = append(parsed.Signatures, strings.ToLower(value))
		}
	}
	if !haveTimestamp || len(parsed.Signatures) == 0 {
		return TimestampedSignature{}, ErrMalformedSignature
	}
	return parsed, nil
}

// parseUnixSeconds accepts only ASCII digits, so a signed or padded t is malformed rather than coerced.
func parseUnixSeconds(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil
}

// TimestampedDigest returns the lowercase hex HMAC-SHA256 of "<timestamp>." + body keyed by secret, one v1 value.
func TimestampedDigest(body []byte, secret string, timestamp int64) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10) + "."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// GenerateTimestamped returns an X-Tango-Webhook-Signature value for body signed at `at`, with one v1 per secret in order, for testing a receiver.
func GenerateTimestamped(body []byte, at time.Time, secrets ...string) string {
	ts := at.Unix()
	var b strings.Builder
	b.WriteString("t=")
	b.WriteString(strconv.FormatInt(ts, 10))
	for _, secret := range secrets {
		b.WriteString(",v1=")
		b.WriteString(TimestampedDigest(body, secret, ts))
	}
	return b.String()
}

// VerifyTimestamped checks an X-Tango-Webhook-Signature value against the raw body.
// It succeeds when t is within the tolerance of now and any v1 matches secret or a WithAdditionalSecrets secret, compared in constant time.
// Failures match ErrInvalidSignature under errors.Is; a non-positive WithTolerance returns ErrInvalidTolerance.
func VerifyTimestamped(body []byte, header, secret string, opts ...VerifyOption) error {
	cfg, err := newVerifyConfig(opts)
	if err != nil {
		return err
	}
	return cfg.verifyTimestamped(body, header, secret)
}

func (c verifyConfig) secrets(secret string) []string {
	return append([]string{secret}, c.extraSecrets...)
}

func (c verifyConfig) verifyTimestamped(body []byte, header, secret string) error {
	parsed, err := ParseTimestamped(header)
	if err != nil {
		return err
	}
	skew := c.now().Sub(time.Unix(parsed.Timestamp, 0))
	if skew > c.tolerance || skew < -c.tolerance {
		return ErrTimestampOutOfTolerance
	}
	for _, s := range c.secrets(secret) {
		expected := []byte(TimestampedDigest(body, s, parsed.Timestamp))
		for _, candidate := range parsed.Signatures {
			if hmac.Equal(expected, []byte(candidate)) {
				return nil
			}
		}
	}
	return ErrNoMatchingSignature
}

func (c verifyConfig) verifyLegacy(body []byte, header, secret string) error {
	if strings.TrimSpace(header) == "" {
		return ErrMissingSignature
	}
	if _, ok := Parse(header); !ok {
		return ErrMalformedSignature
	}
	for _, s := range c.secrets(secret) {
		if Verify(body, header, s) {
			return nil
		}
	}
	return ErrNoMatchingSignature
}
