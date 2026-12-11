package tango

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestListAPIKeysBuildsCorrectPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Write([]byte(`[]`))
	})
	_, _ = c.ListAPIKeys(context.Background())
	if capturedURL != "/api/api-keys/" {
		t.Errorf("URL = %q, want /api/api-keys/ with no query", capturedURL)
	}
}

func TestListAPIKeysDecodesBareArray(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[{"name":"ci","key":"abc123","created":"2026-01-02T03:04:05Z","is_active":true,"label":"x"},{"name":"old","key":"def456","created":"2025-01-02T03:04:05Z","is_active":false}]`))
	})
	keys, err := c.ListAPIKeys(context.Background())
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if len(keys) != 2 {
		t.Fatalf("len = %d, want 2", len(keys))
	}
	assertStrPtr(t, "name", keys[0].Name, "ci")
	assertStrPtr(t, "key", keys[0].Key, "abc123")
	if keys[0].Created == nil || !keys[0].Created.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Errorf("Created = %v", keys[0].Created)
	}
	if keys[0].IsActive == nil || !*keys[0].IsActive || keys[1].IsActive == nil || *keys[1].IsActive {
		t.Errorf("IsActive = %v, %v; want true, false", keys[0].IsActive, keys[1].IsActive)
	}
	if keys[0].Extra["label"] != "x" {
		t.Errorf("Extra = %#v, want label=x", keys[0].Extra)
	}
}
