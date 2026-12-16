// Package webhooks verifies the signatures Tango puts on webhook deliveries.
//
// Tango signs each delivery with X-Tango-Webhook-Signature, "t=<unix>,v1=<hex>[,v1=<hex>]", each v1 the HMAC-SHA256 of "<t>." + raw body.
// VerifyTimestamped, VerifyRequest, and Middleware check it; the deprecated body-only X-Tango-Signature is still sent and verified by Verify.
// Always verify the raw request body: re-serializing parsed JSON produces a different signature.
package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const (
	// SignatureHeader names the legacy X-Tango-Signature header.
	//
	// Deprecated: verify TimestampedSignatureHeader; LegacySignatureHeader names this header.
	SignatureHeader = LegacySignatureHeader

	// SignaturePrefix is the algorithm prefix on the legacy header value.
	SignaturePrefix = "sha256="
)

// Generate returns the legacy X-Tango-Signature value for body+secret, such as "sha256=4f3c1a…".
//
// Deprecated: use GenerateTimestamped.
func Generate(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return SignaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

// ParsedSignature is the decomposed form of a legacy X-Tango-Signature header.
type ParsedSignature struct {
	Algorithm string // always "sha256" today
	Signature string // lowercase hex digest
}

// Parse decomposes an X-Tango-Signature header value. Accepts both the
// canonical "sha256=<hex>" form and a bare hex string (legacy), in which
// case Algorithm defaults to "sha256". Returns false for empty,
// malformed, or non-hex inputs.
//
// Deprecated: use ParseTimestamped.
func Parse(header string) (ParsedSignature, bool) {
	stripped := strings.TrimSpace(header)
	if stripped == "" {
		return ParsedSignature{}, false
	}

	var alg, sig string
	if i := strings.Index(stripped, "="); i > 0 {
		alg = strings.ToLower(stripped[:i])
		sig = stripped[i+1:]
	} else {
		alg = "sha256"
		sig = stripped
	}

	if sig == "" {
		return ParsedSignature{}, false
	}
	if !isHex(sig) {
		return ParsedSignature{}, false
	}
	return ParsedSignature{Algorithm: alg, Signature: strings.ToLower(sig)}, true
}

// Verify reports whether header is a valid legacy X-Tango-Signature for body+secret.
// Returns false for absent, malformed, or mismatched headers — never panics.
// Comparison is constant-time via crypto/hmac.Equal.
// The legacy header has no timestamp, so a captured delivery verifies forever, and Tango signs it with the current secret only, even during a rotation.
//
// Deprecated: use VerifyTimestamped.
func Verify(body []byte, header, secret string) bool {
	parsed, ok := Parse(header)
	if !ok {
		return false
	}
	if parsed.Algorithm != "sha256" {
		return false
	}
	expectedHex := strings.TrimPrefix(Generate(body, secret), SignaturePrefix)
	if len(expectedHex) != len(parsed.Signature) {
		return false
	}
	expected, err := hex.DecodeString(expectedHex)
	if err != nil {
		return false
	}
	actual, err := hex.DecodeString(parsed.Signature)
	if err != nil {
		return false
	}
	return hmac.Equal(expected, actual)
}

func isHex(s string) bool {
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}
