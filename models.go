package tango

import "time"

// This file holds the webhook and agency models; each keeps the keys it doesn't name in Extra and writes them back out through json.Marshal.

// ---------------------------------------------------------------------------
// Agency
// ---------------------------------------------------------------------------

// AgencyRecord is one agency, as ListAgencies and GetAgency return it.
// All fields are pointers so the zero value distinguishes "absent" from "explicit empty/null".
type AgencyRecord struct {
	Name         *string           `json:"name,omitempty"`
	Abbreviation *string           `json:"abbreviation,omitempty"`
	Code         *string           `json:"code,omitempty"`
	Department   *DepartmentRecord `json:"department,omitempty"`

	// Extra captures any forward-compatible fields the server adds that aren't in the typed surface yet.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AgencyRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AgencyRecord) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// ---------------------------------------------------------------------------
// Webhook endpoints
// ---------------------------------------------------------------------------

// WebhookEndpoint is a configured outbound webhook destination. Mirrors the
// `WebhookEndpoint` interface in `tango-node/src/models/Webhooks.ts`.
type WebhookEndpoint struct {
	ID          *string `json:"id,omitempty"`
	Name        *string `json:"name,omitempty"`
	CallbackURL *string `json:"callback_url,omitempty"`
	// Secret is the signing secret, returned only by CreateWebhookEndpoint and RotateWebhookEndpointSecret; it is nil on every other read.
	Secret   *string `json:"secret,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`
	// DisabledReason says why the endpoint stopped receiving deliveries: "admin_disabled", "auto_sustained_failures", "maintenance_freeze", or "oauth_access_revoked"; nil while it is enabled. DisabledAt is when that happened.
	DisabledReason *string    `json:"disabled_reason,omitempty"`
	DisabledAt     *time.Time `json:"disabled_at,omitempty"`
	// PreviousSecretExpiresAt is when the secret a rotation replaced stops signing deliveries; nil when no previous secret is still signing.
	PreviousSecretExpiresAt *time.Time `json:"previous_secret_expires_at,omitempty"`
	CreatedAt               *time.Time `json:"created_at,omitempty"`
	UpdatedAt               *time.Time `json:"updated_at,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (w *WebhookEndpoint) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, w) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (w WebhookEndpoint) MarshalJSON() ([]byte, error) { return marshalShaped(w) }

// WebhookEndpointCreateInput is the body for CreateWebhookEndpoint.
//
// `Name` and `CallbackURL` are required server-side (the API enforces
// unique(user, name) on endpoints). `IsActive`
// defaults to true on the server when omitted; the SDK preserves omit
// semantics so the server gets to apply that default.
type WebhookEndpointCreateInput struct {
	Name        string `json:"name"`
	CallbackURL string `json:"callback_url"`
	IsActive    *bool  `json:"is_active,omitempty"`
}

// WebhookEndpointRotateSecretInput is the body for RotateWebhookEndpointSecret.
type WebhookEndpointRotateSecretInput struct {
	// OverlapHours is how long the old secret keeps signing, 0 to 168; nil uses the server's 24, and 0 retires it at once.
	OverlapHours *int `json:"overlap_hours,omitempty"`
}

// WebhookEndpointUpdateInput is the patch body for UpdateWebhookEndpoint. All
// fields are optional; only the ones the caller sets are sent to the server.
type WebhookEndpointUpdateInput struct {
	Name        *string `json:"name,omitempty"`
	CallbackURL *string `json:"callback_url,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

// ---------------------------------------------------------------------------
// Webhook event types + sample payloads + test delivery
// ---------------------------------------------------------------------------

// WebhookEventType describes a single event type the server can emit.
type WebhookEventType struct {
	EventType     *string `json:"event_type,omitempty"`
	Description   *string `json:"description,omitempty"`
	SchemaVersion *int    `json:"schema_version,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (w *WebhookEventType) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, w) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (w WebhookEventType) MarshalJSON() ([]byte, error) { return marshalShaped(w) }

// WebhookEventTypesResponse wraps the response from ListWebhookEventTypes.
type WebhookEventTypesResponse struct {
	EventTypes []WebhookEventType `json:"event_types,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (w *WebhookEventTypesResponse) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, w) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (w WebhookEventTypesResponse) MarshalJSON() ([]byte, error) { return marshalShaped(w) }

// WebhookSampleDelivery is one element of a sample-payload response body —
// a timestamped batch of synthetic events the server will deliver.
type WebhookSampleDelivery struct {
	Timestamp  *time.Time       `json:"timestamp,omitempty"`
	DeliveryID *string          `json:"delivery_id,omitempty"`
	Events     []map[string]any `json:"events,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (w *WebhookSampleDelivery) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, w) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (w WebhookSampleDelivery) MarshalJSON() ([]byte, error) { return marshalShaped(w) }

// WebhookSamplePayloadResponse covers both variants returned by
// `/api/webhooks/endpoints/sample-payload/`: the single-event-type variant
// (when `event_type` is passed) and the all-types variant (when it is not).
// Callers can branch on which fields are populated. Mirrors the union
// `WebhookSamplePayloadSingleResponse | WebhookSamplePayloadAllResponse` in
// `tango-node/src/models/Webhooks.ts`.
type WebhookSamplePayloadResponse struct {
	// Single-event-type variant fields:
	EventType       *string                `json:"event_type,omitempty"`
	SampleDelivery  *WebhookSampleDelivery `json:"sample_delivery,omitempty"`
	SignatureHeader *string                `json:"signature_header,omitempty"`
	// LegacySignatureHeader describes the deprecated X-Tango-Signature header; SignatureHeader describes X-Tango-Webhook-Signature.
	LegacySignatureHeader *string `json:"legacy_signature_header,omitempty"`
	Note                  *string `json:"note,omitempty"`

	// All-types variant fields:
	Samples map[string]struct {
		SampleDelivery *WebhookSampleDelivery `json:"sample_delivery,omitempty"`
	} `json:"samples,omitempty"`
	Usage *string `json:"usage,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (w *WebhookSamplePayloadResponse) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, w)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (w WebhookSamplePayloadResponse) MarshalJSON() ([]byte, error) { return marshalShaped(w) }

// WebhookTestDeliveryResult is the response from TestWebhookEndpoint.
type WebhookTestDeliveryResult struct {
	Success        *bool          `json:"success,omitempty"`
	StatusCode     *int           `json:"status_code,omitempty"`
	ResponseTimeMs *int           `json:"response_time_ms,omitempty"`
	EndpointURL    *string        `json:"endpoint_url,omitempty"`
	Message        *string        `json:"message,omitempty"`
	Error          *string        `json:"error,omitempty"`
	TestPayload    map[string]any `json:"test_payload,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (w *WebhookTestDeliveryResult) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, w) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (w WebhookTestDeliveryResult) MarshalJSON() ([]byte, error) { return marshalShaped(w) }

// ---------------------------------------------------------------------------
// Webhook alerts (filter-based subscription convenience API)
// ---------------------------------------------------------------------------

// WebhookAlert is a filter-based subscription. Mirrors `WebhookAlert` in
// `tango-node/src/models/Webhooks.ts`. Note that the alerts API uses `name`
// + `filters` (whereas the canonical subscriptions API uses
// `subscription_name` + `filter_definition`); see the Node model file for
// the rationale.
type WebhookAlert struct {
	AlertID        *string        `json:"alert_id,omitempty"`
	Name           *string        `json:"name,omitempty"`
	QueryType      *string        `json:"query_type,omitempty"`
	Filters        map[string]any `json:"filters,omitempty"`
	Frequency      *string        `json:"frequency,omitempty"`
	CronExpression *string        `json:"cron_expression,omitempty"`
	Status         *string        `json:"status,omitempty"`
	CreatedAt      *time.Time     `json:"created_at,omitempty"`
	LastCheckedAt  *time.Time     `json:"last_checked_at,omitempty"`
	MatchCount     *int           `json:"match_count,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (w *WebhookAlert) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, w) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (w WebhookAlert) MarshalJSON() ([]byte, error) { return marshalShaped(w) }

// WebhookAlertCreateInput is the body for CreateWebhookAlert.
//
// `Name`, `QueryType`, and `Filters` are required. `QueryType` is SINGULAR
// (e.g. `"contract"`, not `"contracts"`). `Endpoint` is the UUID of the
// destination webhook; required for accounts with multiple endpoints,
// optional otherwise (the server auto-resolves a single endpoint).
type WebhookAlertCreateInput struct {
	Name           string         `json:"name"`
	QueryType      string         `json:"query_type"`
	Filters        map[string]any `json:"filters"`
	Frequency      *string        `json:"frequency,omitempty"`
	CronExpression *string        `json:"cron_expression,omitempty"`
	Endpoint       *string        `json:"endpoint,omitempty"`
}

// WebhookAlertUpdateInput is the patch body for UpdateWebhookAlert. Only
// `name`, `frequency`, `cron_expression`, and `is_active` are writable
// server-side; `query_type` and `filters` are read-only after creation.
type WebhookAlertUpdateInput struct {
	Name           *string `json:"name,omitempty"`
	Frequency      *string `json:"frequency,omitempty"`
	CronExpression *string `json:"cron_expression,omitempty"`
	IsActive       *bool   `json:"is_active,omitempty"`
}
