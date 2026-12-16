# Client Configuration

`*tango.Client` is the entry point for every API call. This guide covers the constructor, options, environment variables, retry semantics, error handling, rate-limit observability, and the iterator surface.

For per-method signatures, see [`API_REFERENCE.md`](API_REFERENCE.md). For webhook signing and the CRUD endpoint methods, see [`WEBHOOKS.md`](WEBHOOKS.md). For response shaping, see [`SHAPES.md`](SHAPES.md).

## Constructor

```go
import (
    "context"
    "github.com/makegov/tango-go/v3"
)

client := tango.NewClient(
    tango.WithAPIKey("your-api-key"),                  // optional if TANGO_API_KEY env is set
    tango.WithBaseURL("https://tango.makegov.com"),    // default
    tango.WithTimeout(30 * time.Second),               // default
    tango.WithRetries(3),                              // default
    tango.WithRetryBackoff(250 * time.Millisecond),    // default
)
```

`NewClient(...Option)` always returns a usable `*Client`. Passing no options is valid when `TANGO_API_KEY` is set in the environment.

`*Client` is safe for concurrent use across goroutines. There is no per-request configuration — to deviate from the defaults on a specific call, construct a new client.

### Options

| Option | Signature | Default | Description |
| ------ | --------- | ------- | ----------- |
| `WithAPIKey` | `WithAPIKey(key string) Option` | reads `TANGO_API_KEY` env | Tango API key. Sent as `X-API-KEY` header on every request. Empty strings are ignored. |
| `WithBaseURL` | `WithBaseURL(url string) Option` | `https://tango.makegov.com` | API base URL. Override for staging/local. Trailing slash is normalized. |
| `WithTimeout` | `WithTimeout(d time.Duration) Option` | `30 * time.Second` | Per-request timeout. Each attempt is wrapped with `context.WithTimeout`. `0` disables the deadline. |
| `WithRetries` | `WithRetries(n int) Option` | `3` | Number of retry attempts for a `GET` that fails with a retryable error. `POST`, `PATCH`, and `DELETE` are never retried. `0` disables retries (one attempt only). Negative values clamp to 0. |
| `WithRetryBackoff` | `WithRetryBackoff(d time.Duration) Option` | `250 * time.Millisecond` | Initial backoff between retries. Doubles each retry, capped at 10s. |
| `WithHTTPClient` | `WithHTTPClient(hc *http.Client) Option` | `&http.Client{}` | Custom `*http.Client`. Useful for injecting custom transports (proxies, tracing, instrumentation). The client's `Timeout` field is **ignored** — timeouts are managed via context. |
| `WithUserAgent` | `WithUserAgent(ua string) Option` | `tango-go/<version>` | Custom `User-Agent` header. |
| `WithDefaultShapeMode` | `WithDefaultShapeMode(mode DefaultShapeMode) Option` | `DefaultShapeModeMinimal` | What a shaped call sends when its `Shape` is empty: the route's `Shape*` preset (`DefaultShapeModeMinimal`) or no shape, so the API applies its own default (`DefaultShapeModeAPIDefault`). A call's own `Shape` or `ServerDefaultShape` always wins. Any other value makes every request return `*ValidationError`. See [`SHAPES.md`](SHAPES.md#default-shapes). |

### Environment variables

| Var | Purpose |
| --- | ------- |
| `TANGO_API_KEY` | Default API key when `WithAPIKey` is not passed. |
| `TANGO_BASE_URL` | Default base URL when `WithBaseURL` is not passed. Falls through to `tango.DefaultBaseURL` if neither is set. |

Precedence: explicit option > env var > default. `WithAPIKey("")` is a no-op (does not override the env value).

### Defaults table

| Setting | Default | Source |
| ------- | ------- | ------ |
| Base URL | `https://tango.makegov.com` (`tango.DefaultBaseURL`) | `shapes.go` |
| Timeout | `30 * time.Second` | `client.go` |
| Retries | `3` | `client.go` |
| Retry backoff base | `250 * time.Millisecond` | `client.go` |
| Max backoff cap | `10 * time.Second` | `transport.go` (`maxBackoff`) |
| Retried requests | `GET` and `HEAD` only | `transport.go` (`do`) |
| Retryable failures | `5xx`, `408`, a `429` whose wait is 10 s or less, timeouts, transport errors after the request was sent | `errors.go` (`IsRetryable`) |
| List page size | `25` when `Limit` is unset (`100` on transaction routes, `10` on assistance award listings, none on webhook alerts) | `internal.go` |
| Shape | the route's `Shape*` preset when `Shape` is unset (`DefaultShapeModeMinimal`) | `client.go`, presets on each list and detail method |
| User-Agent | `tango-go/<Version>` | `client.go` |

These match the Node and Python SDKs.

## Retry semantics

Only `GET` (and `HEAD`) requests are retried. A `POST`, `PATCH`, or `DELETE` (creating or updating a webhook, `Resolve`, `Validate`) makes exactly one attempt, so a write never runs twice.

A `GET` is retried when:

- The HTTP status is `5xx` (any server error) or `408` (Request Timeout).
- The status is `429` (Too Many Requests) and the server's wait is 10 seconds or less. A longer wait, such as a daily-limit lockout, surfaces as `*RateLimitError` at once with the full wait in `RetryAfter`.
- The request times out (`*TimeoutError`) or fails in transit after it was sent (connection refused, reset, EOF).

Other `4xx` statuses (`400`, `401`, `403`, `404`, ...) are **not** retried — they surface as the appropriate typed error immediately. Neither is a failure raised before the request is sent (an unbuildable URL or body).

### Backoff math

- Attempt 1: initial request, no wait beforehand.
- Wait before attempt 2: `retryBackoff` (default 250ms).
- Wait before attempt 3: `retryBackoff * 2`.
- Wait before attempt 4: `retryBackoff * 4`.
- Each wait is **capped at 10 seconds** (`maxBackoff` in `transport.go`).

When the server says how long to wait, the client honors that instead of computing its own backoff, still capped at 10 seconds:

- On a `429`: the body's `wait_in_seconds`, else the `Retry-After` header.
- On a `5xx`: the `Retry-After` header, in either delta-seconds (`Retry-After: 5`) or HTTP-date form (`Retry-After: Wed, 21 Oct 2026 07:28:00 GMT`).

### Disabling retries

```go
client := tango.NewClient(
    tango.WithAPIKey(os.Getenv("TANGO_API_KEY")),
    tango.WithRetries(0),
)
```

Useful for smoke tests, one-shot scripts, and any caller that wants to drive its own retry policy.

### IsRetryable

`tango.IsRetryable(err) bool` exposes the retry decision so callers building their own retry loops on top of the SDK can reuse the same logic:

```go
if err != nil && tango.IsRetryable(err) {
    // your own retry policy
}
```

## Error model

All HTTP-layer failures surface as one of the typed errors in `errors.go`:

```go
type APIError struct {
    StatusCode   int     // HTTP status, or 0 for transport-level errors
    Message      string  // human-readable
    ResponseData any     // decoded JSON body of the error response (when JSON)
    Detail       string  // the body's detail, else its error
    Code         string  // machine-readable code, e.g. "tier_required"; an integer code reads as "400"
    Issues       []Issue // one per rejected shape path; empty when the body has none
}

type Issue struct {
    Path, Location, Reason, Suggestion string // today's API fills Path and Reason only
    Expected, Received                 any
}

type AuthError       struct { *APIError }  // 401
type NotFoundError   struct { *APIError }  // 404
type ValidationError struct { *APIError }  // 400 (or client-side rejection)
type RateLimitError  struct {              // 429
    *APIError
    RetryAfter int    // seconds the server says to wait: wait_in_seconds, else Retry-After; never capped
    LimitType  string // "daily", "burst", or "premium_daily": X-RateLimit-Type, else the 429 detail; "" when unknown
}
type TimeoutError    struct { *APIError }  // client-side timeout; StatusCode == 0
```

`Detail`, `Code`, and `Issues` are read from every error response, whatever its status. What today's API sends:

| Error | Status | Body | Reads as |
| --- | --- | --- | --- |
| Unknown query parameter | 400 | `{"error": "Unknown query parameter: 'awarding_agnecy'. Did you mean: 'awarding_agnecy' -> 'awarding_agency'?"}` | `Detail` holds the message and its did-you-mean; `Code` and `Issues` are empty |
| Shape error | 400 | `{"error": "Invalid shape", "issues": [{"path": "recipient.uei_typo", "reason": "unknown_field"}], "available_fields": {...}}` | `Detail` is `Invalid shape`; each `Issues` entry has `Path` and `Reason` |
| Tier gate | 403 | `{"error": "...", "code": "tier_required", "required_tier": "Small", "current_tier": "Free", ...}` | `Detail` and `Code` |
| Rate limit | 429 | `{"detail": "Rate limit exceeded for daily. ...", "wait_in_seconds": 61080}` | `Detail`, plus `RetryAfter` and `LimitType` on `*RateLimitError` |
| Not found | 404 | `{"error": "No result found matching your query for entity."}` | `Detail` |

The fuller `Code` on every error and `Issues` with `Location`, `Expected`, `Received`, and `Suggestion` arrive with makegov/tango#4385. Until then, check `len(Issues)` before indexing it, and read the parameter a 400 names from `Detail`.

Every typed child embeds `*APIError` and implements `Unwrap() error`, so `errors.As` traverses the chain cleanly:

```go
import "errors"

agency, err := client.GetAgency(ctx, "BOGUS", nil)
if err != nil {
    var nf *tango.NotFoundError
    if errors.As(err, &nf) {
        log.Println("agency not found")
        return
    }

    var rle *tango.RateLimitError
    if errors.As(err, &rle) {
        log.Printf("rate limited; retry after %ds (limit: %s)", rle.RetryAfter, rle.LimitType)
        return
    }

    var ve *tango.ValidationError
    if errors.As(err, &ve) {
        log.Printf("bad request: %s (server detail: %v)", ve.Message, ve.ResponseData)
        return
    }

    var te *tango.TimeoutError
    if errors.As(err, &te) {
        log.Printf("timed out: %s", te.Message)
        return
    }

    // Catch-all
    var ae *tango.APIError
    if errors.As(err, &ae) {
        log.Printf("api error: status=%d message=%q", ae.StatusCode, ae.Message)
        return
    }

    return err
}
```

### Validation error message extraction

On `400`, the SDK extracts a useful message from common Tango error-body shapes:

- `{"detail": "..."}` (DRF default)
- `{"message": "..."}` or `{"error": "..."}` (top-level shorthand)
- The first string value in a field-error map (e.g. `{"recipient_uei": "Invalid format."}`)
- The first string in a field-error array

If none of those shapes match, `ValidationError.Message` falls back to `"invalid request parameters"` and the raw decoded body is preserved on `ResponseData`.

### Client-side validation

A handful of methods reject inputs locally before any network call. Examples:

- `GetEntity(ctx, "")` → `*ValidationError{"entity key is required"}`.
- `Resolve(ctx, ResolveInput{Name: ""})` → `*ValidationError{"Resolve: Name is required"}`.
- `CreateWebhookEndpoint(ctx, WebhookEndpointCreateInput{Name: ""})` → `*ValidationError{"CreateWebhookEndpoint: Name is required ..."}`.

These also unwrap to `*APIError` (StatusCode `0`), so the same `errors.As` chain works.

### Breaking change: shaped results are typed models

Every list, iterator, and get on a shaped resource returns its typed model instead of `Record`. Callers that previously did `agency["name"]` should switch to the named fields:

```go
agency, err := client.GetAgency(ctx, "9700", nil)
if err != nil {
    var nf *tango.NotFoundError
    if errors.As(err, &nf) { /* ... */ }
    return err
}

if agency.Name != nil {
    fmt.Println(*agency.Name)
}

// Keys the model doesn't name, such as a field the server adds later, are preserved on AgencyRecord.Extra.
if dept, ok := agency.Extra["new_field"]; ok { /* ... */ }
```

Pointer fields (`*string`, `*int`, etc.) distinguish "server omitted the field" from "server set it to zero". See `shaped_models.go` for the decoding pattern and [`API_REFERENCE.md`](API_REFERENCE.md) for each method's model.

## Rate-limit observability

After every completed request (success or error), the client snapshots the rate-limit headers and exposes them via two accessors:

```go
info := client.RateLimitInfo()
fmt.Printf("%d/%d remaining; resets in %ds; type=%q\n",
    info.Remaining, info.Limit, info.ResetIn, info.LimitType)

if info.RetryAfter > 0 {
    fmt.Printf("server is asking us to back off for %ds\n", info.RetryAfter)
}

// All response headers from the last request (X-Request-Id, X-Tango-Trace-Id, etc.)
headers := client.LastResponseHeaders()
fmt.Println("request id:", headers.Get("X-Request-Id"))
```

`RateLimitInfo` fields are populated from the canonical headers (`X-RateLimit-Remaining`, `X-RateLimit-Limit`, `X-RateLimit-Reset`, `X-RateLimit-Type`, `Retry-After`). When a header is missing or unparseable, the integer fields are `-1` (and `LimitType` is `""`). `client.RateLimitInfo()` returns `nil` before any request has completed.

`client.LastResponseHeaders()` returns a clone of the response headers — modifying the returned map does not affect future requests.

Both accessors are safe to call concurrently with in-flight requests.

## Custom HTTP client

Inject a custom `*http.Client` via `WithHTTPClient`. Common reasons: proxying, tracing, retry instrumentation, swapping `*http.Transport`.

```go
import (
    "net/http"
    "github.com/makegov/tango-go/v3"
)

tr := &http.Transport{
    Proxy: http.ProxyFromEnvironment,
    // ... custom transport config ...
}

logging := &loggingTransport{Wrapped: tr}

client := tango.NewClient(
    tango.WithAPIKey(os.Getenv("TANGO_API_KEY")),
    tango.WithHTTPClient(&http.Client{Transport: logging}),
)
```

> **Note.** Any `Timeout` set on your custom `*http.Client` is ignored — the SDK manages per-attempt timeouts via `context.WithTimeout(ctx, cfg.timeout)`. To override the SDK's timeout, use `WithTimeout`.

## Iterator surface

Every `List*` method that paginates has a sibling `Iterate*` method that returns `*tango.Iterator[T]` over the same model the list returns. The iterator walks every page automatically, starting at the `Page` or `Cursor` you set (so it can resume where an earlier walk stopped) and then following the server's `next` URL by `?page=` or `?cursor=`.

### Classic loop (works on any Go 1.22+)

```go
it := client.IterateContracts(ctx, &tango.ListContractsOptions{
    AwardingAgency: []string{"9700"},
    FiscalYear:     "2025",
})

for it.Next() {
    c := it.Item()
    if c.PIID != nil {
        fmt.Println(*c.PIID)
    }
}
if err := it.Err(); err != nil {
    log.Fatal(err)
}
```

### Range-over-func (Go 1.23+)

`Iterator[T].Seq()` returns `iter.Seq2[T, error]`:

```go
for c, err := range client.IterateContracts(ctx, opts).Seq() {
    if err != nil {
        return err
    }
    if c.PIID != nil {
        fmt.Println(*c.PIID)
    }
}
```

Breaking out of the range loop stops the iterator from fetching the next page — useful when you only need the first N matches.

### Semantics

- `Next()` returns `true` when `Item()` is valid; `false` when iteration is finished or an error occurred.
- `Item()` returns the current item; valid only immediately after a `true` return from `Next()`.
- `Err()` returns the error that ended iteration, if any. Nil when the iterator exhausted cleanly.
- `Seq()` yields `(item, nil)` for each result and a single trailing `(zero, err)` if iteration fails. The `Next/Item/Err` surface remains usable — `Seq` is additive sugar.

## Targeting staging or local

```go
client := tango.NewClient(
    tango.WithAPIKey(os.Getenv("TANGO_API_KEY")),
    tango.WithBaseURL("http://localhost:8000"),
)
```

The trailing slash is optional and is normalized away. Use `TANGO_BASE_URL` if you want the same code to pick up the right host based on the environment.
