# Tango Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/makegov/tango-go/v3.svg)](https://pkg.go.dev/github.com/makegov/tango-go/v3)
[![Go Version](https://img.shields.io/github/go-mod/go-version/makegov/tango-go.svg)](https://pkg.go.dev/github.com/makegov/tango-go/v3)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

> **Current version — v3.0.0.** Semantic versioning: a breaking change ships as a new major version under a new `/vN` module path.

Official Go SDK for the [Tango API](https://tango.makegov.com) — federal contracts, IDVs, entities, opportunities, grants, vehicles, and more, with dynamic response shaping so you fetch only the fields you need.

This Go SDK ships the full transport, error model, retry/rate-limit handling and webhook signing, and covers the same public resources as the sibling `tango-node` and `tango-python` SDKs; see [CHANGELOG.md](CHANGELOG.md) for what's shipped.

## Features

- **Dynamic response shaping** — every shaped route sends its built-in preset by default; pass another of the 43 presets or a custom comma-separated field selector to request exactly the fields you need.
- **Typed errors** — `*AuthError`, `*NotFoundError`, `*ValidationError`, `*RateLimitError`, `*TimeoutError`, `*APIError`, all composable via `errors.As` / `errors.Is`.
- **Smart retries** — `GET` requests back off and retry on 5xx, 408, short 429 waits, timeouts, and transport errors, honoring the server's own wait; writes are never retried.
- **Generic pagination** — `PaginatedResponse[T]` envelope + an `Iterator[T]` beside every paged list that walks every page for you.
- **Webhook signing** — drop-in verification of Tango's timestamped HMAC-SHA256 signature, `http.Handler` middleware included.
- **Standard-library only** — no transitive dependencies.

## Installation

```bash
go get github.com/makegov/tango-go/v3
```

Requires Go 1.23 or later (for `Iterator[T].Seq()`'s `iter.Seq2`).

## Quick Start

### Initialize the client

```go
import "github.com/makegov/tango-go/v3"

client := tango.NewClient(
    tango.WithAPIKey("your-api-key"),
)
```

Or, when `TANGO_API_KEY` is set in the environment:

```go
client := tango.NewClient()
```

### List agencies

```go
page, err := client.ListAgencies(ctx, nil)
if err != nil {
    log.Fatal(err)
}
for _, agency := range page.Results {
    if agency.Code != nil && agency.Name != nil {
        fmt.Println(*agency.Code, *agency.Name)
    }
}
```

### Get a specific agency

`GetAgency` returns a typed `*AgencyRecord` — use the named fields, or `agency.Extra` for anything the server adds that isn't first-classed yet.

```go
agency, err := client.GetAgency(ctx, "9700", nil)
if err != nil {
    log.Fatal(err)
}
fmt.Println(*agency.Name) // "Department of Defense"
```

### Search contracts with a minimal shape

```go
page, err := client.ListContracts(ctx, &tango.ListContractsOptions{
    ListOptions:    tango.ListOptions{Limit: 25, Shape: tango.ShapeContractsMinimal},
    AwardingAgency: []string{"9700"},
    AwardDateGte:   "2024-01-01",
    Sort:           "award_date",
    Order:          "desc",
})
```

### Walk every contract matching a filter

```go
iter := client.IterateContracts(ctx, &tango.ListContractsOptions{
    AwardingAgency: []string{"9700"},
    FiscalYear:     "2025",
})
for iter.Next() {
    c := iter.Item()
    if c.PIID != nil && c.TotalContractValue != nil {
        fmt.Println(*c.PIID, *c.TotalContractValue)
    }
}
if err := iter.Err(); err != nil {
    log.Fatal(err)
}
```

### Get a fully-shaped entity

```go
entity, err := client.GetEntity(ctx, "ABC123DEF456", &tango.GetEntityOptions{
    Shape: tango.ShapeEntitiesComprehensive,
})
```

## Authentication

### With API key

```go
client := tango.NewClient(tango.WithAPIKey("your-key"))
```

### From environment variable (`TANGO_API_KEY`)

```bash
export TANGO_API_KEY=your-key
```

```go
client := tango.NewClient()
```

You can also override the base URL via `TANGO_BASE_URL` or `tango.WithBaseURL("https://staging.tango.makegov.com")` — useful for staging environments.

## Core Concepts

### Dynamic Response Shaping

Most list and get endpoints accept a `shape` parameter. The SDK ships 29 presets:

```go
// Use a preset
page, _ := client.ListContracts(ctx, &tango.ListContractsOptions{
    ListOptions: tango.ListOptions{Shape: tango.ShapeContractsMinimal},
})

// Or roll your own
page, _ = client.ListContracts(ctx, &tango.ListContractsOptions{
    ListOptions: tango.ListOptions{Shape: "key,piid,recipient(uei,display_name)"},
})
```

### Default shapes

A call that leaves `Shape` empty sends the route's `Shape*` preset: the SDK's minimal default, so a call with no shape gets the same fields in every Tango SDK. That is `tango.DefaultShapeModeMinimal`, and it is the default. To take the API's own default for the route instead, which is usually wider, switch the whole client:

```go
client := tango.NewClient(tango.WithDefaultShapeMode(tango.DefaultShapeModeAPIDefault))
```

A call's own shaping always wins over the mode: a `Shape` field list or preset is sent as given, and `ServerDefaultShape: true` sends no shape in either mode. See [`docs/SHAPES.md`](docs/SHAPES.md#default-shapes).

### Pagination

Each list route pages one way, and the SDK sends only that route's paging param. The award lists (contracts, IDVs, OTAs, OTIDVs, their entity, agency, and IDV sub-lists, and the four assistance award lists) page by `Cursor`; every other list pages by `Page`. `PaginatedResponse[T]` carries both `Next` (the full URL) and `Cursor` (extracted from `Next` for keyset endpoints). On a combined opportunities listing, `UpstreamWarnings` lists the parts the API could not include in that page, such as `ebuy: unavailable`.

```go
page, _ := client.ListIDVs(ctx, &tango.ListIDVsOptions{
    ListOptions: tango.ListOptions{Limit: 50},
})
// Fetch the next page:
nextPage, _ := client.ListIDVs(ctx, &tango.ListIDVsOptions{
    ListOptions: tango.ListOptions{Limit: 50, Cursor: page.Cursor},
})
```

Or just iterate:

```go
iter := client.IterateIDVs(ctx, nil)
for iter.Next() {
    // iter.Item() is the next IDV
}
```

### Rate limits

After each request, `client.RateLimitInfo()` returns a snapshot of the rate-limit headers:

```go
info := client.RateLimitInfo()
fmt.Printf("%d/%d remaining; resets in %ds\n", info.Remaining, info.Limit, info.ResetIn)
```

The client retries a `GET` that hits a 429 when the server's wait is 10 seconds or less. A longer wait, such as a daily-limit lockout, comes back at once as `*RateLimitError` with the full wait in `RetryAfter`.

### Webhook verification

```go
import "github.com/makegov/tango-go/v3/webhooks"

http.Handle("/tango-webhook", webhooks.Middleware(os.Getenv("WEBHOOK_SECRET"),
    http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // X-Tango-Webhook-Signature verified; r.Body is reset and ready to read
        var delivery map[string]any
        json.NewDecoder(r.Body).Decode(&delivery)
        // process delivery...
        w.WriteHeader(http.StatusNoContent)
    }),
))
```

For lower-level use:

```go
err := webhooks.VerifyTimestamped(rawBody, r.Header.Get(webhooks.TimestampedSignatureHeader), secret)
```

Verification rejects a delivery whose timestamp is more than 300 seconds from now (`webhooks.WithTolerance` changes that) and accepts the old secret during a rotation through `webhooks.WithAdditionalSecrets`. The deprecated body-only `X-Tango-Signature` header is checked only with `webhooks.WithLegacyFallback()`; see [`docs/WEBHOOKS.md`](docs/WEBHOOKS.md#migrating-from-x-tango-signature).

## Error Handling

Every error returned by the SDK can be unwrapped to one of the typed error types:

```go
_, err := client.GetAgency(ctx, "bogus", nil)
var nf *tango.NotFoundError
if errors.As(err, &nf) {
    // handle 404 specifically
}

var rle *tango.RateLimitError
if errors.As(err, &rle) {
    log.Printf("rate limited; retry after %ds (limit type: %s)", rle.RetryAfter, rle.LimitType)
}

// Catch-all
var apiErr *tango.APIError
if errors.As(err, &apiErr) {
    log.Printf("status=%d code=%s detail=%s", apiErr.StatusCode, apiErr.Code, apiErr.Detail)
    for _, issue := range apiErr.Issues {
        log.Printf("%s: %s", issue.Path, issue.Reason)
    }
}
```

`Detail` is the body's `detail`, else its `error`, which is what most of today's 4xx bodies send (an unknown query parameter's did-you-mean included). Today's API sends `Code` on a few errors such as a tier gate, and `Issues` only on a shape error, as `Path` and `Reason`; the full `Code` and `Issues` arrive with makegov/tango#4385. See [`docs/CLIENT.md`](docs/CLIENT.md#error-model).

`tango.IsRetryable(err)` reports whether the SDK considers `err` retryable (it already retries internally — this helper is for callers building their own retry policies).

## API Methods

The SDK exposes about 220 methods on `*Client` covering the public resources the sibling Node/Python SDKs cover. The most-used 15 are listed here; the **full method-by-method reference lives in [`docs/API_REFERENCE.md`](docs/API_REFERENCE.md)**.

Every list, iterator, and get on a shaped resource returns a typed model (`ContractRecord`, `EntityRecord`, `OpportunityRecord`, and so on). Every field is a pointer, slice, or map that stays nil when your shape leaves it out, nested expands are typed structs, and `Extra` keeps any key the model doesn't name. The fixed-schema endpoints return typed structs too: transactions return `AwardTransaction`, metrics `*MetricsResponse`, version `*APIVersion`, and so on.

| Resource | List | Get | Iterate |
| ---- | ---- | ---- | ---- |
| Agencies | `ListAgencies` | `GetAgency` | — |
| Contracts | `ListContracts` | `GetContract` | `IterateContracts` |
| Entities | `ListEntities` | `GetEntity` | `IterateEntities` |
| IDVs | `ListIDVs` | `GetIDV` | `IterateIDVs` |
| Vehicles | `ListVehicles` | `GetVehicle` | `IterateVehicles` |
| OTAs | `ListOTAs` | `GetOTA` | `IterateOTAs` |
| OTIDVs | `ListOTIDVs` | `GetOTIDV` | `IterateOTIDVs` |
| Opportunities | `ListOpportunities` _(eBuy rows decode with `AsEbuyOpportunity`)_ | `GetOpportunity` | `IterateOpportunities` |
| Notices | `ListNotices` | `GetNotice` | `IterateNotices` |
| Forecasts | `ListForecasts` | `GetForecast` | `IterateForecasts` |
| Grants | `ListGrants` | `GetGrant` | `IterateGrants` |
| Financial-assistance awards _(grants, loans, direct payments, other)_ | `ListAssistanceGrants` / `Loans` / `DirectPayments` / `Other` | `GetAssistanceGrant` / `Loan` / `DirectPayment` / `Other` | `IterateAssistance…` |
| Subgrants _(assistance subawards)_ | `ListSubgrants`, `ListAssistance{Grant,Loan,DirectPayment,Other}Subgrants`, `ListEntitySubgrants` | `GetSubgrant` | `IterateSubgrants` and siblings |
| Budget accounts | `ListBudgetAccounts` | `GetBudgetAccount` | `IterateBudgetAccounts` |
| Protests | `ListProtests` | `GetProtest` | `IterateProtests` |
| Contract appeals | `ListContractAppeals` | `GetContractAppeal` | `IterateContractAppeals` |
| Federal Register documents | `ListFederalRegisterDocuments` | `GetFederalRegisterDocument` *(by uuid)* | `IterateFederalRegisterDocuments` |
| Award announcements *(the Department of War's daily contracts release, plus `makegov_generated` rows written by MakeGov from FPDS data with a language model, which are not government text)* | `ListAwardAnnouncements` | `GetAwardAnnouncement` *(by uuid)* | `IterateAwardAnnouncements` |
| SLED opportunities / forecasts | `ListSledOpportunities` / `ListSledForecasts` | `GetSledOpportunity` / `GetSledForecast` | `IterateSledOpportunities` / `IterateSledForecasts` |
| Exclusions | `ListExclusions` | `GetExclusion` | `IterateExclusions` |
| DIBBS RFQs / RFPs / awards | `ListDibbsRfqs` / `ListDibbsRfps` / `ListDibbsAwards` | `GetDibbsRfq` / `GetDibbsRfp` / `GetDibbsAward` | `IterateDibbs…` |
| SBIR topics / solicitations | `ListSbirTopics` / `ListSbirSolicitations` | `GetSbirTopic` / `GetSbirSolicitation` | `IterateSbir…` |
| GSA eBuy requests *(Pro+, scoped to your linked contracts)* | `ListEbuyRequests` | `GetEbuyRequest` | `IterateEbuyRequests` |
| IT Dashboard | `ListItDashboard` | `GetItDashboard` | `IterateItDashboard` |
| NAICS / PSC | `ListNAICS` / `ListPSC` | `GetNAICS` / `GetPSC` | — |
| Webhooks (CRUD) | `ListWebhookEndpoints` / `ListWebhookAlerts` | `Get…` / `Create…` / `Update…` / `Delete…`, `RotateWebhookEndpointSecret` | — |

Sub-resources and lookups are also covered: `ListEntityContracts` / `IDVs` / `OTAs` / `OTIDVs` / `Subawards` / `Lcats`, `GetEntityBudgetFlows`, `ListContractSubawards` / `Transactions`, `ListAssistance{Grant,Loan,DirectPayment,Other}Transactions` / `Listings`, `GetBudgetAccountQuarters` / `Recipients`, `GetSubaward`, `ListSledOpportunityRevisions`, `GetSledCoverage`, `GetEbuyAttachmentURL`, `GetEbuyAccess`, `ListIDVAwards` / `ChildIDVs` / `Transactions` / `Lcats`, `ListAgencyAwardingContracts` / `FundingContracts`, `ListVehicleAwardees` / `Orders`, `ListOTIDVAwards`, `ListGsaElibraryContracts`, `ListBusinessTypes`, `ListOffices`, `ListDepartments` *(deprecated)*, `ListMasSins`, `ListAssistanceListings`, `ListLcats`, plus all three metrics getters (`GetNAICSMetrics` / `GetPSCMetrics` / `GetEntityMetrics`) and the dispatcher `ListMetrics`. Meta: `Resolve`, `Validate`, `GetVersion`, `ListAPIKeys`. Webhook signing: `webhooks.VerifyTimestamped` / `VerifyRequest` / `Middleware` / `GenerateTimestamped` / `ParseTimestamped`, plus the deprecated `Generate` / `Verify` / `Parse` for the legacy header.

See [`docs/API_REFERENCE.md`](docs/API_REFERENCE.md) for full signatures, filter fields, and quirks per method.

## Project Structure

```
.
├── client.go          # Client + NewClient + accessors
├── options.go         # Functional options
├── transport.go       # HTTP, auth, retries, rate-limit parsing
├── errors.go          # Typed error tree
├── pagination.go      # PaginatedResponse[T] + Iterator[T]
├── shapes.go          # Shape preset constants + DefaultBaseURL
├── internal.go        # ListOptions + generic helpers
├── version.go         # SDK version constant
├── contracts.go       # ListContracts + IterateContracts
├── entities.go        # ListEntities + GetEntity + IterateEntities
├── idvs.go            # ListIDVs + GetIDV + IterateIDVs
├── vehicles.go        # ListVehicles + GetVehicle
├── opportunities.go   # opportunities, notices, forecasts, grants
├── lookups.go         # agencies, organizations, NAICS, PSC, subawards, version
├── resolve.go         # Resolve + Validate
├── client_test.go     # Transport + resource tests
├── webhooks/
│   ├── signing.go     # Generate / Verify / Parse
│   ├── handler.go     # VerifyRequest + Middleware
│   └── signing_test.go
├── examples/          # Runnable example programs
├── CHANGELOG.md
├── LICENSE
└── README.md
```

## Development

```bash
go test ./...            # run unit tests
go test -race ./...      # with the race detector
go vet ./...             # static checks
```

## Requirements

- Go **1.23** or later.

## Documentation

In-repo guides under [`docs/`](docs/):

- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) — package layout, request lifecycle, design rationale
- [`docs/CLIENT.md`](docs/CLIENT.md) — `NewClient` options, env vars, retry semantics, error model, rate-limit observability, iterator surface
- [`docs/API_REFERENCE.md`](docs/API_REFERENCE.md) — method-by-method reference for every public method (about 220)
- [`docs/SHAPES.md`](docs/SHAPES.md) — shape grammar, the 21 `Shape*` presets, `Flat` / `FlatLists`, trade-offs
- [`docs/WEBHOOKS.md`](docs/WEBHOOKS.md) — receiving deliveries, CRUD methods, troubleshooting

External:

- SDK reference: <https://pkg.go.dev/github.com/makegov/tango-go/v3>
- API reference: <https://docs.makegov.com>
- Sibling SDKs: [`@makegov/tango-node`](https://github.com/makegov/tango-node) · [`tango-python`](https://github.com/makegov/tango-python)

## License

MIT — see [LICENSE](LICENSE).

## Support

Open an issue at <https://github.com/makegov/tango-go/issues> or email support@makegov.com.

## Contributing

PRs welcome. Run `go test ./...` and `go vet ./...` before opening. For larger work, open an issue first so we can align on the API shape — public methods on `*Client` are a stability surface from 1.0.0 onward.
