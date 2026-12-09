package tango

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestAgencyRecordUnmarshalKnownFields verifies that known fields decode
// into named struct fields.
func TestAgencyRecordUnmarshalKnownFields(t *testing.T) {
	raw := []byte(`{"name":"Test Agency","abbreviation":"TA","code":"9700","department":{"name":"DoD","code":97}}`)
	var rec AgencyRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	assertStrPtr(t, "name", rec.Name, "Test Agency")
	assertStrPtr(t, "abbreviation", rec.Abbreviation, "TA")
	assertStrPtr(t, "code", rec.Code, "9700")
	if rec.Department == nil || rec.Department.Name == nil || *rec.Department.Name != "DoD" || rec.Department.Code == nil || *rec.Department.Code != "97" {
		t.Errorf("department: want DoD/97, got %+v", rec.Department)
	}
}

// TestAgencyRecordUnmarshalExtra verifies that unknown fields land in Extra.
func TestAgencyRecordUnmarshalExtra(t *testing.T) {
	raw := []byte(`{"code":"9700","name":"Test","unknown_future_field":"future_val","nested_new":{"a":1}}`)
	var rec AgencyRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if rec.Extra == nil {
		t.Fatal("expected Extra to be populated with unknown fields")
	}
	if rec.Extra["unknown_future_field"] != "future_val" {
		t.Errorf("Extra[unknown_future_field]: want %q, got %v", "future_val", rec.Extra["unknown_future_field"])
	}
	if rec.Extra["nested_new"] == nil {
		t.Error("expected Extra[nested_new] to be present")
	}
}

// TestAgencyRecordKnownFieldsNotInExtra verifies that known fields do NOT
// appear in Extra.
func TestAgencyRecordKnownFieldsNotInExtra(t *testing.T) {
	raw := []byte(`{"code":"9700","name":"Test"}`)
	var rec AgencyRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if rec.Extra != nil {
		for k := range rec.Extra {
			if k == "code" || k == "name" {
				t.Errorf("known field %q should not appear in Extra", k)
			}
		}
	}
}

// TestWebhookEndpointUnmarshalKnownFields tests the WebhookEndpoint model.
func TestWebhookEndpointUnmarshalKnownFields(t *testing.T) {
	raw := []byte(`{"id":"ep1","name":"My Hook","callback_url":"https://example.com/wh","secret":"s3cr3t","is_active":true,"created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-02T00:00:00Z"}`)
	var ep WebhookEndpoint
	if err := json.Unmarshal(raw, &ep); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	assertStrPtr(t, "id", ep.ID, "ep1")
	assertStrPtr(t, "name", ep.Name, "My Hook")
	assertStrPtr(t, "callback_url", ep.CallbackURL, "https://example.com/wh")
	if ep.IsActive == nil || !*ep.IsActive {
		t.Error("expected IsActive=true")
	}
}

// TestWebhookEndpointUnmarshalExtra verifies forward-compat Extra capture.
func TestWebhookEndpointUnmarshalExtra(t *testing.T) {
	raw := []byte(`{"id":"ep1","name":"hook","new_field_v2":"surprise"}`)
	var ep WebhookEndpoint
	if err := json.Unmarshal(raw, &ep); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if ep.Extra == nil || ep.Extra["new_field_v2"] != "surprise" {
		t.Errorf("Extra[new_field_v2]: want %q, got %v", "surprise", ep.Extra["new_field_v2"])
	}
}

// TestWebhookEventTypeUnmarshalExtra verifies Extra on WebhookEventType.
func TestWebhookEventTypeUnmarshalExtra(t *testing.T) {
	raw := []byte(`{"event_type":"contract.awarded","description":"A contract was awarded","schema_version":2,"beta_flag":true}`)
	var et WebhookEventType
	if err := json.Unmarshal(raw, &et); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	assertStrPtr(t, "event_type", et.EventType, "contract.awarded")
	if et.SchemaVersion == nil || *et.SchemaVersion != 2 {
		t.Errorf("expected SchemaVersion=2")
	}
	if et.Extra == nil || et.Extra["beta_flag"] == nil {
		t.Error("expected Extra[beta_flag] to be present")
	}
}

// TestWebhookAlertUnmarshalExtra verifies Extra on WebhookAlert.
func TestWebhookAlertUnmarshalExtra(t *testing.T) {
	raw := []byte(`{"alert_id":"al1","name":"My Alert","query_type":"contract","future_key":"fv"}`)
	var a WebhookAlert
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	assertStrPtr(t, "alert_id", a.AlertID, "al1")
	if a.Extra == nil || a.Extra["future_key"] != "fv" {
		t.Errorf("Extra[future_key]: want %q, got %v", "fv", a.Extra["future_key"])
	}
}

// TestWebhookSampleDeliveryUnmarshalExtra verifies Extra on WebhookSampleDelivery.
func TestWebhookSampleDeliveryUnmarshalExtra(t *testing.T) {
	raw := []byte(`{"timestamp":"2024-01-01T00:00:00Z","events":[],"new_key":"nv"}`)
	var sd WebhookSampleDelivery
	if err := json.Unmarshal(raw, &sd); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if sd.Extra == nil || sd.Extra["new_key"] != "nv" {
		t.Errorf("Extra[new_key]: want %q, got %v", "nv", sd.Extra["new_key"])
	}
}

// TestWebhookEventTypesResponseUnmarshalExtra verifies Extra.
func TestWebhookEventTypesResponseUnmarshalExtra(t *testing.T) {
	raw := []byte(`{"event_types":[],"meta_v2":"val"}`)
	var r WebhookEventTypesResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if r.Extra == nil || r.Extra["meta_v2"] != "val" {
		t.Errorf("Extra[meta_v2]: want %q, got %v", "val", r.Extra["meta_v2"])
	}
}

// TestWebhookTestDeliveryResultUnmarshalExtra verifies Extra.
func TestWebhookTestDeliveryResultUnmarshalExtra(t *testing.T) {
	raw := []byte(`{"success":true,"status_code":200,"new_v2":"hello"}`)
	var r WebhookTestDeliveryResult
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if r.Success == nil || !*r.Success {
		t.Error("expected Success=true")
	}
	if r.Extra == nil || r.Extra["new_v2"] != "hello" {
		t.Errorf("Extra[new_v2]: want %q, got %v", "hello", r.Extra["new_v2"])
	}
}

// TestWebhookSamplePayloadResponseUnmarshalExtra verifies Extra.
func TestWebhookSamplePayloadResponseUnmarshalExtra(t *testing.T) {
	raw := []byte(`{"event_type":"contract.awarded","note":"test note","future_x":"y"}`)
	var r WebhookSamplePayloadResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	assertStrPtr(t, "note", r.Note, "test note")
	if r.Extra == nil || r.Extra["future_x"] != "y" {
		t.Errorf("Extra[future_x]: want %q, got %v", "y", r.Extra["future_x"])
	}
}

// TestUnmarshalWithExtraEmptyObject ensures empty object doesn't panic.
func TestUnmarshalWithExtraEmptyObject(t *testing.T) {
	raw := []byte(`{}`)
	var rec AgencyRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestUnmarshalWithExtraRoundTrip encodes and re-decodes to verify field
// round-trip.
func TestUnmarshalWithExtraRoundTrip(t *testing.T) {
	id := "ep99"
	name := "Round Trip Hook"
	active := true
	orig := WebhookEndpoint{
		ID:       &id,
		Name:     &name,
		IsActive: &active,
	}
	encoded, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded WebhookEndpoint
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	assertStrPtr(t, "id", decoded.ID, id)
	assertStrPtr(t, "name", decoded.Name, name)
	if decoded.IsActive == nil || *decoded.IsActive != active {
		t.Errorf("IsActive round-trip failed: got %v", decoded.IsActive)
	}
}

// assertStrPtr checks a *string field has the expected value.
func assertStrPtr(t *testing.T, field string, got *string, want string) {
	t.Helper()
	if got == nil {
		t.Errorf("field %q: want %q, got nil", field, want)
		return
	}
	if *got != want {
		t.Errorf("field %q: want %q, got %q", field, want, *got)
	}
}

func TestFixedSchemaModelsKeepExtraThroughMarshal(t *testing.T) {
	cases := []struct {
		name string
		body string
		into any
	}{
		{"APIKey", `{"name":"ci","key":"k_1a2b3c","created":"2025-03-14T15:04:05Z","is_active":true,"scopes":["read"]}`, &APIKey{}},
		{"EbuyAccess", `{"enabled":false,"reason":"tier_required","contracts":[],"granted_at":null}`, &EbuyAccess{}},
		{"EbuyOpportunity", `{"domain":"ebuy","request_id":"RFQ1835158","title":"Network refresh","posted_at":"2025-03-14T15:04:05Z","line_items":[{"sku":"A1"}]}`, &EbuyOpportunity{}},
		{"WebhookEndpoint", `{"id":"8597845d-2a4c-5acd-99ff-1f5fe348501e","name":"alerts","callback_url":"https://example.com/hook","is_active":true,"created_at":"2025-03-14T15:04:05Z","delivery_mode":"batched"}`, &WebhookEndpoint{}},
		{"WebhookEventType", `{"event_type":"alerts.contract.match","description":"A contract matched an alert.","schema_version":1,"category":"alerts"}`, &WebhookEventType{}},
		{"WebhookEventTypesResponse", `{"event_types":[{"event_type":"alerts.contract.match","schema_version":1}],"count":1}`, &WebhookEventTypesResponse{}},
		{"WebhookSampleDelivery", `{"timestamp":"2025-03-14T15:04:05Z","events":[{"event_type":"alerts.contract.match"}],"batch_id":"b1"}`, &WebhookSampleDelivery{}},
		{"WebhookSamplePayloadResponse", `{"event_type":"alerts.contract.match","sample_delivery":{"timestamp":"2025-03-14T15:04:05Z","events":[]},"signature_header":"X-Tango-Signature","docs_url":"https://docs.makegov.com"}`, &WebhookSamplePayloadResponse{}},
		{"WebhookTestDeliveryResult", `{"success":true,"status_code":200,"response_time_ms":87,"endpoint_url":"https://example.com/hook","test_payload":{"event_type":"test"},"attempt":1}`, &WebhookTestDeliveryResult{}},
		{"WebhookAlert", `{"alert_id":"a1","name":"Navy awards","query_type":"contract","filters":{"awarding_agency":"Navy"},"frequency":"daily","match_count":3,"endpoint":"8597845d-2a4c-5acd-99ff-1f5fe348501e"}`, &WebhookAlert{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := json.Unmarshal([]byte(tc.body), tc.into); err != nil {
				t.Fatalf("decode: %v", err)
			}
			out, err := json.Marshal(tc.into)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			var want, got map[string]any
			_ = json.Unmarshal([]byte(tc.body), &want)
			_ = json.Unmarshal(out, &got)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("round trip\n got %s\nwant %s", out, tc.body)
			}
		})
	}
}
