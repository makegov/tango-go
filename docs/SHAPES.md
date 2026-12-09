# Response Shaping

Dynamic response shaping is the Tango API's signature feature: instead of always receiving every field on a resource, you tell the server exactly which fields you want, and it returns only those. Payloads stay small, responses stay fast, and the SDK doesn't have to chase schema drift.

This guide explains the shape grammar, the built-in `Shape*` constants, the `Flat` / `FlatLists` modifiers, and the trade-offs to think about when picking a shape.

## What is a shape?

A shape is a comma-separated list of fields to return. The simplest shape is a flat field list:

```text
key,piid,award_date
```

You can nest fields with `parent(child1, child2)`:

```text
key,piid,recipient(display_name,uei),total_contract_value
```

You can request every field at a given level with `*`:

```text
key,piid,recipient(*)
```

You can alias fields with `::`:

```text
recipient::vendor(display_name,uei)
```

The full grammar:

```text
shape       := field_list
field_list  := field ("," field)*
field       := field_name [alias] [nested]
field_name  := identifier | "*"
alias       := "::" identifier
nested      := "(" field_list ")"
identifier  := [a-zA-Z_][a-zA-Z0-9_]*
```

> The SDK does not parse or validate shape strings client-side — it passes the value through to the server as the `shape` query parameter. The server returns `400` with a parse error in the body if the shape is malformed (surfaces as `*tango.ValidationError`).

## Using a shape

Every shaped list and get options struct has a `Shape` field (either directly, or via embedded `ListOptions` or `GetEntityOptions`). Leave it empty and the SDK sends the route's default preset (the table below), unless the client is set to the API's default (see [Default shapes](#default-shapes)). Pass `tango.ShapeServerDefault` to send no shape at all and take the API's own default for the route, which is usually wider. A few routes have no preset (the reference lists such as NAICS, PSC, and business types); with an empty `Shape` they send none.

```go
page, err := client.ListContracts(ctx, &tango.ListContractsOptions{
    ListOptions: tango.ListOptions{
        Shape: "key,piid,award_date,recipient(display_name)",
        Limit: 25,
    },
    AwardingAgency: "9700",
})
```

For convenience, the SDK ships preset constants. Use them when you don't need a custom selector:

```go
page, _ := client.ListContracts(ctx, &tango.ListContractsOptions{
    ListOptions: tango.ListOptions{Shape: tango.ShapeContractsMinimal},
})
```

## Default shapes

The client's default shape mode decides what a list, get, or iterator sends when its `Shape` is empty.

- **`tango.DefaultShapeModeMinimal`, the default.** The call sends the route's `Shape*` preset from the table below: `Shape*Minimal` on lists and most gets, and `Shape*Comprehensive` on the gets that have one. This is the SDK's minimal default, so a call with no shape gets the same fields in every Tango SDK.
- **`tango.DefaultShapeModeAPIDefault`.** The call sends no shape, so the API applies its own default for the route, which is usually wider.

Switch the whole client with `tango.WithDefaultShapeMode`:

```go
client := tango.NewClient(tango.WithDefaultShapeMode(tango.DefaultShapeModeAPIDefault))
```

Per call, the `Shape` you pass always wins over the mode:

| `Shape` on the call | `DefaultShapeModeMinimal` | `DefaultShapeModeAPIDefault` |
| --- | --- | --- |
| empty | the route's preset | no shape |
| a preset or your own field list | that shape | that shape |
| `tango.ShapeServerDefault` | no shape | no shape |

Both modes decode into the same typed models. The API's default can name fields a model doesn't, and those land in the model's `Extra` rather than failing the call.

## Shape preset constants

All the constants live in `shapes.go`. They mirror the `ShapeConfig.*` enums in `tango-node` and `tango-python` — same names, same field selectors — and each is the default for the methods listed beside it.

| Constant | Default for | Notes |
| -------- | ----------- | ----- |
| `ShapeContractsMinimal` | `ListContracts`, `GetContract`, `ListIDVAwards`, `ListOTIDVAwards`, `ListEntityContracts`, the agency contract lists | key, piid, award_date, recipient (name), description, total_contract_value |
| `ShapeIDVsMinimal` | `ListIDVs`, `ListIDVChildIDVs`, `ListEntityIDVs` | key, piid, award_date, recipient (name+UEI), value, obligated, idv_type |
| `ShapeIDVsComprehensive` | `GetIDV` | full IDV envelope incl. competition, legislative_mandates, transactions, subawards summary |
| `ShapeOTAsMinimal` | `ListOTAs`, `GetOTA`, `ListEntityOTAs` | key, piid, award_date, recipient, description, value, obligated |
| `ShapeOTIDVsMinimal` | `ListOTIDVs`, `GetOTIDV`, `ListEntityOTIDVs` | key, piid, award_date, recipient, description, value, obligated, idv_type |
| `ShapeSubawardsMinimal` | `ListSubawards`, `GetSubaward`, `ListContractSubawards`, `ListEntitySubawards` | award_key, prime_recipient (uei+name), subaward_recipient (uei+name) — server rejects `id` / `amount` here |
| `ShapeSubgrantsMinimal` | `ListSubgrants`, `GetSubgrant`, the per-award and entity subgrant lists | award_key, prime_recipient (uei+name), subgrant_recipient (uei+name) |
| `ShapeAssistanceAwardsMinimal` | the four assistance award lists and `Get` methods | key, FAIN, URI, dates, assistance type and listing, title, obligations, offices, recipient, place and period of performance |
| `ShapeBudgetAccountsMinimal` | `ListBudgetAccounts`, `GetBudgetAccount` | the API's own default shape: identity, lifecycle amounts, attribution, capped ratios, source_anomalies |
| `ShapeEntitiesMinimal` | `ListEntities` | uei, legal_business_name, cage_code, business_types |
| `ShapeEntitiesComprehensive` | `GetEntity` | UEI + names + NAICS/PSC + addresses + federal_obligations + congressional district |
| `ShapeOpportunitiesMinimal` | `ListOpportunities`, `GetOpportunity` | opportunity_id, title, solicitation_number, response_deadline, active |
| `ShapeNoticesMinimal` | `ListNotices`, `GetNotice` | notice_id, title, solicitation_number, posted_date |
| `ShapeForecastsMinimal` | `ListForecasts`, `GetForecast` | id, title, anticipated_award_date, fiscal_year, naics_code, status |
| `ShapeGrantsMinimal` | `ListGrants`, `GetGrant` | grant_id, opportunity_number, title, status, agency_code |
| `ShapeProtestsMinimal` | `ListProtests`, `GetProtest` | case_id, case_number, title, source_system, outcome, filed_date |
| `ShapeContractAppealsMinimal` / `Comprehensive` | `ListContractAppeals` / `GetContractAppeal` | the API's list and detail defaults; neither names the Enterprise-only `decision_text` |
| `ShapeFederalRegisterMinimal` / `Comprehensive` | `ListFederalRegisterDocuments` / `GetFederalRegisterDocument` | the API's list and detail defaults; never `full_text` |
| `ShapeAwardAnnouncementsMinimal` / `Comprehensive` | `ListAwardAnnouncements` / `GetAwardAnnouncement` | the API's list and detail defaults; only the detail carries `text` |
| `ShapeEbuyRequestsMinimal` / `Comprehensive` | `ListEbuyRequests` / `GetEbuyRequest` | neither names `attachments(extracted_text)` |
| `ShapeDibbsRfqsMinimal`, `ShapeDibbsRfpsMinimal`, `ShapeDibbsAwardsMinimal` | each DIBBS list and its `Get` | uuid, solicitation, NSN, part number, nomenclature, dates, open flag or award fields |
| `ShapeExclusionsMinimal` | `ListExclusions`, `GetExclusion` | exclusion_key, names, UEI, classification and exclusion type, agency, dates, is_currently_excluded |
| `ShapeSbirTopicsMinimal`, `ShapeSbirSolicitationsMinimal` | each SBIR list and its `Get` | identifiers, title, agency or program, cycle, year, dates, status |
| `ShapeSledOpportunitiesMinimal` / `Comprehensive` | `ListSledOpportunities` / `GetSledOpportunity` | the detail never names `attachments(extracted_text)` |
| `ShapeSledForecastsMinimal` / `Comprehensive` | `ListSledForecasts` / `GetSledForecast` | |
| `ShapeVehiclesMinimal` / `Comprehensive` | `ListVehicles` / `GetVehicle` | counts (IDVs, holders, order winners, orders), totals; the detail adds metrics |
| `ShapeVehicleAwardeesMinimal` | `ListVehicleAwardees` | uuid, key, piid, award_date, order_count, obligations, recipient (name+UEI) |
| `ShapeVehicleOrdersMinimal` | `ListVehicleOrders` | key, piid, award_date, obligated, value, description, recipient (name+UEI) |
| `ShapeOrganizationsMinimal` | `ListOrganizations`, `GetOrganization` | key, fh_key, name, level, type, short_name |
| `ShapeGsaElibraryContractsMinimal` | `ListGsaElibraryContracts`, `GetGsaElibraryContract` | uuid, contract_number, schedule, recipient, idv |
| `ShapeItdashboardInvestmentsMinimal` / `Comprehensive` | `ListItDashboard` / `GetItDashboard` | the detail adds agency_code + bureau_code |
| `ShapeSledRevisionsMinimal` | — | Deprecated: `ListSledOpportunityRevisions` isn't a shaped route |

The literal field selectors are in `shapes.go` if you want to copy-modify one — that's a fine pattern for building a custom shape that starts from a preset.

## Custom shapes

### Narrow

```go
page, _ := client.ListContracts(ctx, &tango.ListContractsOptions{
    ListOptions: tango.ListOptions{Shape: "key,piid"},
})
```

Fastest, smallest. Best when you only need identifiers — e.g. you're collecting keys for a follow-up fetch.

### Wide nested

```go
shape := "key,piid,award_date," +
    "recipient(display_name,uei,cage_code,business_types(*))," +
    "place_of_performance(*)," +
    "awarding_office(*)"

contracts, _ := client.ListContracts(ctx, &tango.ListContractsOptions{
    ListOptions: tango.ListOptions{Shape: shape},
})
```

Heavier than the presets, but lets you grab nested objects in one round trip.

### Wildcard

```go
shape := "*"               // every top-level field
shape := "recipient(*)"     // every field on recipient, ignore everything else
```

`*` is convenient for exploration. Don't ship it to production — it tends to return huge payloads.

### Start from a preset, then extend

```go
shape := tango.ShapeContractsMinimal + ",awarding_agency,obligated"
```

Strings are concatenable. The server applies the union of the field paths.

## Flat responses

When `Flat: true`, the server returns dotted key names instead of nested objects:

```go
page, _ := client.ListContracts(ctx, &tango.ListContractsOptions{
    ListOptions: tango.ListOptions{
        Shape: tango.ShapeContractsMinimal,
        Flat:  true,
    },
})

c := page.Results[0]
// Top-level keys decode into c's fields; a flattened expand's dotted keys ("recipient.display_name") land in c.Extra.
fmt.Println(c.Extra["recipient.display_name"])
```

The default separator is `.`. The Tango API accepts a `joiner` parameter to override it — exposed on the SDK as `Joiner` on `ListOptions` and `GetEntityOptions`, so every shaped route takes it. It is sent only with `Flat: true`, the one case the API reads it. A few options structs (`ListVehiclesOptions`, `AgencyContractsOptions`, `EntitySubresourceOptions`, the OTA/OTIDV and assistance options) also carry their own `Joiner`, which wins over `ListOptions.Joiner`:

```go
client.ListAgencyAwardingContracts(ctx, "9700", &tango.AgencyContractsOptions{
    ListOptions: tango.ListOptions{
        Shape: "key,piid,recipient(uei,display_name)",
        Flat:  true,
    },
    Joiner: "__",
})
// Returned keys: "recipient__uei", "recipient__display_name"
```

> **Note.** Unlike the Node/Python SDKs, tango-go does not unflatten responses on the client side. `Flat: true` is a request-side option — the response's dotted keys land in the model's `Extra` map exactly as the server returned them. If you want nested objects, leave `Flat` as `false` (the default).

### Flat lists

`FlatLists: true` extends `Flat` to list-valued nested fields. Only meaningful when `Flat: true`. Use when you need a fully tabular result — e.g. when feeding the response into a CSV or DataFrame.

## Trade-offs

| Want | Use |
| ---- | --- |
| Smallest payload + fastest response | `Shape<Resource>Minimal` |
| Everything in one call | `Shape<Resource>Comprehensive` (on `Get*`) or `*` |
| Tabular output (CSV / DataFrame) | `Shape*Minimal` + `Flat: true` (+ `FlatLists: true` if needed) |
| Only identifiers (for follow-up fetches) | Custom: `"key,piid"` or `"uei,legal_business_name"` |
| Stable schema you don't have to chase | Custom shape — pick the fields, the server won't add unexpected ones |

The `Shape*Minimal` presets are tuned for the common list view (results table, filters, pagination). The `Shape*Comprehensive` presets are tuned for the detail view (one record, every relevant field). Both leave headroom — they intentionally don't ask for every field on every nested object, because that's where payload size blows up.

## Server-side validation

Shape errors surface as `*tango.ValidationError` (HTTP 400): `Detail` is `Invalid shape`, each `Issues` entry names a rejected path and its reason (`unknown_field`, `parse_error (...)`), and the body's `available_fields` stays on `ResponseData`. Common gotchas:

- **Field doesn't exist on the resource.** Misspelled `recipiient` → 400. The server lists valid fields in the error body.
- **Nested syntax on a non-nested field.** `award_date(year)` → 400; `award_date` isn't a parent.
- **Listing a server-rejected field.** `ListSubawards` rejects `id` and `amount` in shapes (see `ShapeSubawardsMinimal`'s godoc). The server returns 400 with an explanation.
- **Empty shape string.** Empty sends the route's `Shape*` preset (or nothing on a route without one, or under `tango.DefaultShapeModeAPIDefault`); `tango.ShapeServerDefault` sends no shape, so the server applies its own default. Only an explicit malformed value is rejected.

When in doubt, drop down to the wildcard once to see what the server returns, then trim from there.
