package tango

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// ListWebhookEventTypes
// ---------------------------------------------------------------------------

func TestListWebhookEventTypesBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"event_types":[]}`))
	})
	_, _ = c.ListWebhookEventTypes(context.Background())
	assertPathContains(t, capturedURL, "/api/webhooks/event-types/")
}

func TestListWebhookEventTypesDecodesResponse(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"event_types":[{"event_type":"contract.awarded","schema_version":1}]}`))
	})
	resp, err := c.ListWebhookEventTypes(context.Background())
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if len(resp.EventTypes) != 1 {
		t.Fatalf("expected 1 event type, got %d", len(resp.EventTypes))
	}
	if resp.EventTypes[0].EventType == nil || *resp.EventTypes[0].EventType != "contract.awarded" {
		t.Errorf("unexpected event type: %v", resp.EventTypes[0].EventType)
	}
}

// ---------------------------------------------------------------------------
// ListWebhookEndpoints
// ---------------------------------------------------------------------------

func TestListWebhookEndpointsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListWebhookEndpoints(context.Background(), nil)
	assertPathContains(t, capturedURL, "/api/webhooks/endpoints/")
}

func TestListWebhookEndpointsWithPagination(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListWebhookEndpoints(context.Background(), &PageOptions{Page: 2, Limit: 10})
	if got := capturedURL; got != "/api/webhooks/endpoints/?limit=10&page=2" {
		t.Errorf("URL = %q, want only page and limit", got)
	}
}

// ---------------------------------------------------------------------------
// GetWebhookEndpoint
// ---------------------------------------------------------------------------

func TestGetWebhookEndpointRequiresID(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.GetWebhookEndpoint(context.Background(), "")
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestGetWebhookEndpointBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"ep1","name":"Test"}`))
	})
	_, _ = c.GetWebhookEndpoint(context.Background(), "ep-uuid-1234")
	assertPathContains(t, capturedURL, "/api/webhooks/endpoints/ep-uuid-1234/")
}

func TestGetWebhookEndpointPathEscape(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"ep/1"}`))
	})
	_, _ = c.GetWebhookEndpoint(context.Background(), "ep/special")
	assertPathContains(t, capturedURL, "ep%2Fspecial")
}

// ---------------------------------------------------------------------------
// CreateWebhookEndpoint
// ---------------------------------------------------------------------------

func TestCreateWebhookEndpointRequiresName(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.CreateWebhookEndpoint(context.Background(), WebhookEndpointCreateInput{
		CallbackURL: "https://example.com/wh",
	})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty Name, got %T: %v", err, err)
	}
}

func TestCreateWebhookEndpointRequiresCallbackURL(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.CreateWebhookEndpoint(context.Background(), WebhookEndpointCreateInput{
		Name: "My Hook",
	})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty CallbackURL, got %T: %v", err, err)
	}
}

func TestCreateWebhookEndpointSendsCorrectBody(t *testing.T) {
	var capturedBody []byte
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		capturedBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"ep1","name":"Prod Hook"}`))
	})
	active := true
	_, err := c.CreateWebhookEndpoint(context.Background(), WebhookEndpointCreateInput{
		Name:        "Prod Hook",
		CallbackURL: "https://prod.example.com/webhook",
		IsActive:    &active,
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(capturedBody, &body); err != nil {
		t.Fatalf("failed to decode captured body: %v", err)
	}
	if body["name"] != "Prod Hook" {
		t.Errorf("body.name: want %q, got %v", "Prod Hook", body["name"])
	}
	if body["callback_url"] != "https://prod.example.com/webhook" {
		t.Errorf("body.callback_url mismatch: %v", body["callback_url"])
	}
	if body["is_active"] != true {
		t.Errorf("body.is_active: want true, got %v", body["is_active"])
	}
	if _, ok := body["event_types"]; ok {
		t.Errorf("body carried event_types, which the API drops: %v", body)
	}
}

func TestCreateWebhookEndpointBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"ep1"}`))
	})
	_, _ = c.CreateWebhookEndpoint(context.Background(), WebhookEndpointCreateInput{
		Name:        "Hook",
		CallbackURL: "https://example.com",
	})
	assertPathContains(t, capturedURL, "/api/webhooks/endpoints/")
}

// ---------------------------------------------------------------------------
// UpdateWebhookEndpoint
// ---------------------------------------------------------------------------

func TestUpdateWebhookEndpointRequiresID(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.UpdateWebhookEndpoint(context.Background(), "", WebhookEndpointUpdateInput{})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty id, got %T: %v", err, err)
	}
}

func TestUpdateWebhookEndpointSendsPatch(t *testing.T) {
	var method string
	var capturedBody []byte
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		capturedBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"ep1","name":"Updated"}`))
	})
	newName := "Updated Hook"
	active := false
	_, err := c.UpdateWebhookEndpoint(context.Background(), "ep-uuid", WebhookEndpointUpdateInput{
		Name:     &newName,
		IsActive: &active,
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if method != "PATCH" {
		t.Errorf("expected PATCH, got %s", method)
	}
	var body map[string]any
	if err := json.Unmarshal(capturedBody, &body); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if body["name"] != "Updated Hook" {
		t.Errorf("body.name: want %q, got %v", "Updated Hook", body["name"])
	}
}

func TestUpdateWebhookEndpointBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"ep1"}`))
	})
	_, _ = c.UpdateWebhookEndpoint(context.Background(), "ep-uuid-99", WebhookEndpointUpdateInput{})
	assertPathContains(t, capturedURL, "/api/webhooks/endpoints/ep-uuid-99/")
}

// ---------------------------------------------------------------------------
// DeleteWebhookEndpoint
// ---------------------------------------------------------------------------

func TestDeleteWebhookEndpointRequiresID(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	err := c.DeleteWebhookEndpoint(context.Background(), "")
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty id, got %T: %v", err, err)
	}
}

func TestDeleteWebhookEndpointSendsDelete(t *testing.T) {
	var method string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		w.WriteHeader(204)
	})
	err := c.DeleteWebhookEndpoint(context.Background(), "ep-uuid")
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if method != "DELETE" {
		t.Errorf("expected DELETE, got %s", method)
	}
}

func TestDeleteWebhookEndpointBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.WriteHeader(204)
	})
	_ = c.DeleteWebhookEndpoint(context.Background(), "ep-to-delete")
	assertPathContains(t, capturedURL, "/api/webhooks/endpoints/ep-to-delete/")
}

// ---------------------------------------------------------------------------
// TestWebhookEndpoint
// ---------------------------------------------------------------------------

func TestTestWebhookEndpointRequiresID(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.TestWebhookEndpoint(context.Background(), "")
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty endpointID, got %T: %v", err, err)
	}
}

func TestTestWebhookEndpointSendsCorrectBody(t *testing.T) {
	var capturedBody []byte
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"status_code":200}`))
	})
	_, err := c.TestWebhookEndpoint(context.Background(), "endpoint-id-abc")
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(capturedBody, &body); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if body["endpoint"] != "endpoint-id-abc" {
		t.Errorf("body.endpoint: want %q, got %v", "endpoint-id-abc", body["endpoint"])
	}
}

// ---------------------------------------------------------------------------
// GetWebhookSamplePayload
// ---------------------------------------------------------------------------

func TestGetWebhookSamplePayloadBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	})
	_, _ = c.GetWebhookSamplePayload(context.Background(), "")
	assertPathContains(t, capturedURL, "/api/webhooks/endpoints/sample-payload/")
}

func TestGetWebhookSamplePayloadWithEventType(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"event_type":"contract.awarded"}`))
	})
	_, _ = c.GetWebhookSamplePayload(context.Background(), "contract.awarded")
	assertQueryContains(t, capturedURL, map[string]string{"event_type": "contract.awarded"}, nil)
}

func TestGetWebhookSamplePayloadNoEventTypeNoQParam(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	})
	_, _ = c.GetWebhookSamplePayload(context.Background(), "")
	assertQueryContains(t, capturedURL, nil, []string{"event_type"})
}

// ---------------------------------------------------------------------------
// ListWebhookAlerts
// ---------------------------------------------------------------------------

func TestListWebhookAlertsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListWebhookAlerts(context.Background(), nil)
	assertPathContains(t, capturedURL, "/api/webhooks/alerts/")
}

// ---------------------------------------------------------------------------
// GetWebhookAlert
// ---------------------------------------------------------------------------

func TestGetWebhookAlertRequiresID(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.GetWebhookAlert(context.Background(), "")
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestGetWebhookAlertBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"alert_id":"al1"}`))
	})
	_, _ = c.GetWebhookAlert(context.Background(), "alert-uuid-99")
	assertPathContains(t, capturedURL, "/api/webhooks/alerts/alert-uuid-99/")
}

// ---------------------------------------------------------------------------
// CreateWebhookAlert
// ---------------------------------------------------------------------------

func TestCreateWebhookAlertRequiresName(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.CreateWebhookAlert(context.Background(), WebhookAlertCreateInput{
		QueryType: "contract",
		Filters:   map[string]any{"awarding_agency": "9700"},
	})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty Name, got %T: %v", err, err)
	}
}

func TestCreateWebhookAlertRequiresQueryType(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.CreateWebhookAlert(context.Background(), WebhookAlertCreateInput{
		Name:    "My Alert",
		Filters: map[string]any{"awarding_agency": "9700"},
	})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty QueryType, got %T: %v", err, err)
	}
}

func TestCreateWebhookAlertRequiresFilters(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.CreateWebhookAlert(context.Background(), WebhookAlertCreateInput{
		Name:      "My Alert",
		QueryType: "contract",
	})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty Filters, got %T: %v", err, err)
	}
}

func TestCreateWebhookAlertSendsCorrectBody(t *testing.T) {
	var capturedBody []byte
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"alert_id":"al1","name":"DoD Contracts"}`))
	})
	_, err := c.CreateWebhookAlert(context.Background(), WebhookAlertCreateInput{
		Name:      "DoD Contracts",
		QueryType: "contract",
		Filters:   map[string]any{"awarding_agency": "9700"},
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(capturedBody, &body); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if body["name"] != "DoD Contracts" {
		t.Errorf("body.name: want %q, got %v", "DoD Contracts", body["name"])
	}
	if body["query_type"] != "contract" {
		t.Errorf("body.query_type: want %q, got %v", "contract", body["query_type"])
	}
	filters, ok := body["filters"].(map[string]any)
	if !ok || filters["awarding_agency"] != "9700" {
		t.Errorf("body.filters mismatch: %v", body["filters"])
	}
}

// ---------------------------------------------------------------------------
// UpdateWebhookAlert
// ---------------------------------------------------------------------------

func TestUpdateWebhookAlertRequiresID(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.UpdateWebhookAlert(context.Background(), "", WebhookAlertUpdateInput{})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty id, got %T: %v", err, err)
	}
}

func TestUpdateWebhookAlertBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"alert_id":"al1"}`))
	})
	_, _ = c.UpdateWebhookAlert(context.Background(), "alert-to-update", WebhookAlertUpdateInput{})
	assertPathContains(t, capturedURL, "/api/webhooks/alerts/alert-to-update/")
}

// ---------------------------------------------------------------------------
// DeleteWebhookAlert
// ---------------------------------------------------------------------------

func TestDeleteWebhookAlertRequiresID(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	err := c.DeleteWebhookAlert(context.Background(), "")
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty id, got %T: %v", err, err)
	}
}

func TestDeleteWebhookAlertBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.WriteHeader(204)
	})
	_ = c.DeleteWebhookAlert(context.Background(), "alert-to-kill")
	assertPathContains(t, capturedURL, "/api/webhooks/alerts/alert-to-kill/")
}

func TestDeleteWebhookAlertSendsDelete(t *testing.T) {
	var method string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		w.WriteHeader(204)
	})
	_ = c.DeleteWebhookAlert(context.Background(), "al-uuid")
	if method != "DELETE" {
		t.Errorf("expected DELETE, got %s", method)
	}
}

func TestWebhookAlertPathEscape(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"alert_id":"al/1"}`))
	})
	_, _ = c.GetWebhookAlert(context.Background(), "al/special")
	if !strings.Contains(capturedURL, "al%2Fspecial") {
		t.Errorf("expected path to contain al%%2Fspecial, got %q", capturedURL)
	}
}

func TestWebhookTimestampsDecodeAsTimes(t *testing.T) {
	var ep WebhookEndpoint
	if err := json.Unmarshal([]byte(`{"id":"ep-1","is_active":false,"disabled_reason":"auto_sustained_failures","disabled_at":"2026-03-15T08:59:00","created_at":"2026-03-14T15:04:05.123456","updated_at":"2026-03-15T09:00:00+00:00"}`), &ep); err != nil {
		t.Fatal(err)
	}
	if ep.CreatedAt == nil || !ep.CreatedAt.Equal(time.Date(2026, 3, 14, 15, 4, 5, 123456000, time.UTC)) || ep.UpdatedAt == nil || !ep.UpdatedAt.Equal(time.Date(2026, 3, 15, 9, 0, 0, 0, time.UTC)) || val(ep.DisabledReason) != "auto_sustained_failures" || ep.DisabledAt == nil || !ep.DisabledAt.Equal(time.Date(2026, 3, 15, 8, 59, 0, 0, time.UTC)) || ep.Extra != nil {
		t.Errorf("endpoint = %+v", ep)
	}
	var alert WebhookAlert
	if err := json.Unmarshal([]byte(`{"alert_id":"a-1","created_at":"2026-03-14T15:04:05","last_checked_at":null}`), &alert); err != nil {
		t.Fatal(err)
	}
	if alert.CreatedAt == nil || !alert.CreatedAt.Equal(time.Date(2026, 3, 14, 15, 4, 5, 0, time.UTC)) || alert.LastCheckedAt != nil || alert.Extra != nil {
		t.Errorf("alert = %+v", alert)
	}
	var delivery WebhookSampleDelivery
	if err := json.Unmarshal([]byte(`{"timestamp":"2026-03-14T15:04:05.5-04:00","delivery_id":"6f1c2b8e-3d4a-4b5c-9e7f-0a1b2c3d4e5f","events":[]}`), &delivery); err != nil {
		t.Fatal(err)
	}
	if delivery.Timestamp == nil || !delivery.Timestamp.Equal(time.Date(2026, 3, 14, 19, 4, 5, 500000000, time.UTC)) || val(delivery.DeliveryID) != "6f1c2b8e-3d4a-4b5c-9e7f-0a1b2c3d4e5f" || delivery.Extra != nil {
		t.Errorf("delivery = %+v", delivery)
	}
}

func TestRotateWebhookEndpointSecretRequiresID(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.RotateWebhookEndpointSecret(context.Background(), "", WebhookEndpointRotateSecretInput{})
	if !isValidationError(err) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestRotateWebhookEndpointSecretSendsOverlap(t *testing.T) {
	zero := 0
	cases := []struct {
		name  string
		input WebhookEndpointRotateSecretInput
		want  string
	}{
		{"server default", WebhookEndpointRotateSecretInput{}, `{}`},
		{"retire at once", WebhookEndpointRotateSecretInput{OverlapHours: &zero}, `{"overlap_hours":0}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var method, uri, body string
			c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				method, uri, body = r.Method, r.URL.RequestURI(), string(raw)
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"id":"ep/1"}`))
			})
			if _, err := c.RotateWebhookEndpointSecret(context.Background(), "ep/1", tc.input); err != nil {
				t.Fatalf("unexpected: %v", err)
			}
			if method != http.MethodPost || uri != "/api/webhooks/endpoints/ep%2F1/rotate-secret/" || body != tc.want {
				t.Errorf("sent %s %s %s, want POST .../ep%%2F1/rotate-secret/ %s", method, uri, body, tc.want)
			}
		})
	}
}

func TestRotateWebhookEndpointSecretDecodesNewSecret(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"ep-1","secret":"` + strings.Repeat("ab", 32) + `","previous_secret_expires_at":"2026-12-12T10:00:00Z"}`))
	})
	ep, err := c.RotateWebhookEndpointSecret(context.Background(), "ep-1", WebhookEndpointRotateSecretInput{})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if val(ep.Secret) != strings.Repeat("ab", 32) || ep.PreviousSecretExpiresAt == nil || !ep.PreviousSecretExpiresAt.Equal(time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)) || ep.Extra != nil {
		t.Errorf("endpoint = %+v", ep)
	}
}

func TestRotateWebhookEndpointSecretSurfacesSigningSecretUnavailable(t *testing.T) {
	calls := 0
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"detail":"Webhook signing secret encryption is not configured on this server.","code":"signing_secret_unavailable"}`))
	})
	_, err := c.RotateWebhookEndpointSecret(context.Background(), "ep-1", WebhookEndpointRotateSecretInput{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusServiceUnavailable || calls != 1 {
		t.Errorf("err = %v (%T), calls = %d", err, err, calls)
	}
}

func TestWebhookEndpointReadCarriesNoSecret(t *testing.T) {
	var ep WebhookEndpoint
	if err := json.Unmarshal([]byte(`{"id":"ep-1","previous_secret_expires_at":null}`), &ep); err != nil {
		t.Fatal(err)
	}
	if ep.Secret != nil || ep.PreviousSecretExpiresAt != nil || ep.Extra != nil {
		t.Errorf("endpoint = %+v", ep)
	}
}

func TestWebhookSamplePayloadDecodesBothSignatureHeaders(t *testing.T) {
	var resp WebhookSamplePayloadResponse
	if err := json.Unmarshal([]byte(`{"signature_header":"X-Tango-Webhook-Signature: t=<unix_seconds>,v1=<hmac_sha256_hex>","legacy_signature_header":"X-Tango-Signature: sha256=<hmac_sha256_hex>","note":"n"}`), &resp); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(val(resp.SignatureHeader), "X-Tango-Webhook-Signature") || !strings.HasPrefix(val(resp.LegacySignatureHeader), "X-Tango-Signature") || resp.Extra != nil {
		t.Errorf("response = %+v", resp)
	}
}
