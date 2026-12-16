# Webhooks

This guide covers everything `github.com/makegov/tango-go/v3` provides for **building, testing, and operating webhook integrations against the Tango API**: signing, signature verification, the `http.Handler` middleware, and the client-side CRUD methods for managing endpoints and alerts.

The SDK has two distinct surfaces for webhooks:

| Concern | Where | Imports |
| ------- | ----- | ------- |
| Sign / verify / receive deliveries | `github.com/makegov/tango-go/v3/webhooks` | stdlib only |
| Create / list / update / delete endpoints + alerts (CRUD over the API) | `github.com/makegov/tango-go/v3` (`*Client` methods) | full API client |

A webhook receiver that only needs to verify deliveries can import `webhooks/` alone — it doesn't pull the HTTP client, the retry loop, or any resource methods.

For the API-level contract (signing scheme, event taxonomy, retry behavior), see the [Tango Webhooks Partner Guide](https://docs.makegov.com/webhooks-user-guide/).

## Concepts

Tango webhooks have three pieces of state:

| Concept | What it is | Tango term |
| ------- | ---------- | ---------- |
| **Endpoint** | A URL Tango POSTs to, plus a generated signing secret | `WebhookEndpoint` |
| **Alert** | A saved query-filter that fires deliveries when matching records appear | `WebhookAlert` |
| **Delivery** | A single signed POST Tango makes when a matching event fires | (the request itself) |

A typical setup:

1. **Create an endpoint** with the public URL of your handler. The API returns a `secret` on creation and on rotation only — save it; it's used to sign every delivery.
2. **Create one or more alerts** describing the records your handler cares about (e.g. new IT-services contracts).
3. **Tango POSTs to your endpoint** when matching records appear. The body is JSON; the header `X-Tango-Webhook-Signature: t=<unix seconds>,v1=<hex>` carries the HMAC-SHA256 of `"<t>." + raw body` keyed by your endpoint's secret.
4. **Your handler verifies the signature**, parses the body, and acts on it.

## Receiving deliveries

### The `webhooks` subpackage

```go
import "github.com/makegov/tango-go/v3/webhooks"
```

Surface:

| Symbol | Purpose |
| ------ | ------- |
| `TimestampedSignatureHeader` (const) | `"X-Tango-Webhook-Signature"`, the header to verify. |
| `LegacySignatureHeader` (const) | `"X-Tango-Signature"`, deprecated. |
| `DefaultTolerance` (const) | 300 seconds. |
| `VerifyTimestamped(body []byte, header, secret string, opts ...VerifyOption) error` | Check an `X-Tango-Webhook-Signature` value. |
| `VerifyRequest(r *http.Request, secret string, opts ...VerifyOption) ([]byte, error)` | Read + verify; resets `r.Body` so handlers can re-read. |
| `Middleware(secret string, next http.Handler, opts ...VerifyOption) http.Handler` | Drop-in `http.Handler` wrapper. |
| `WithTolerance(d)`, `WithClock(now)`, `WithAdditionalSecrets(secrets...)`, `WithLegacyFallback()` | Options for the three verifiers above. |
| `GenerateTimestamped(body []byte, at time.Time, secrets ...string) string` | Build a header value for tests, one `v1` per secret. |
| `ParseTimestamped(header string) (TimestampedSignature, error)` | Decompose a header value for debugging. |
| `TimestampedDigest(body []byte, secret string, timestamp int64) string` | One `v1` value. |
| `ErrInvalidSignature` | What every verification failure matches under `errors.Is`. |
| `ErrMissingSignature`, `ErrMalformedSignature`, `ErrTimestampOutOfTolerance`, `ErrNoMatchingSignature` | The specific failure. |
| `ErrInvalidTolerance` | A zero or negative `WithTolerance`; `Middleware` panics on it at construction. |
| `Generate`, `Verify`, `Parse`, `SignatureHeader`, `SignaturePrefix` | Deprecated: the body-only `X-Tango-Signature` header. |

### Drop-in middleware

The fastest way to wire up a verified handler is `webhooks.Middleware`:

```go
package main

import (
    "encoding/json"
    "log"
    "net/http"
    "os"

    "github.com/makegov/tango-go/v3/webhooks"
)

func main() {
    secret := os.Getenv("TANGO_WEBHOOK_SECRET")

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // X-Tango-Webhook-Signature verified; r.Body has been reset and is readable
        var delivery map[string]any
        if err := json.NewDecoder(r.Body).Decode(&delivery); err != nil {
            http.Error(w, "bad json", http.StatusBadRequest)
            return
        }
        log.Printf("received: %v", delivery["event_type"])
        w.WriteHeader(http.StatusNoContent)
    })

    http.Handle("/tango-webhook", webhooks.Middleware(secret, handler))

    log.Fatal(http.ListenAndServe(":3000", nil))
}
```

`Middleware` reads the request body, verifies the signature, and either returns `401 Unauthorized` immediately or passes through to `next` with the body re-set so the handler can read it. It takes the same options as `VerifyRequest`:

```go
webhooks.Middleware(secret, handler,
    webhooks.WithTolerance(2*time.Minute),     // default 300 seconds
    webhooks.WithAdditionalSecrets(oldSecret), // during a rotation
)
```

### Verifying manually

For frameworks where the middleware pattern doesn't fit (gorilla, chi, fiber, custom routers), call `webhooks.VerifyRequest` directly:

```go
func handler(w http.ResponseWriter, r *http.Request) {
    body, err := webhooks.VerifyRequest(r, secret)
    if err != nil {
        // errors.Is(err, webhooks.ErrInvalidSignature) on any signature failure
        http.Error(w, "invalid signature", http.StatusUnauthorized)
        return
    }

    // body is the raw bytes; r.Body has been re-set to the same bytes
    var delivery map[string]any
    _ = json.Unmarshal(body, &delivery)
    // ...
}
```

Or, when you already have the raw body bytes from somewhere else:

```go
err := webhooks.VerifyTimestamped(rawBody, r.Header.Get(webhooks.TimestampedSignatureHeader), secret)
if err != nil {
    http.Error(w, "invalid signature", http.StatusUnauthorized)
    return
}
```

Every failure matches `webhooks.ErrInvalidSignature` under `errors.Is`, and names its cause: `ErrMissingSignature`, `ErrMalformedSignature`, `ErrTimestampOutOfTolerance`, or `ErrNoMatchingSignature`.

### Signature format

```text
X-Tango-Webhook-Signature: t=<unix seconds>,v1=<hex>[,v1=<hex>]
```

- Each `v1` is the lowercase hex HMAC-SHA256 of `"<t>."` followed by the **raw request body bytes**, keyed by the endpoint's secret string (UTF-8, not hex-decoded). Re-serializing a parsed JSON document produces a different signature because of whitespace, key ordering, and float formatting differences.
- `t` is when Tango built the request; a retry is re-signed with a fresh `t`. A `t` more than the tolerance (300 seconds by default) from your clock, in either direction, is rejected, so a captured delivery can't be replayed later.
- During a secret rotation the header carries one `v1` per active secret, the new one first. Verification succeeds when any `v1` matches any secret you configured.
- Elements are parsed by key, not position, and keys other than `t` and `v1` are ignored, so a future `v2` won't break your receiver.
- A header with no `t` or more than one is malformed. `v1` values are compared case-insensitively.
- Comparison is constant-time (`crypto/hmac.Equal`).

### Rotating a secret

`RotateWebhookEndpointSecret` issues a new secret and keeps the old one signing alongside it for `OverlapHours` (default 24, at most 168):

```go
overlap := 24
ep, err := client.RotateWebhookEndpointSecret(ctx, endpointID, tango.WebhookEndpointRotateSecretInput{OverlapHours: &overlap})
if err != nil {
    return err
}
newSecret := *ep.Secret              // returned only here and on create
fmt.Println(ep.PreviousSecretExpiresAt) // when the old secret stops signing
```

Deploy the new secret to your receiver before `PreviousSecretExpiresAt`. A receiver that holds both secrets for a while verifies either one:

```go
webhooks.Middleware(newSecret, handler, webhooks.WithAdditionalSecrets(oldSecret))
```

`OverlapHours: &zero` (a pointer to `0`) retires the old secret at once, which drops any delivery signed with it.

### Migrating from `X-Tango-Signature`

Tango still sends the body-only `X-Tango-Signature: sha256=<hex>` header beside `X-Tango-Webhook-Signature`, but it is deprecated: it carries no timestamp, so a captured delivery verifies forever, and it is always signed with the current secret only, so it gets no rotation overlap. Tango stops sending the header in API v6.1.0 (January 2027).

`VerifyRequest` and `Middleware` verify `X-Tango-Webhook-Signature` and ignore the legacy header. To migrate:

1. Upgrade the SDK; existing `VerifyRequest` and `Middleware` calls now check the timestamped header with no code change.
2. If your code calls `webhooks.Verify` with `webhooks.SignatureHeader`, switch to `webhooks.VerifyTimestamped` with `webhooks.TimestampedSignatureHeader`.
3. If your code compares an error with `== webhooks.ErrInvalidSignature`, use `errors.Is(err, webhooks.ErrInvalidSignature)`.
4. Make sure your receiver's clock is NTP-synced; a clock more than the tolerance off rejects every delivery.

`webhooks.WithLegacyFallback()` makes `VerifyRequest` and `Middleware` verify `X-Tango-Signature` when the timestamped header is absent. Use it only while a receiver may see deliveries without the timestamped header; it reopens the replay window, so remove it once every delivery carries `X-Tango-Webhook-Signature`.

### Generating signatures for tests

`webhooks.GenerateTimestamped` is useful for unit-testing your handler without a live Tango account:

```go
func TestHandler(t *testing.T) {
    body := []byte(`{"event_type":"alerts.contract.match","matches":{}}`)
    sig := webhooks.GenerateTimestamped(body, time.Now(), "test_secret")
    // sig = "t=<unix seconds>,v1=<hex>"

    req := httptest.NewRequest("POST", "/tango-webhook", bytes.NewReader(body))
    req.Header.Set(webhooks.TimestampedSignatureHeader, sig)

    rec := httptest.NewRecorder()
    handler(rec, req)

    if rec.Code != http.StatusNoContent {
        t.Fatalf("expected 204, got %d", rec.Code)
    }
}
```

## Managing endpoints and alerts via the API

All CRUD methods are on `*tango.Client`. They require **Large / Enterprise** tier access on the Tango side.

```go
import "github.com/makegov/tango-go/v3"

client := tango.NewClient(tango.WithAPIKey(os.Getenv("TANGO_API_KEY")))
```

### Endpoints

An endpoint is the URL Tango POSTs to, paired with a signing secret.

| Method | Endpoint | Notes |
| ------ | -------- | ----- |
| `ListWebhookEndpoints(ctx, *PageOptions)` | `GET /api/webhooks/endpoints/` | Returns `*PaginatedResponse[WebhookEndpoint]`. Pages with `Page` and `Limit`. |
| `GetWebhookEndpoint(ctx, id)` | `GET /api/webhooks/endpoints/{id}/` | |
| `CreateWebhookEndpoint(ctx, WebhookEndpointCreateInput)` | `POST /api/webhooks/endpoints/` | `Name` + `CallbackURL` required client-side. |
| `UpdateWebhookEndpoint(ctx, id, WebhookEndpointUpdateInput)` | `PATCH /api/webhooks/endpoints/{id}/` | Pointer fields — nil means "don't change". |
| `DeleteWebhookEndpoint(ctx, id)` | `DELETE /api/webhooks/endpoints/{id}/` | |
| `RotateWebhookEndpointSecret(ctx, id, WebhookEndpointRotateSecretInput)` | `POST /api/webhooks/endpoints/{id}/rotate-secret/` | Returns the endpoint with the new `Secret`; see [Rotating a secret](#rotating-a-secret). |
| `TestWebhookEndpoint(ctx, endpointID)` | `POST /api/webhooks/endpoints/test-delivery/` | Forces a test delivery; returns the result. |

```go
// Create — Name is unique per user; save the returned Secret immediately.
created, err := client.CreateWebhookEndpoint(ctx, tango.WebhookEndpointCreateInput{
    Name:        "production-handler",
    CallbackURL: "https://example.com/tango-webhook",
    // IsActive: defaults to true server-side when omitted
})
if err != nil {
    return err
}
secret := *created.Secret  // set on create and rotate only; nil on list, get, and update
fmt.Println("secret:", secret)

// List
list, _ := client.ListWebhookEndpoints(ctx, &tango.PageOptions{Limit: 25})
for _, ep := range list.Results {
    fmt.Println(*ep.ID, *ep.Name, *ep.CallbackURL, *ep.IsActive)
}

// Update
isActive := false
_, _ = client.UpdateWebhookEndpoint(ctx, *created.ID, tango.WebhookEndpointUpdateInput{
    IsActive: &isActive,
})

// Delete
_ = client.DeleteWebhookEndpoint(ctx, *created.ID)
```

`WebhookEndpoint` fields are all pointers (`*string`, `*bool`, and `*time.Time` for `CreatedAt`, `UpdatedAt`, `DisabledAt`, and `PreviousSecretExpiresAt`) so the zero value distinguishes "absent" from "explicit empty". `Secret` is nil except on the endpoint `CreateWebhookEndpoint` and `RotateWebhookEndpointSecret` return, so store it then. `PreviousSecretExpiresAt` is when a rotated-out secret stops signing. Create and rotate return `*tango.APIError` with status 503 and code `signing_secret_unavailable` when the server can't store a secret. `DisabledReason` says why an endpoint stopped receiving deliveries (`admin_disabled`, `auto_sustained_failures`, `maintenance_freeze`, or `oauth_access_revoked`). Forward-compatible fields the server adds end up in `WebhookEndpoint.Extra` (a `map[string]any`).

### Alerts

Alerts are the filter-based subscription API. They replaced subject-based subscriptions in v0.4.0 of the canonical SDKs — alerts are the only way to subscribe.

| Method | Endpoint | Notes |
| ------ | -------- | ----- |
| `ListWebhookAlerts(ctx, *ListWebhookAlertsOptions)` | `GET /api/webhooks/alerts/` | Returns `*PaginatedResponse[WebhookAlert]`. Pages with `Page` and `PageSize` (sent as `page_size`, which this route reads instead of `limit`); the server caps the page size by plan. |
| `GetWebhookAlert(ctx, id)` | `GET /api/webhooks/alerts/{id}/` | |
| `CreateWebhookAlert(ctx, WebhookAlertCreateInput)` | `POST /api/webhooks/alerts/` | `Name`, `QueryType`, `Filters` required. |
| `UpdateWebhookAlert(ctx, id, WebhookAlertUpdateInput)` | `PATCH /api/webhooks/alerts/{id}/` | Only `Name`, `Frequency`, `CronExpression`, `IsActive` are writable. |
| `DeleteWebhookAlert(ctx, id)` | `DELETE /api/webhooks/alerts/{id}/` | |

```go
alert, err := client.CreateWebhookAlert(ctx, tango.WebhookAlertCreateInput{
    Name:      "new-it-cloud-contracts",
    QueryType: "contract",  // singular — required
    Filters: map[string]any{
        "naics":           "541511",
        "awarding_agency": "9700",
    },
    // Frequency / CronExpression / Endpoint are optional pointer fields
})
```

> **Gotcha.** `QueryType` is singular — `"contract"`, not `"contracts"`. The SDK does not validate this client-side; the server returns 400 with a clear message if you pass the plural form.

### Event types and sample payloads

```go
// What event types can I subscribe to?
info, _ := client.ListWebhookEventTypes(ctx)
for _, et := range info.EventTypes {
    fmt.Println(*et.EventType, "-", *et.Description)
}

// What does a payload look like?
sample, _ := client.GetWebhookSamplePayload(ctx, "alerts.contract.match")
fmt.Println(*sample.EventType)
fmt.Println(*sample.SignatureHeader)        // example X-Tango-Webhook-Signature
fmt.Println(*sample.LegacySignatureHeader)  // example X-Tango-Signature (deprecated)
fmt.Println(sample.SampleDelivery.Events)

// Get every event type's sample at once
all, _ := client.GetWebhookSamplePayload(ctx, "")
for evType, body := range all.Samples {
    fmt.Println(evType, body.SampleDelivery.Events)
}
```

`GetWebhookSamplePayload(ctx, "")` (empty `eventType`) returns the all-types variant; non-empty returns the single-event-type variant. Both responses come back as a `*WebhookSamplePayloadResponse` — branch on which fields are populated. The `*Note` field is a server-supplied helper string.

### Test delivery

Force the API to POST a real test delivery to a registered endpoint:

```go
result, err := client.TestWebhookEndpoint(ctx, "ENDPOINT_UUID")
if err != nil {
    return err
}

fmt.Println("success:", *result.Success)
if result.StatusCode != nil {
    fmt.Println("status:", *result.StatusCode)
}
if result.ResponseTimeMs != nil {
    fmt.Println("rtt:", *result.ResponseTimeMs, "ms")
}
if result.Error != nil {
    fmt.Println("error:", *result.Error)
}
```

`success: false` with a populated `StatusCode` means Tango reached your endpoint but got a non-2xx response back. The API doesn't echo your endpoint's response body, so check your handler's logs.

## Common workflows

### "Set me up to receive contract-match alerts from scratch"

```go
client := tango.NewClient(tango.WithAPIKey(os.Getenv("TANGO_API_KEY")))

// 1. See what's available
info, _ := client.ListWebhookEventTypes(ctx)
for _, et := range info.EventTypes {
    fmt.Println(*et.EventType)
}

// 2. Create endpoint (expose your handler via ngrok or cloudflared first)
endpoint, err := client.CreateWebhookEndpoint(ctx, tango.WebhookEndpointCreateInput{
    Name:        "my-handler",
    CallbackURL: "https://<your-tunnel>.ngrok.io/tango-webhook",
})
if err != nil { return err }
// SAVE the secret — you need it to verify incoming deliveries
fmt.Println("secret:", *endpoint.Secret)

// 3. Create an alert
_, err = client.CreateWebhookAlert(ctx, tango.WebhookAlertCreateInput{
    Name:      "new-it-cloud-contracts",
    QueryType: "contract",
    Filters:   map[string]any{"naics": "541511"},
})
if err != nil { return err }

// 4. Force a test delivery to verify your handler is reachable
result, _ := client.TestWebhookEndpoint(ctx, *endpoint.ID)
fmt.Println("test delivery:", *result.Success)
```

### "Verify a delivery in any HTTP framework"

```go
// The pattern is the same in net/http, gorilla, chi, fiber, etc.:
//   1. Get the raw body BEFORE any JSON parsing middleware
//   2. Get the X-Tango-Webhook-Signature header
//   3. Call webhooks.VerifyTimestamped(rawBody, header, secret)

func handleTangoWebhook(rawBody []byte, signatureHeader string) (map[string]any, error) {
    if err := webhooks.VerifyTimestamped(rawBody, signatureHeader, secret); err != nil {
        return nil, err
    }
    var delivery map[string]any
    if err := json.Unmarshal(rawBody, &delivery); err != nil {
        return nil, err
    }
    return delivery, nil
}
```

### "Test my handler in a unit test (no network)"

```go
import (
    "bytes"
    "net/http/httptest"
    "testing"
    "time"

    "github.com/makegov/tango-go/v3/webhooks"
)

func TestHandler(t *testing.T) {
    body := []byte(`{"event_type":"alerts.contract.match","matches":{}}`)
    sig := webhooks.GenerateTimestamped(body, time.Now(), "test_secret")

    req := httptest.NewRequest("POST", "/tango-webhook", bytes.NewReader(body))
    req.Header.Set(webhooks.TimestampedSignatureHeader, sig)
    rec := httptest.NewRecorder()

    myHandler.ServeHTTP(rec, req)

    if rec.Code != http.StatusNoContent {
        t.Fatalf("got %d, want 204", rec.Code)
    }
}
```

## Troubleshooting

**`ErrNoMatchingSignature`.** Verify on raw bytes, not on a re-serialized parsed body. Most frameworks expose the raw body separately from a parsed JSON shortcut — use the raw one. Also confirm you're passing the right secret (the one returned by `CreateWebhookEndpoint` or `RotateWebhookEndpointSecret`, not your API key), and that some other middleware hasn't already read `r.Body`.

**`ErrTimestampOutOfTolerance`.** The receiver's clock is more than the tolerance (300 seconds by default) from Tango's. Sync it with NTP; widen `WithTolerance` only if you can't.

**`ErrMissingSignature` from `VerifyRequest`.** The request has no `X-Tango-Webhook-Signature`. Log `r.Header.Get(webhooks.TimestampedSignatureHeader)` to confirm; a proxy that forwards only some headers is the usual cause.

**`CreateWebhookEndpoint` returns 400 / `*ValidationError`.** Endpoint names are unique per user — if you've already created one with that `Name`, pick a different name or call `ListWebhookEndpoints` to find the existing one and reuse its ID.

**`CreateWebhookAlert` returns `*ValidationError` with "query_type is required".** `QueryType` is singular — `"contract"`, not `"contracts"`. The SDK passes the value through; the server enforces.

**An alert never fires when a record just reaches its date — except `sled_opportunity`.** An exclusion passing its termination date, or a DIBBS solicitation passing its close date, emits nothing: open/closed and in-force are derived at query time, so no stored row changes. Poll instead if you need to observe expiry.

`sled_opportunity` is the one exception. A state solicitation's liveness is a stored `status` column Tango recomputes every fifteen minutes rather than deriving per request, so a deadline passing **is** a write and `alerts.sled_opportunity.match` can follow it. There is no `sled_forecast` query type — a forecast has no deadline, so nothing transitions — and SLED revisions and attachments are not separately alertable: subscribe to `sled_opportunity` and filter on `change_seen_after` or `revision_kind`.

**`TestWebhookEndpoint` returns `result.Success: false`.** Tango reached your endpoint but got a non-2xx back. Inspect `*result.StatusCode` and `*result.Message` — your handler probably 500'd. The API doesn't echo your endpoint's response body back, so check your own logs for it. Don't forget that `Middleware` returns 401 if the signature doesn't verify, which `TestWebhookEndpoint` will surface as `Success: false` with `StatusCode: 401`.

**`GetWebhookSamplePayload` returns 401 / `*AuthError`.** The sample-payload endpoint requires authentication. Set `TANGO_API_KEY` or pass `tango.WithAPIKey(...)` to `NewClient`.

**`ListWebhookAlerts` returns an empty array unexpectedly.** Alerts are scoped to the authenticated user. Also confirm the endpoint UUID associated with your alerts is still alive — alerts pointing at a deleted endpoint aren't automatically cleaned up.
