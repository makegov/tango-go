package webhooks

import (
	"strings"
	"testing"
)

func TestGenerateMatchesKnownVector(t *testing.T) {
	// A known HMAC-SHA256 of "hello" with secret "shh".
	// Computed externally; locks the implementation to the canonical algorithm.
	got := Generate([]byte("hello"), "shh")
	const want = "sha256=0e396369ee043c5b6b922743631745b2249cf7cb2c4722e61e802447d5d14c70"
	if got != want {
		t.Errorf("Generate mismatch:\n got  %s\n want %s", got, want)
	}
}

func TestVerifyRoundtrip(t *testing.T) {
	body := []byte(`{"event":"contract.updated","id":"123"}`)
	header := Generate(body, "topsecret")
	if !Verify(body, header, "topsecret") {
		t.Error("expected Verify to accept a matching signature")
	}
	if Verify(body, header, "wrong-secret") {
		t.Error("Verify accepted a signature with the wrong secret")
	}
	if Verify([]byte("tampered"), header, "topsecret") {
		t.Error("Verify accepted a signature for a different body")
	}
}

func TestVerifyRejectsMalformed(t *testing.T) {
	body := []byte("body")
	cases := []string{"", "    ", "sha256=", "sha256=zzz", "md5=abc", "not-hex"}
	for _, h := range cases {
		if Verify(body, h, "s") {
			t.Errorf("Verify accepted malformed header %q", h)
		}
	}
}

func TestParseBareHexDefaultsToSha256(t *testing.T) {
	body := []byte("body")
	withPrefix := Generate(body, "s")
	bare := strings.TrimPrefix(withPrefix, SignaturePrefix)
	parsed, ok := Parse(bare)
	if !ok {
		t.Fatal("expected Parse to accept bare hex")
	}
	if parsed.Algorithm != "sha256" {
		t.Errorf("expected default alg sha256, got %q", parsed.Algorithm)
	}
	if !Verify(body, bare, "s") {
		t.Error("Verify should accept bare-hex signature")
	}
}
