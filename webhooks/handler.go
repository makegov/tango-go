package webhooks

import (
	"bytes"
	"errors"
	"io"
	"net/http"
)

// ErrInvalidSignature is what every verification failure matches under errors.Is; the Err*Signature and ErrTimestampOutOfTolerance values name the cause.
var ErrInvalidSignature = errors.New("tango/webhooks: invalid signature")

// VerifyRequest verifies the request's X-Tango-Webhook-Signature and returns the raw body, leaving r.Body reset for downstream handlers.
// A failure matches ErrInvalidSignature under errors.Is, or is the read error; VerifyRequest never writes a response.
// WithLegacyFallback also accepts the deprecated X-Tango-Signature when the timestamped header is absent.
//
// Typical usage in a handler:
//
//	body, err := webhooks.VerifyRequest(r, secret)
//	if err != nil {
//	    http.Error(w, "invalid signature", http.StatusUnauthorized)
//	    return
//	}
//	// decode body, process delivery, ...
func VerifyRequest(r *http.Request, secret string, opts ...VerifyOption) ([]byte, error) {
	cfg, err := newVerifyConfig(opts)
	if err != nil {
		return nil, err
	}
	return cfg.verifyRequest(r, secret)
}

func (c verifyConfig) verifyRequest(r *http.Request, secret string) ([]byte, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))

	header := r.Header.Get(TimestampedSignatureHeader)
	if header == "" && c.legacyFallback {
		err = c.verifyLegacy(body, r.Header.Get(LegacySignatureHeader), secret)
	} else {
		err = c.verifyTimestamped(body, header, secret)
	}
	if err != nil {
		return nil, err
	}
	return body, nil
}

// Middleware wraps next so a request whose signature fails VerifyRequest gets 401 before reaching next; the verified body is left readable on r.Body.
// It panics on an invalid option, such as a non-positive WithTolerance, so a misconfigured receiver fails at startup.
func Middleware(secret string, next http.Handler, opts ...VerifyOption) http.Handler {
	cfg, err := newVerifyConfig(opts)
	if err != nil {
		panic(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := cfg.verifyRequest(r, secret); err != nil {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
