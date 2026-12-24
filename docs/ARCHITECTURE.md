# Architecture

A walk-through of how `github.com/makegov/tango-go/v3` is laid out, why it is shaped the way it is, and what happens when you call a method on `*Client`. Read this first if you want to extend the SDK; the other docs are reference material.

## Package layout

```text
github.com/makegov/tango-go/v3         (package tango)
├── client.go              # Client struct + NewClient + observability accessors
├── options.go             # Functional options (With*)
├── transport.go           # HTTP, auth, retries, rate-limit parsing
├── errors.go              # Typed error tree + IsRetryable
├── pagination.go          # PaginatedResponse[T] + Iterator[T] (+ Seq)
├── internal.go            # ListOptions + listGeneric/getGeneric/postGeneric/patchGeneric
├── shapes.go              # Shape* preset constants, DefaultShapeMode, and DefaultBaseURL
├── version.go             # const Version
├── models.go              # AgencyRecord and the webhook models
├── shaped_models.go       # unmarshalShaped, marshalShaped, and CodeDescription
├── generate.go            # the go:generate line for the models below
├── award_models.go        # generated: contract, IDV, OTA, OTIDV, vehicle, subaward, subgrant, GSA eLibrary, and LCAT models
├── opportunity_models.go  # generated: opportunity, notice, forecast, grant, SLED, eBuy, SBIR, and DIBBS models
├── entity_models.go       # generated: entity, organization, office, budget, IT Dashboard, exclusion, Federal Register, announcement, and protest models
├── reference_models.go    # generated: NAICS, PSC, MAS SIN, business type, and assistance listing models
├── shared_models.go       # generated: nested types several families share
├── assistance_models.go   # generated: nested assistance-award types
├── contracts.go           # ListContracts + GetContract + IterateContracts + contract sub-routes
├── entities.go            # ListEntities + GetEntity + IterateEntities
├── entity_subresources.go # ListEntityContracts / IDVs / OTAs / OTIDVs / Subawards / Lcats + GetEntityBudgetFlows
├── idvs.go                # ListIDVs + GetIDV + IterateIDVs
├── idv_subresources.go    # ListIDVAwards / ChildIDVs / Transactions / Lcats
├── vehicles.go            # ListVehicles + GetVehicle + IterateVehicles
├── vehicle_subresources.go# ListVehicleAwardees + ListVehicleOrders
├── opportunities.go       # Opportunities / Notices / Forecasts / Grants + iterators
├── lookups.go             # Agencies, Organizations, NAICS, PSC, Subawards, Version
├── agency_subresources.go # ListAgencyAwardingContracts / FundingContracts
├── offices.go             # ListOffices + GetOffice
├── departments.go         # ListDepartments + GetDepartment and DepartmentRecord (deprecated upstream)
├── business_types.go      # ListBusinessTypes + GetBusinessType
├── mas_sins.go            # ListMasSins + GetMasSin
├── assistance_listings.go # ListAssistanceListings + GetAssistanceListing
├── assistance_awards.go   # Assistance grants / loans / direct payments / other + transactions + listings
├── assistance_award_models.go # AssistanceAwardRecord, AssistanceTransaction, AssistanceAwardListing, and their hand-written nested types
├── subgrants.go           # Subgrants: ListSubgrants + GetSubgrant + per-award and entity subgrant lists
├── otas.go                # OTAs / OTIDVs / OTIDV Awards (+ iterators)
├── protests.go            # Protests and ProtestRecord
├── contract_appeals.go    # Contract appeals and ContractAppealRecord
├── federal_register.go    # Federal Register documents
├── award_announcements.go # Award announcements
├── sled.go                # State, local and education procurement
├── budget.go              # Budget accounts + quarters + recipients
├── exclusions.go          # SAM exclusions
├── dibbs.go               # DIBBS RFQs / RFPs / awards
├── sbir.go                # SBIR/STTR topics + solicitations
├── ebuy.go                # GSA eBuy requests, attachment URLs, access check
├── itdashboard.go         # IT Dashboard investments
├── gsa.go                 # GSA eLibrary contracts
├── lcats.go               # ListLcats router → entity or IDV sub-resource
├── metrics.go             # GetNAICSMetrics / GetPSCMetrics / GetEntityMetrics + ListMetrics
├── api_keys.go            # ListAPIKeys (typed []APIKey)
├── webhooks_api.go        # Webhook endpoint + alert CRUD (server side)
└── webhooks/              # SUBPACKAGE — signing + verification
    ├── signing.go         # Generate / Verify / Parse
    └── handler.go         # VerifyRequest + Middleware
```

There are exactly two packages:

- **`tango`** (everything at root) — the API client. About 220 exported methods on `*Client`, plus typed errors, options, paginated responses, and the shape preset constants.
- **`tango/webhooks`** (one subdirectory) — HMAC-SHA256 signing + verification helpers, with no dependency on the API client. A webhook receiver that only needs to verify deliveries can import this package alone.

### Why flat-at-root?

Idiomatic Go (think `slack-go/slack`, `google/go-github`, the `net/http` standard library) puts all of the package surface at one level. The alternative — Stripe-style sub-packages per resource (`tango/contracts`, `tango/entities`, ...) — would force callers to write `contracts.New(...)`, fragment the documentation, and make discoverability worse for a single-product SDK with about 220 methods. Flat scales fine well past that.

The only justified subpackage is `webhooks/` because signature verification has a fundamentally different consumer profile: a webhook receiver service shouldn't pull the HTTP client, the retry loop, the rate-limit state machine, or any of the resource methods just to compute an HMAC.

### Typed models

Every method on a shaped resource returns that resource's typed model: `ListContracts` returns `*PaginatedResponse[ContractRecord]`, `IterateContracts` an `*Iterator[ContractRecord]`, and `GetContract` a `*ContractRecord`. Each model's fields are exactly the prod API's shape contract for the resource (its `runtime.shape` in the Tango API's filter and shape contract), so any field or expand a shape can name has a typed home, and one model serves every route that returns the same payload (the agency, entity, IDV, and vehicle contract lists all return `ContractRecord`). Every field is optional, because a shape can omit anything: scalars are pointers, and lists and maps are nil when absent. Nested expands are their own models, shared where the API reuses a payload (`AwardOffice`, `CodeDescription`, `RecipientRef`).

Shaped models decode through `unmarshalShaped` (`shaped_models.go`), one field at a time. The API passes many values through as its sources carry them, so one field can arrive as more than one JSON type, and each field reads every form of its concept into its one type (`lenient.go`): a code or identifier string takes a JSON number (`541512` reads `"541512"`), a count takes a digit string, an amount takes a decimal string (`"0.00"`), and a flag takes `"Y"`, `"N"`, `"true"`, or `"false"`. A date is a `*Date`, a calendar date at midnight UTC that reads `YYYY-MM-DD` and the compact `YYYYMMDD` some sources send and writes `YYYY-MM-DD`; a datetime is a `*time.Time` that reads ISO 8601 with or without an offset, a value with none being UTC, and writes RFC 3339. A date or datetime that doesn't parse fails its field like any other mistyped value, so it lands in `Extra` rather than reading as nil. A key the model doesn't name (a field the API adds later, or the dotted keys of a `Flat` response) lands in the model's `Extra map[string]any`, and so does a value that fits none of its field's forms, so a custom shape or a server-side type change never fails the call. Where a name is both a leaf and an expand, such as `set_aside`, the expand's model also accepts the bare value the leaf returns. Encoding runs the other way through `marshalShaped`: `json.Marshal` on a model, or on any nested model, writes its typed fields plus every `Extra` key, and a typed field wins when both name a key. It leaves out only a field the response didn't send (a nil pointer, slice, or map), so an empty list such as a clean row's `source_anomalies: []` stays `[]`, and a decoded `Flat` row or custom-shape row re-encodes with nothing dropped.

Fixed-schema endpoints return their own typed structs, decoded the same way: `ListAPIKeys` (`[]APIKey`), `Resolve` (`*ResolveResult`), `Validate` (`*ValidateResult`), `GetEbuyAccess`, the contract and IDV transaction routes (`AwardTransaction`, the model of an award's `transactions` expand), the assistance transaction and listing sub-routes, budget quarters and recipients (`BudgetAccountQuarter`, `BudgetAccountRecipient`), entity budget flows (`EntityBudgetFlow`), the three metrics routes (`*MetricsResponse`), `GetVersion` (`*APIVersion`), SLED coverage (`*SledCoverage`) and revisions (`SledOpportunityRevision`, the model of the `revisions` expand), and the webhook endpoint, alert, event-type, sample-payload, and test-delivery methods. A route's rows reuse the shaped model of a payload they carry whole, so a metrics owner is a `CodeDescription` or an `AwardRecipient`, and get their own model for a payload they cut down, so a budget flow's `contracts` are the minimal `BudgetFlowContract`; `fixed_models_test.go` checks each hand-written struct against the pinned `observed-types.json`.

### Generated models

`go generate ./...` runs `internal/gen/models`, which writes `types.json`, the `*_models.go` files marked generated, and `testdata/shaped_models.json`. Its inputs are pinned in that directory:

- `contract.json` is the Tango API's filter and shape contract at the API version and commit its `meta` names, trimmed to each resource's `runtime.shape` tree. A contract that publishes response field types carries them in that tree: each node's `field_types` (a field's `type`, an array's `items`, and `nullable`) and each expand's `many` (a list when true, one object when false, unknown when null).
- `observed-types.json` is the cross-SDK record of the JSON types prod sent at every path of every sampled response, with its example values stripped, so it holds types and no data. All four SDKs pin the same bytes and derive their types from them. It marks an object some rows send as JSON text (`string_kind: "json_object"`), which the generator types as the object, and collapses a map whose keys are data to `<map>.*`, whose type a field the contract names inside the map takes.
- `unobserved.json` types each field prod never sent a value for: the API's model field class (`DateTimeField`), or, for a field a serializer or shaping builder writes, or a key of the stored transaction snapshot, the JSON type it holds (`date`).
- `config.go` names the records and nested types, says which observed resources return each record, and holds the cases the trees can't express: an expand that reuses another model, a leaf with a fixed payload, a route that adds keys, a key prod sends that the contract's field list leaves out (`prodOnly`), a Y/N indicator the API sends as a string, typed a bool (`flagFields`), the FPDS award records whose choice fields share one type (`choiceCodeRecords`: a field any of them sends as a `{code, description}` object is a `CodeDescription` on all of them, a bare code reading into `Code`), the field a bare leaf's string decodes into (`bareLeaf`), and the expands and routes that return one payload, whose observations merge into one type (`payloads`: an award's `transactions` expand and the transaction routes, a SLED opportunity's `revisions` expand and its revisions route), with the keys a payload's bare leaf sends beyond the contract's field list (`leafKeys`: the whole stored transaction an award's bare `transactions` leaf returns).
- `or-filters.json` is the Tango API's classification of every contract filter param by how the API splits it; `or_filters_test.go` checks each typed filter against it.

`types.json` is derived, never edited: the generator walks each record's contract tree and types every key first from the response type the contract publishes for it, and where the contract says `unknown` or publishes nothing, from what prod sent there, merged across every route that returns the record; a string is a date (`*Date`) or a datetime (`*time.Time`) when every value looked like one, and a field prod only ever sent as null takes its `unobserved.json` type.

The contract's types map to Go like this:

| Contract type | Go type |
| --- | --- |
| `string`, `uuid`, `time` | `*string` |
| `integer` | `*int` |
| `number`, `decimal` | `*float64` |
| `boolean` | `*bool` |
| `date` | `*Date` |
| `datetime` | `*time.Time` |
| `object` | `map[string]any`, or `*CodeDescription` when prod sent `{code, description}` |
| `array` | `[]string` for `string`, `uuid`, `time`, `date`, or `datetime` items, `[]int` for `integer`, `[]float64` for `number` or `decimal`, `[]map[string]any` for `object`, else what prod sent or `[]any` |
| `json` | what prod sent, or `any` |
| `unknown`, or no entry | what prod sent, else the `unobserved.json` type |

An expand with `many: true` is a slice of its model and one with `many: false` a pointer to it; `many: null` falls back to what prod sent and `unobserved.json`. `nullable` changes nothing, since every field is already a pointer, slice, or map that stays nil when absent. The SDK's own rules still win over the contract: a `flagFields` entry is a bool, a code is a string whatever type the contract names, an amount a source sends as a decimal string is a float and a count it sends as a digit string an integer, a `string` field whose every sampled value was a date or datetime stays a `*Date` or `*time.Time`, and a `fieldOverride` still names the Go type. An `unobserved.json` entry for a field the contract types counts as read, so it stays as the fallback for an older contract.

The generator refuses to run when a key has no type from any source, when the contract's type contradicts what prod sent (a scalar, or an array's items, whose type after the SDK's own rules doesn't hold every JSON type prod sent there, such as an `integer` where prod sent only strings, or a `date` or `datetime` where prod's strings weren't that kind; a scalar where prod sent an object or a list, or the reverse; or an expand's `many` where prod sent the other), when an `unobserved.json` entry goes unused, when a hand-kept `leafStructs` type disagrees with what prod sent, or when `types.json` and `contract.json` disagree on any key. The fixture fills every contract key with a value shaped like what the API sends, never one derived from a Go type, twice: `decoded` in each field's one form, and `sent` in the other form the API may send it in, which must decode to `decoded`. The decode tests import each model and require every key, at every depth, to land in a typed field. CI regenerates and fails on any diff. To pick up a new contract or new observations, replace `contract.json` or `observed-types.json`, add an `unobserved.json` entry for any field the generator names, and regenerate. `AgencyRecord`, `DepartmentRecord`, `ProtestRecord`, `ContractAppealRecord`, and `AssistanceAwardRecord` stay hand-written for their field docs; the generator still types their nested expands, and the same decode tests cover them.

## Major components

### Client

`Client` is the entry point. Construct one with `NewClient(opts...)` and pass it around — it is safe for concurrent use across goroutines. Internally, it holds a `clientConfig` (resolved options) and a `rateLimitState` snapshot of the last-seen rate-limit headers.

There is no notion of per-request configuration that lives on the client (timeouts, retries, etc., are all resolved at construction). To deviate from the defaults on a specific call, construct a new client.

### Transport

`transport.go` owns the request loop: build URL → marshal body → set headers (`X-API-KEY`, `User-Agent`, `Accept`/`Content-Type`) → execute → read body → snapshot rate-limit headers → map status to the correct error type.

Retries are baked in (`(*Client).do` runs `attempt` up to `retries+1` times for a `GET` or `HEAD`, and once for anything else). A `GET` is retried when the response is `5xx`, `408`, or a `429` whose wait is 10 s or less, or when the request times out or fails in transit; a failure raised before the request is sent is not retried. Backoff is exponential (250ms × 2^attempt) capped at 10s; if the server says how long to wait (a `429`'s `wait_in_seconds` or `Retry-After`, a `5xx`'s `Retry-After`), that wins (still capped at 10s).

`do` returns the raw body bytes. Callers decode it themselves through the generic helpers in `internal.go` (so the transport stays free of generic type machinery).

### Error model

All HTTP-layer failures surface as one of:

- `*APIError` — base type; carries `StatusCode`, `Message`, `ResponseData`, and the body's `Detail`, `Code`, and `Issues` (see `CLIENT.md#error-model` for what the API sends today).
- `*AuthError` (401), `*NotFoundError` (404), `*ValidationError` (400), `*RateLimitError` (429), `*TimeoutError` — typed children that embed `*APIError`.

Every typed child implements `Unwrap() error`, so `errors.As(err, &tango.NotFoundError{})` and `errors.As(err, &tango.APIError{})` both work. `IsRetryable(err) bool` exposes the retry decision the SDK uses internally, in case a caller wants to drive its own retry policy on top.

### Pagination

`PaginatedResponse[T]` is the standard envelope (count, next, previous, page_metadata, meta, upstream_warnings, results), plus `CountType` from each response's `X-Results-CountType` header. The `Cursor` field is extracted from the `next` URL for keyset-paginated endpoints.

`Iterator[T]` walks every page of a paginated endpoint. Its interface is the canonical Go iteration pattern:

```go
for it.Next() {
    item := it.Item()
    // ...
}
if err := it.Err(); err != nil { /* ... */ }
```

It also exposes `Seq() iter.Seq2[T, error]` for Go 1.23+ range-over-func:

```go
for item, err := range it.Seq() {
    if err != nil { return err }
    // ...
}
```

The iterator auto-detects whether the server uses `?page=` or `?cursor=` based on the `next` URL it returns, so the same iterator works for both pagination styles.

### Shapes

`shapes.go` defines `DefaultBaseURL` and 21 `Shape*` constants that match the `ShapeConfig.*` enums in the Node and Python SDKs. Pass any of them (or your own comma-separated field selector) via the `Shape` field on a list/get options struct. See [`SHAPES.md`](SHAPES.md) for the field-selector grammar.

### Webhooks subpackage

`webhooks/` is independently importable. It exposes:

- `VerifyTimestamped(body, header, secret, ...VerifyOption) error` — check an `X-Tango-Webhook-Signature` value: constant-time, any `v1` matching, a 300-second timestamp tolerance by default.
- `VerifyRequest(r, secret, ...VerifyOption) ([]byte, error)` — read + verify an `*http.Request`, with body reset so downstream handlers can re-read.
- `Middleware(secret, next, ...VerifyOption) http.Handler` — `http.Handler` wrapper that rejects unsigned requests with 401.
- `GenerateTimestamped(body, at, secrets...) string` and `ParseTimestamped(header)` — build a header for tests, decompose one for debugging.
- `Generate`, `Verify`, and `Parse` — the deprecated body-only `X-Tango-Signature` header.

CRUD operations against the webhook _resource_ (create/list/update/delete endpoints + alerts on the server) are in the root package via `*Client.{List,Get,Create,Update,Delete}Webhook{Endpoint,Alert}` and `RotateWebhookEndpointSecret` — separate concern, separate dependency footprint.

## Request lifecycle

Below is what happens when you call `client.ListContracts(ctx, opts)`:

```mermaid
sequenceDiagram
    autonumber
    actor C as Caller
    participant M as Client.ListContracts
    participant Q as opts.toQuery()
    participant T as Client.do (retry loop)
    participant A as Client.attempt
    participant H as net/http
    participant P as decodePaginated[ContractRecord]

    C->>M: ListContracts(ctx, opts)
    M->>Q: build url.Values
    Q-->>M: q (filter + page + any shape the caller set), route preset
    M->>T: requestSpec{GET, /api/contracts/, q, preset}
    T->>T: add shape=preset unless q has a shape or the mode is DefaultShapeModeAPIDefault
    loop up to retries+1
        T->>A: attempt(ctx, spec)
        A->>A: buildURL + set X-API-KEY, User-Agent
        A->>H: httpClient.Do(req)
        H-->>A: resp / error
        A->>A: snapshot rate-limit headers
        alt 2xx
            A-->>T: raw bytes
            T-->>M: success
        else 4xx/5xx/timeout
            A-->>T: typed *APIError variant
            alt IsRetryable && attempt < max
                T->>T: sleep min(Retry-After, 250ms·2^n, 10s)
            else
                T-->>M: err
                M-->>C: err
            end
        end
    end
    M->>P: decodePaginated[ContractRecord](raw)
    P-->>M: *PaginatedResponse[ContractRecord]
    M-->>C: response, nil
```

A few details worth knowing:

- **Per-request context.** `attempt` wraps the caller's context with `context.WithTimeout(ctx, cfg.timeout)` when a timeout is configured. Caller-cancellation propagates normally; timeouts surface as `*TimeoutError`.
- **Body reads happen before status interpretation.** The body is read in full and the headers are snapshotted before any error variant is constructed. That keeps `client.RateLimitInfo()` and `client.LastResponseHeaders()` populated even when the call ends in an error.
- **Retries are at the request level, not the page level.** Pagination is built on top of the request layer, so each `Iterator.Next()` call retries independently.

## Extending the SDK

If you're adding a new resource method, the pattern is:

1. **Define `List<Resource>Options` and a `toQuery(r route) (url.Values, string, error)` method** that maps your typed fields to the canonical wire keys and returns the route preset `ListOptions.applyTo` hands back. Embed `ListOptions` for pagination + shape control unless the endpoint doesn't support it, and finish with `applyExtra` if the struct has `Extra`. Type a filter by how the API splits it, from `internal/gen/models/or-filters.json`: `[]string` sent with `setPipe` for an OR filter, `setComma` for `ordering` and the comma lists, and a `string` for the rest; add the route to `filterRoutes` in `or_filters_test.go`, which fails the build when a filter's type or encoding disagrees with that file. A route that reads only `page` and `limit` gets its own small options struct instead of `ListOptions`.
2. **Define the public `Client.List<Resource>` (and `Get<Resource>` if applicable)** as thin wrappers over `listGeneric[T]` / `getShaped[*T]` / `getGeneric[*T]` in `internal.go`, passing the preset as its own argument (`""` for an unshaped route), where `T` is the resource's typed model (add the resource to `internal/gen/models`, then `go generate ./...`; see [Generated models](#generated-models)) or, for a fixed-schema endpoint, a struct typed from tango's serializer and checked in `fixed_models_test.go` against `observed-types.json`. Pass the route's paging mode and defaults as `pageRoute(ShapeX)` or `cursorRoute(ShapeX)` (`""` for an unshaped default), and a retrieve's default shape to `getShaped`. The preset never goes into the query; `Client.do` applies the client's `DefaultShapeMode` to it. Validation of required path segments goes here, before the network call.
3. **Add `Iterate<Resource>`** beside every paged list with `iterate(ctx, opts, list)` in `pagination.go`; an options struct that doesn't embed `ListOptions` needs a `setPage` method.
4. **Don't add a new file unless the resource is large.** Sub-resources of an existing resource live next to it (e.g. `idv_subresources.go` next to `idvs.go`). Aim for files to stay under ~400 lines.
5. **Godoc every export.** Start the comment with the symbol name; mention the endpoint path in parens for `*Client` methods.

If you find yourself reaching for an external dependency, stop. The library is stdlib-only and that's a design constraint.

## Versioning

The current version is in `version.go` (`const Version`). The user-agent defaults to `tango-go/<Version>`. The constant is the single source of truth at the Go level; the git tag is the source of truth for `go get`.
