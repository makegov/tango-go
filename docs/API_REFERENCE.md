# API Reference

Method-by-method reference for every public function and method on `*tango.Client` plus the supporting types. About 220 methods in total. For client construction options, see [`CLIENT.md`](CLIENT.md); for response shaping, see [`SHAPES.md`](SHAPES.md); for webhook signing + receiving, see [`WEBHOOKS.md`](WEBHOOKS.md).

All methods take `context.Context` first. Options structs are always passed by pointer; `nil` is valid and means "use SDK / server defaults". Every method on a shaped resource returns that resource's typed model: lists return `*PaginatedResponse[<Resource>Record]`, iterators `*Iterator[<Resource>Record]`, and gets `*<Resource>Record`. Every model field is a pointer, slice, or map that stays nil when the shape leaves it out, nested expands are their own typed structs, and `Extra map[string]any` keeps every key the struct doesn't name (the dotted keys of a `Flat` response, a field the API adds later, or a value that fits none of its field's forms). The endpoints that return no shaped resource return typed structs as well: transactions, metrics, version, SLED coverage and revisions, budget quarters and recipients, and entity budget flows.

```go
import "github.com/makegov/tango-go/v3"

client := tango.NewClient(tango.WithAPIKey(os.Getenv("TANGO_API_KEY")))
```

**List responses.** Every `*PaginatedResponse[T]` carries `Count`, `Next`, `Previous`, `Cursor`, `Results` and three fields read from the response itself:

- `CountType` is `"exact"` or `"approximate"`, from the `X-Results-CountType` header, and empty when the API does not send it. Past 1,000 matches the contract, IDV, opportunity and notice lists may return a query-planner estimate as `Count`, which can be well off. It is taken from each response, so concurrent calls on one client cannot see each other's value the way `LastResponseHeaders` can.
- `Meta` is the response-level `meta` block, nil on most responses. It carries agency-filter diagnostics: `meta.resolved_filters` maps each agency filter to what its `|`-separated tokens resolved to, and `meta.warnings` lists notes about tokens that were dropped or matched loosely. Each entry that resolved also says how its token matched in `matched_by` (Tango API 5.9.0+): `key` (an organization UUID), `code` (a 3-digit CGAC or 4-digit FPDS code), `name` (the organization's name, including a department's everyday name, a spelling variant or a rename), `alias` (an abbreviation or the organization's own alias) or `fuzzy` (a looser text match, worth checking against the resolved name). An entry that did not resolve has no `matched_by`.
- `UpstreamWarnings` lists the parts of a combined listing the API could not include in this page, such as `ebuy: unavailable`, and is nil when the response sends none. Only `ListOpportunities` with a combined `domain` (for example `sam,ebuy`) sends it today; a source named there contributed no rows to the page, so their absence is not evidence that it has no matches.

Three accessors read `Meta` and return empty rather than failing when it is absent or malformed: `AgencyWarnings()` (the API's notes), `UnresolvedAgencyTokens()` (tokens that matched nothing, per filter) and `ResolvedAgencies()` (the organization each token did match, per filter). A token can resolve to an organization you did not intend and quietly scope the query to that subtree, and only `ResolvedAgencies()` can show that, since nothing was dropped.

```go
page, err := client.ListContracts(ctx, &tango.ListContractsOptions{AwardingAgency: []string{"HUD", "NOTANAGENCY"}})
if err != nil {
    return err
}
if dropped := page.UnresolvedAgencyTokens(); len(dropped) > 0 {
    return fmt.Errorf("agency tokens matched nothing: %v", dropped)
}
for _, org := range page.ResolvedAgencies()["awarding_agency"] {
    fmt.Println(org["name"])
}
if page.CountType == "approximate" {
    fmt.Println("count is an estimate:", page.Count)
}
```

## Request defaults and iterators

**Paging.** Each list sends only the paging param its route reads. The award lists (`ListContracts`, `ListIDVs`, `ListOTAs`, `ListOTIDVs`, the four assistance award lists, and the agency, entity, IDV, and OTIDV award sub-lists) page by `Cursor`; every other list pages by `Page`. Setting the other one returns `*ValidationError` without a request.

**Page size.** A list whose `Limit` is 0 sends `limit=25`, except the contract, IDV, and assistance transaction routes (`100`), the assistance award listings (`10`), and `ListWebhookAlerts`, which sends no page size. The server clamps an oversized `Limit`; the SDK never caps it.

**Shape.** A shaped list or detail call whose `Shape` is empty sends what the client's default shape mode picks: the route's `Shape*` preset unless the client says otherwise (see [Default shapes](#default-shapes)). `ServerDefaultShape: true`, beside `Shape` on `ListOptions` and `GetEntityOptions`, sends no shape, so the API applies its own default; setting both returns `*ValidationError`. `Joiner`, on `ListOptions` and `GetEntityOptions`, goes with `Flat: true`; without it the call returns `*ValidationError`.

**List filters.** A `[]string` filter matches any of its values, and the SDK joins them the way the API reads that filter: with `|` for the filters the API ORs, and with `,` for every `Ordering`, `ListOpportunitiesOptions.Domain`, and the budget `*In` filters; `ListOrganizationsOptions.Type` sends one `type=` key per value. A filter the API reads as one value stays a `string`. An empty list sends nothing.

**`Extra`.** An `Extra` entry sends a param the options struct doesn't name, replacing a typed param of the same name. Its value is a string, a number (sent in plain decimal), a bool (sent as `true` or `false`), or a list wrapped in the encoding the route reads: `tango.Pipe{"a", "b"}` sends `a|b` (the OR form most filters read), `tango.Comma{"a", "b"}` sends `a,b` (the budget `*__in` filters, metrics `group_by`, a multi-field ordering), and `tango.Repeated{"a", "b"}` sends one key per item (organizations `type`). An empty string or list sends nothing. Any other value, such as a bare list, a map, `nil`, or a NaN, or a `page`, `cursor`, or `limit` key (set the typed paging option instead), returns `*ValidationError` without a request.

**Iterators.** Every paged list has an `Iterate…` twin that returns `*Iterator[T]`, starts at the caller's own `Page` or `Cursor` (the first page when neither is set), follows `next` by cursor or page after that, and keeps the caller's filters, shape, and limit on every page. The ones not shown beside their list below:

| Iterator | Walks |
| --- | --- |
| `IterateAgencies(ctx, *ListAgenciesOptions)` | `ListAgencies` |
| `IterateAgencyAwardingContracts` / `IterateAgencyFundingContracts(ctx, code, *AgencyContractsOptions)` | the agency contract lists |
| `IterateAssistance{Grant,Loan,DirectPayment,Other}Transactions` / `…Listings(ctx, key, *PageOptions)` | the assistance award sub-routes (typed `AssistanceTransaction` / `AssistanceAwardListing`) |
| `IterateAssistanceListings(ctx, *ListOptions)` | `ListAssistanceListings` |
| `IterateBudgetAccountQuarters` / `IterateBudgetAccountRecipients(ctx, id, opts)` | the budget account sub-routes |
| `IterateBusinessTypes`, `IterateDepartments(ctx, *ListOptions)` | the reference lists |
| `IterateContractSubawards(ctx, key, *EntitySubawardsOptions)`, `IterateContractTransactions(ctx, key, *PageOptions)` | the contract sub-routes |
| `IterateEntity{Contracts,IDVs,OTAs,OTIDVs}(ctx, uei, *EntitySubresourceOptions)`, `IterateEntitySubawards`, `IterateEntityLcats`, `IterateEntityBudgetFlows` | the entity sub-routes |
| `IterateIDVAwards(ctx, key, *ListContractsOptions)`, `IterateIDVChildIDVs`, `IterateIDVTransactions`, `IterateIDVLcats` | the IDV sub-routes |
| `IterateMasSins`, `IterateNAICS`, `IterateOffices`, `IterateOrganizations`, `IteratePSC`, `IterateSubawards` | their lists |
| `IterateSledOpportunityRevisions(ctx, id, *ListSledOpportunityRevisionsOptions)` | `ListSledOpportunityRevisions` |
| `IterateVehicleAwardees`, `IterateVehicleOrders(ctx, uuid, opts)` | the vehicle sub-routes |
| `IterateWebhookEndpoints(ctx, *PageOptions)`, `IterateWebhookAlerts(ctx, *ListWebhookAlertsOptions)` | the webhook lists (`*Iterator[WebhookEndpoint]`, `*Iterator[WebhookAlert]`) |
| `IterateSubgrants` and the per-award and entity subgrant iterators | see [Subgrants](#subgrants) |

## Default shapes

A shaped list, get, or iterator whose `Shape` is empty sends what the client's default shape mode picks. Set it once with `tango.WithDefaultShapeMode(mode tango.DefaultShapeMode) tango.Option`:

| Mode | A call with no `Shape` sends |
| --- | --- |
| `tango.DefaultShapeModeMinimal` (default) | The route's `Shape*` preset from [`SHAPES.md`](SHAPES.md): the SDK's minimal default, the same fields in every Tango SDK. Lists and most gets send a `Shape*Minimal` preset; a get with a `Shape*Comprehensive` preset sends that. A route without a preset sends none. |
| `tango.DefaultShapeModeAPIDefault` | No shape, so the API applies its own default for the route, which is usually wider. |

```go
client := tango.NewClient(tango.WithDefaultShapeMode(tango.DefaultShapeModeAPIDefault))
```

A call's own shaping always wins over the mode: a `Shape` field list or preset is sent as given, and `ServerDefaultShape: true` sends no shape in either mode. Both modes decode into the same typed models; a field a model doesn't name lands in its `Extra`. Any other mode value makes every request the client sends return `*ValidationError`.

## Contents

- [Request defaults and iterators](#request-defaults-and-iterators)
- [Default shapes](#default-shapes)
- [Agencies](#agencies)
- [Organizations, Offices, and Departments](#organizations-offices-and-departments)
- [Business types](#business-types)
- [Contracts](#contracts)
- [Budget](#budget)
- [IDVs](#idvs) (+ sub-resources)
- [OTAs and OTIDVs](#otas-and-otidvs)
- [Subawards](#subawards)
- [Financial-assistance awards](#financial-assistance-awards) (+ sub-resources)
- [Vehicles](#vehicles) (+ sub-resources)
- [Entities](#entities) (+ sub-resources)
- [Opportunities, Notices, Forecasts, and Grants](#opportunities-notices-forecasts-and-grants)
- [Protests](#protests)
- [Contract appeals](#contract-appeals)
- [Federal Register](#federal-register)
- [Award announcements](#award-announcements)
- [State and Local (SLED)](#state-and-local-sled)
- [Exclusions](#exclusions)
- [DIBBS](#dibbs)
- [SBIR and STTR](#sbir-and-sttr)
- [GSA eBuy](#gsa-ebuy)
- [IT Dashboard](#it-dashboard)
- [GSA eLibrary](#gsa-elibrary)
- [LCATs](#lcats)
- [Metrics](#metrics)
- [Lookups (NAICS / PSC / MAS SINs / Assistance Listings)](#lookups)
- [Resolve and Validate](#resolve-and-validate)
- [Webhooks](#webhooks)
- [Meta (Version / API keys)](#meta)

---

## Agencies

### `ListAgencies(ctx, *ListAgenciesOptions) (*PaginatedResponse[AgencyRecord], error)`

`GET /api/agencies/`. List federal departments and subagencies.

```go
page, err := client.ListAgencies(ctx, &tango.ListAgenciesOptions{
    ListOptions: tango.ListOptions{Page: 1, Limit: 25},
    Search:      []string{"Defense"},
})
```

`ListAgenciesOptions` embeds `ListOptions` (`Page`, `Limit` sent as given and clamped by the server, and the shaping fields) and adds `Search`.

### `GetAgency(ctx, code string, *GetEntityOptions) (*AgencyRecord, error)`

`GET /api/agencies/{code}/`. Fetch a single agency by its CGAC code (e.g. `"9700"` for Defense, `"2000"` for Treasury).

> **Typed return.** Pointer fields (`Name`, `Abbreviation`, `Code`) distinguish "absent" from "empty", `Department` is a `*DepartmentRecord`, and `Extra map[string]any` preserves forward-compatible fields.

```go
agency, err := client.GetAgency(ctx, "9700", nil)
if agency.Name != nil {
    fmt.Println(*agency.Name)
}
```

### `ListAgencyAwardingContracts(ctx, code string, *AgencyContractsOptions) (*PaginatedResponse[ContractRecord], error)`

`GET /api/agencies/{code}/contracts/awarding/`. List contracts where the given agency is the **awarding** agency.

### `ListAgencyFundingContracts(ctx, code string, *AgencyContractsOptions) (*PaginatedResponse[ContractRecord], error)`

`GET /api/agencies/{code}/contracts/funding/`. List contracts where the given agency is the **funding** agency.

Both methods accept `AgencyContractsOptions`: embeds `ListOptions` plus `Ordering`, `Search`, and `Extra` for unknown filters.

---

## Organizations, Offices, and Departments

### `ListOrganizations(ctx, *ListOrganizationsOptions) (*PaginatedResponse[OrganizationRecord], error)`

`GET /api/organizations/`. The canonical agency/department/office hierarchy. Use this in preference to the deprecated `ListDepartments`.

Filter fields: `Search`, `Type []string` (for example `[]string{"AGENCY", "OFFICE"}`, each sent as its own `type=` key; the API ignores a value it doesn't recognize), `Level` (`"1"` = department, `"2"` = agency, `"3"` = sub-agency, ...), `CGAC`, `Parent`, `IncludeInactive *bool`.

```go
orgs, _ := client.ListOrganizations(ctx, &tango.ListOrganizationsOptions{
    Level:  "1",
    Search: []string{"Defense"},
})
```

### `GetOrganization(ctx, key string, *GetEntityOptions) (*OrganizationRecord, error)`

`GET /api/organizations/{key}/`.

### `ListOffices(ctx, *ListOfficesOptions) (*PaginatedResponse[OfficeRecord], error)`

`GET /api/offices/`. Federal contracting offices (FPDS-NG hierarchy). Filter via `Search`.

### `GetOffice(ctx, code string, *GetEntityOptions) (*OfficeRecord, error)`

`GET /api/offices/{code}/`. Code is the FPDS-NG office code; `nil` options send the API's default shape.

### `ListDepartments(ctx, *ListOptions) (*PaginatedResponse[DepartmentRecord], error)`

> **Deprecated upstream.** `GET /api/departments/`. Retained for parity. Prefer `ListOrganizations` with `Level: "1"`.

### `GetDepartment(ctx, code string, *GetEntityOptions) (*DepartmentRecord, error)`

`GET /api/departments/{code}/`; `nil` options send the API's default shape. Returns a typed `*DepartmentRecord` (`Code *string`, which reads the integer the API sends as its decimal text, `Name`, `Abbreviation`, `CGAC`, `CongressionalJustification`, `Description`, `Website`, `Extra`).
The department code is an integer on the wire (the Department of Defense is `97`), so `"97"` and `"097"` both resolve.

---

## Business types

### `ListBusinessTypes(ctx, *ListOptions) (*PaginatedResponse[BusinessTypeRecord], error)`

`GET /api/business_types/`. SBA / SAM.gov socioeconomic and structural designations (8(a), woman-owned, veteran-owned, non-profit, etc.).

### `GetBusinessType(ctx, code string, *GetEntityOptions) (*BusinessTypeRecord, error)`

`GET /api/business_types/{code}/`. Returns `*NotFoundError` when the code is unknown.

---

## Contracts

### `ListContracts(ctx, *ListContractsOptions) (*PaginatedResponse[ContractRecord], error)`

`GET /api/contracts/`. Search and list federal contract records.

```go
page, _ := client.ListContracts(ctx, &tango.ListContractsOptions{
    ListOptions:    tango.ListOptions{Shape: tango.ShapeContractsMinimal, Limit: 25},
    AwardingAgency: []string{"9700"},
    FiscalYear:     "2025",
    Keyword:        "cloud services",
    Sort:           "award_date",
    Order:          "desc",
})
```

**Filter aliases.** `ListContractsOptions` mirrors the Node and Python SDKs' SDK-friendly aliases:

| SDK-friendly field | Wire param | Notes |
| ------------------ | ---------- | ----- |
| `Keyword` | `search` | |
| `NAICSCode` | `naics` | also `NAICS` accepted |
| `PSCCode` | `psc` | also `PSC` accepted |
| `RecipientName` | `recipient` | also `Recipient` accepted |
| `RecipientUEI` | `uei` | also `UEI` accepted |
| `SetAsideType` | `set_aside` | also `SetAside` accepted |

When both an alias and a canonical field are set, the alias wins (mirrors Node).

`RecipientUEI` / `UEI` takes several UEIs (Tango API 5.11.0+), returning awards to any of them, up to 500 per request. The same holds for `UEI` on `ListIDVsOptions`, `ListOTAsOptions` and `ListOTIDVsOptions`.

`CommercialItemAcquisitionProcedures` (Tango API 5.10.0+) filters by the FPDS commercial item acquisition procedures code, case-insensitive: `A` (commercial products/services), `B` (products or services pursuant to FAR 12.102(f)), `C` (services pursuant to FAR 12.102(g)), `D` (commercial procedures not used) or `E` (DoD Section 803 Commercial Solutions Opening). Several codes match any of them (for example `[]string{"A", "E"}`); an unknown or multi-character code matches nothing. It is on `ListContractsOptions` (so also `ListIDVAwards`) and `ListIDVsOptions` (so also `ListIDVChildIDVs`); the API does not offer it on OTAs or OTIDVs.

**Sorting.** Two ways:

```go
opts.Ordering = "-award_date"        // wire format
// or
opts.Sort = "award_date"
opts.Order = "desc"                  // "asc" (default) or "desc"
```

**Pagination.** `/api/contracts/` pages by cursor: pass the previous response's `Cursor` to fetch the next page. `Page` is not sent, because the route doesn't read it.

**Date / FY / dollar fields** are all strings on the wire (e.g. `"2024-01-01"`, `"2024"`). See the godoc on `ListContractsOptions` for the full filter set.

### `IterateContracts(ctx, *ListContractsOptions) *Iterator[ContractRecord]`

Walks every contract matching opts. Auto-follows `?page=` or `?cursor=` based on the server's `next` URL.

```go
for c, err := range client.IterateContracts(ctx, opts).Seq() {
    if err != nil { return err }
    if c.PIID != nil { fmt.Println(*c.PIID) }
}
```

### `GetContract(ctx, key string, *GetEntityOptions) (*ContractRecord, error)`

`GET /api/contracts/{key}/`. Fetches a single contract record. Validates `key` non-empty client-side.

**Obligations by fiscal year — `obligations_by_fiscal_year(fiscal_year, obligated)`** (Tango API 5.11.0). The award's obligations per federal fiscal year, oldest first, each rounded to cents, on contracts, IDVs, OTAs and OTIDVs (list, detail and nested award shapes). No `Shape*` preset names it. It decodes into each model's `ObligationsByFiscalYear []FiscalYearObligation` (`FiscalYear *int`, `Obligated *float64`), nil when the key is absent or null. It is **always null on IDVs and OTIDVs**, whose transactions report a running lifetime total rather than each action's obligation, and null on a contract or OTA with no dated transaction.

```go
page, err := client.ListContracts(ctx, &tango.ListContractsOptions{
    ListOptions: tango.ListOptions{Shape: "key,piid,obligated,obligations_by_fiscal_year(fiscal_year,obligated)"},
})
if err != nil {
    return err
}
for _, y := range page.Results[0].ObligationsByFiscalYear {
    fmt.Println(*y.FiscalYear, *y.Obligated)
}
```

### `ListContractSubawards(ctx, key string, *EntitySubawardsOptions) (*PaginatedResponse[SubawardRecord], error)`

`GET /api/contracts/{key}/subawards/`. Subawards reported against one prime contract. Takes the same subaward filters as `ListEntitySubawards`.

### `ListContractTransactions(ctx, key string, *PageOptions) (*PaginatedResponse[AwardTransaction], error)`

`GET /api/contracts/{key}/transactions/`. The transaction history behind one contract, each row an `AwardTransaction`, the model of a contract's `transactions` expand (`ModificationNumber`, `TransactionDate`, `Obligated`, `Description`, and `ActionType`, a `*CodeDescription` the route fills with code and description and the expand with the code alone). The route reads only `page` and `limit`, so it takes `PageOptions` (`Page`, `Limit`, default 100): no filters, and the API returns 400 for `shape` or `ordering` there.

---

## Budget

One row per federal account and fiscal year, covering the budget lifecycle from request through outlay. The record is wide and shape-driven; `ShapeBudgetAccountsMinimal` equals the API's own default shape. Every dollar and ratio metric has a typed exact-match filter; its `__gte` and `__lte` bounds (for example `enacted_ba__gte`) are reachable through `Extra`.

### `ListBudgetAccounts(ctx, *ListBudgetAccountsOptions) (*PaginatedResponse[BudgetAccountRecord], error)`

`GET /api/budget/accounts/`. Lists budget-account rollups. Typed filters: `FederalAccountSymbol`, `FiscalYear` (+ `FiscalYearGte` / `FiscalYearLte`), `DataThroughPeriod` (+ `DataThroughPeriodGte` / `DataThroughPeriodLte` / `DataThroughPeriodIsNull`), `AgencyCode`, `BEACategory`, `OnOffBudget`, `BureauName`, `AccountTitleContains`, `SubfunctionCode`, `AccountCategory` / `AccountCategoryIn`, `Agency`, `Search`, `Ordering`. The taxonomy filters also match any of several values through `AgencyCodeIn`, `BEACategoryIn`, `BureauNameIn`, `FederalAccountSymbolIn`, `FiscalYearIn`, and `SubfunctionCodeIn` (each sent comma-joined), and `BureauNameContains` is a case-insensitive substring match. The metric filters (`RequestedBA`, `EnactedBA`, `EnactedBAYoYPct`, `EnactedBA5yrCAGR`, `BAGrowthNextYearPct`, `Apportioned`, `ApportionedToEnactedPct`, `ApportionedToEnactedPctCapped`, `ObligatedTotal`, `ObligatedYoYPct`, `ObligatedToApportionedPct`, `ObligatedToApportionedPctCapped`, `ObligatedToEnactedPct`, `ObligatedToEnactedPctCapped`, `OutlayedTotal`, `OutlayedToObligatedPct`, `OutlayedToObligatedPctCapped`, `UnobligatedBalance`, `UnobligatedPct`, `ContractObligated`, `ContractOutlayed`, `ContractShareOfObligatedCapped`, `AssistanceObligated`, `AssistanceOutlayed`, `ActualVsRequestedContract`, `ActualVsRequestedContractCapped`) each match one value exactly.

The default ordering is newest fiscal year first, then largest `enacted_ba`, with null `enacted_ba` last; credit financing accounts carry no enacted budget authority, so they sort to the end of each year.

Three fields in the server's default shape describe the row itself:

- `data_through_period` is the File A fiscal period (1–12) the account-year's figures run through, served right after `fiscal_year`; the latest fiscal year is partial until it reaches 12, and the value is null when the row has no File A data. Read it from `BudgetAccountRecord.DataThroughPeriod` (`*int`, nil for null). Filter on it with `DataThroughPeriod`, `DataThroughPeriodGte`, `DataThroughPeriodLte` and `DataThroughPeriodIsNull`.
- `account_category` is an open string: `budgetary` or `credit_financing` today (`BudgetAccountCategoryBudgetary` / `BudgetAccountCategoryCreditFinancing`). Filter on it with `AccountCategory` or `AccountCategoryIn`.
- `source_anomalies` is a list of problems found in the source data behind the row, `[]` when the row is clean. It decodes into `BudgetAccountRecord.SourceAnomalies`, a `[]BudgetSourceAnomaly` (`Code`, `Field`, `BoundField`, `Action`, `ReportedValue`, `ServedValue`, `LikelyCause`, `AffectedFields`, `Message`, `Source` with its `Rows`). `Action` is `capped` when the served value was changed (for example a `contract_obligated` capped at `obligated_total`) and `flagged` when it was left as reported. Codes today are `contract_exceeds_obligations`, `assistance_exceeds_obligations` and `contract_without_obligations`; the code is an open string. There is no filter on anomalies.

```go
page, _ := client.ListBudgetAccounts(ctx, &tango.ListBudgetAccountsOptions{FiscalYear: "2024"})
for _, row := range page.Results {
    for _, a := range row.SourceAnomalies {
        if a.Code != nil && *a.Code == tango.BudgetAnomalyContractExceedsObligations {
            // contract_obligated on this row is capped; *a.ReportedValue is what the source reported.
        }
    }
}
```

### `IterateBudgetAccounts(ctx, *ListBudgetAccountsOptions) *Iterator[BudgetAccountRecord]`

Walks every budget-account rollup matching opts.

### `GetBudgetAccount(ctx, id string, *GetEntityOptions) (*BudgetAccountRecord, error)`

`GET /api/budget/accounts/{id}/`. One account-year by its numeric id. Name `appendix(*)` in the shape to include the appendix object-class breakdown.

`Agency` on `ListBudgetAccountsOptions` (Tango API 5.3.0+) takes a Tango agency name, abbreviation, code or organization key (for example `EPA`) that matches the whole organization subtree, so a department includes its sub-agencies; several match any of them. Budget-account shapes also accept `organization_id` and the `organization(...)` expand, which carries `agency_code`, `agency_name`, `department_code`, `department_name`, `office_code`, `office_name` and `organization_id`; no `Shape*` preset names them.

### `GetBudgetAccountQuarters(ctx, id string, *BudgetAccountQuartersOptions) (*BudgetAccountPage[BudgetAccountQuarter], error)`

`GET /api/budget/accounts/{id}/quarters/`. Quarterly TAS-grain obligation and outlay flow for an account-year: one `BudgetAccountQuarter` per (TAS, quarter), with `TAS`, `Quarter`, `Period`, `QuarterlySource`, and the quarterly and cumulative obligations and outlays. Options: `PageOptions` (`Page`, `Limit`) and `TAS`. Coverage starts at FY2021; an earlier account-year returns an empty page. The page is a `BudgetAccountPage`: the usual `PaginatedResponse` fields plus the account-year the API names beside the rows, `FederalAccountSymbol` and `FiscalYear`.

### `GetBudgetAccountRecipients(ctx, id string, *BudgetAccountRecipientsOptions) (*BudgetAccountPage[BudgetAccountRecipient], error)`

`GET /api/budget/accounts/{id}/recipients/`. Funding-office by recipient contract flows, largest first, on a `BudgetAccountPage` carrying `FederalAccountSymbol` and `FiscalYear`. Options: `PageOptions` (`Page`, `Limit`) and `FundingOrganizationID`. Each `BudgetAccountRecipient` carries its resolved `FundingOffice` (`*AwardOffice`) and `Recipient` (`*BudgetRecipient`), and its largest contracts as `[]BudgetFlowContract`, at most 10; a row past the cap sets `ContractsTruncated` and lists every PIID in `PIIDs`. A `BudgetFlowContract` is the minimal contract the route sends, not a whole `ContractRecord`: `Key`, `PIID`, `AwardDate`, `NAICSCode`, `PSCCode`, `Obligated`, and a `PeriodOfPerformance` (`*AwardPeriodOfPerformance`) with its start, current end, and ultimate completion dates.

---

## IDVs

IDVs (indefinite delivery vehicles) are parent "vehicle award" records that can have child awards/orders under them.

### `ListIDVs(ctx, *ListIDVsOptions) (*PaginatedResponse[IDVRecord], error)`

`GET /api/idvs/`. Cursor-paginated.

`ListContractsOptions`, `ListIDVsOptions`, `ListOTAsOptions`, `ListOTIDVsOptions` and `ListOTIDVAwardsOptions` all carry `Key`, which matches the award key the detail endpoint takes; several match any of them.

### `GetIDV(ctx, key string, *GetEntityOptions) (*IDVRecord, error)`

`GET /api/idvs/{key}/`. Pass `&GetEntityOptions{Shape: tango.ShapeIDVsComprehensive}` for a full-fidelity envelope.

### `IterateIDVs(ctx, *ListIDVsOptions) *Iterator[IDVRecord]`

### `ListIDVAwards(ctx, key string, *ListContractsOptions) (*PaginatedResponse[ContractRecord], error)`

`GET /api/idvs/{key}/awards/`. Lists task-order child awards under a parent IDV. The rows are contracts, so it takes the contract filters in `ListContractsOptions` (`AwardType`, `ObligatedGte`/`Lte`, `PopEndDateGte`/`Lte`, and the rest), and it pages by cursor.

### `ListIDVChildIDVs(ctx, key string, *ListIDVsOptions) (*PaginatedResponse[IDVRecord], error)`

`GET /api/idvs/{key}/idvs/`. Child IDVs nested under a parent IDV.

### `ListIDVTransactions(ctx, key string, *PageOptions) (*PaginatedResponse[AwardTransaction], error)`

`GET /api/idvs/{key}/transactions/`. Transaction history backing an IDV, each row an `AwardTransaction`. Takes `PageOptions` (`Page`, `Limit`), like `ListContractTransactions`.

### `ListIDVLcats(ctx, key string, *EntityLcatsOptions) (*PaginatedResponse[LcatRecord], error)`

`GET /api/idvs/{key}/lcats/`. Labor Categories attached to an IDV. Re-uses `EntityLcatsOptions` because the entity and IDV lcats endpoints share a parameter shape.

---

## OTAs and OTIDVs

OTAs (Other Transaction Authority awards) and OTIDVs (umbrella OT agreements with child awards) are FAR-exempt awards used by DoD and others for prototype + research work.

### `ListOTAs(ctx, *ListOTAsOptions) (*PaginatedResponse[OTARecord], error)`

`GET /api/otas/`. Cursor-paginated. Filters: `AwardingAgency`, `FundingAgency`, `PIID`, `Recipient`, `UEI`, `FiscalYear[Gte/Lte]`, `AwardDate[Gte/Lte]`, `ExpiringGte/Lte`, `PopStartDate[Gte/Lte]`, `PopEndDate[Gte/Lte]`, `PSC`, `Search`, `Ordering`.

### `GetOTA(ctx, key string, *GetEntityOptions) (*OTARecord, error)`

`GET /api/otas/{key}/`.

### `IterateOTAs(ctx, *ListOTAsOptions) *Iterator[OTARecord]`

### `ListOTIDVs(ctx, *ListOTIDVsOptions) (*PaginatedResponse[OTIDVRecord], error)`

`GET /api/otidvs/`. Same filter set as `ListOTAsOptions`.

### `GetOTIDV(ctx, key string, *GetEntityOptions) (*OTIDVRecord, error)`

`GET /api/otidvs/{key}/`.

### `IterateOTIDVs(ctx, *ListOTIDVsOptions) *Iterator[OTIDVRecord]`

### `ListOTIDVAwards(ctx, key string, *ListOTIDVAwardsOptions) (*PaginatedResponse[OTARecord], error)`

`GET /api/otidvs/{key}/awards/`. Child awards under an OTIDV parent. Same filter set as `ListOTAsOptions`.

### `IterateOTIDVAwards(ctx, key string, *ListOTIDVAwardsOptions) *Iterator[OTARecord]`

---

## Subawards

### `ListSubawards(ctx, *ListSubawardsOptions) (*PaginatedResponse[SubawardRecord], error)`

`GET /api/subawards/`. Filters: `AwardKey`, `PrimeUEI`, `SubUEI`, `AwardingAgency`, `FundingAgency`, `FiscalYear[Gte/Lte]`, `Recipient`, `Ordering`.

> **Ordering allowlist.** The server rejects all ordering values except `"last_modified_date"` and `"-last_modified_date"`. Other values return `400`.

> **Shape constraints.** Use `ShapeSubawardsMinimal` — the server rejects `id` and `amount` in subaward shapes.

### `GetSubaward(ctx, key string, *GetEntityOptions) (*SubawardRecord, error)`

`GET /api/subawards/{key}/`. A single subaward record. Validates `key` non-empty client-side.

---

## Financial-assistance awards

USAspending financial-assistance awards, split across four endpoints by the GSDM assistance type of the award's latest action. All four take the same filters, shapes and sub-routes, so each group gets the same five methods:

| Group | Endpoint | Assistance types | Methods |
| --- | --- | --- | --- |
| Grants | `/api/assistance/grants/` | `F001`, `F002` | `ListAssistanceGrants`, `IterateAssistanceGrants`, `GetAssistanceGrant`, `ListAssistanceGrantTransactions`, `ListAssistanceGrantListings` |
| Loans | `/api/assistance/loans/` | `F003`, `F004` | `ListAssistanceLoans`, `IterateAssistanceLoans`, `GetAssistanceLoan`, `ListAssistanceLoanTransactions`, `ListAssistanceLoanListings` |
| Direct payments | `/api/assistance/direct_payments/` | `F006`, `F007` | `ListAssistanceDirectPayments`, `IterateAssistanceDirectPayments`, `GetAssistanceDirectPayment`, `ListAssistanceDirectPaymentTransactions`, `ListAssistanceDirectPaymentListings` |
| Other | `/api/assistance/other/` | `F005`, `F008`–`F010`, `-1` | `ListAssistanceOther`, `IterateAssistanceOther`, `GetAssistanceOther`, `ListAssistanceOtherTransactions`, `ListAssistanceOtherListings` |

> **Grant awards are not grant opportunities.** `ListGrants` serves `/api/grants/`, the Grants.gov funding announcements you can apply for. `ListAssistanceGrants` serves money already obligated to a recipient. Filter by `FundingOpportunityNumber` to find the awards made under an opportunity.

### `ListAssistanceGrants(ctx, *ListAssistanceAwardsOptions) (*PaginatedResponse[AssistanceAwardRecord], error)`

The list methods share `ListAssistanceAwardsOptions`, which embeds `ListOptions` and names every filter the API takes:

- Identifiers: `Key`, `FAIN` (non-aggregate records), `URI` (aggregate records), `FundingOpportunityNumber`.
- Recipients: `UEI` (exact), `Recipient` (name or UEI, covering recipients without a UEI too).
- Agencies: `AwardingAgency`, `FundingAgency`.
- Programs and types: `CFDANumber` (the award's **primary** listing only), `AssistanceType`, `RecordType` (`"1"` aggregate, `"2"` non-aggregate, `"3"` PII-redacted individual), `BusinessFundsIndicator` (`"NON"` / `"REC"`), `DisasterEmergencyFundCode`.
- Dates and fiscal years: `AwardDate[Gte/Lte]`, `FiscalYear[Gte/Lte]`, `PopStartDate[Gte/Lte]`, `PopEndDate[Gte/Lte]` (all wire-format strings).
- Place of performance: `PopState`, `PopCountry` (ISO 3166 alpha-3), `PopZip`.
- Dollars: `ObligatedGte`, `ObligatedLte`.
- `Search`, `Ordering` (`award_date`, `obligated` or `pragmatic_obligations`, `-` for descending; default `-award_date`), and `Extra` for anything else.

Most identifier, program and place filters take several values and match any of them. The lists page by cursor only, so use the iterator or the response's `Cursor`; a `Page` returns `*ValidationError`. The API rejects an unknown query parameter with a `400`.

```go
page, err := client.ListAssistanceGrants(ctx, &tango.ListAssistanceAwardsOptions{
    ListOptions: tango.ListOptions{Limit: 10},
    CFDANumber:  []string{"93.778"},
    Ordering:    []string{"-obligated"},
})
```

To compare dollars across the four groups, order by `pragmatic_obligations`: it is the obligation on grants and payments and the subsidy cost on loans.

### `GetAssistanceGrant(ctx, key string, *GetEntityOptions) (*AssistanceAwardRecord, error)`

`GET /api/assistance/grants/{key}/` (and the `Loan`, `DirectPayment` and `Other` counterparts). Validates `key` non-empty client-side. Returns a typed `*AssistanceAwardRecord`, the same model the list rows use. The default shape fills `Key`, `FAIN`, `URI`, `AwardDate`, `FiscalYear`, `AssistanceType` (`Code`, `Description`), `RecordType`, `CFDANumber`, `AssistanceListing` (`Number`, `Title`), `Title`, `Obligated`, `PragmaticObligations`, `FaceValueOfLoan`, `LoanSubsidyCost`, `AwardingOffice` / `FundingOffice` (`*AwardOffice`), `Recipient` (`*AssistanceRecipient`), `PlaceOfPerformance`, and `PeriodOfPerformance`; a `Shape` can add the rest, such as `Summary`, `Listings`, `Transactions`, `ObligationsByFiscalYear`, `Officers`, and `RecipientAddress`. Every field is a pointer or slice, so nil means absent or null.

- A **retired key** resolves to the award that now carries it in `former_award_keys`, with its current key in the body; the sub-routes accept retired keys too.
- An award lives under **one endpoint** at a time. If its latest action's assistance type moves to another group, the award moves with the same key and the old URL returns `404` (`*NotFoundError`).
- `Recipient` is nil on aggregate and PII-redacted records (record types `"1"` and `"3"`).

### `ListAssistanceGrantTransactions(ctx, key string, *PageOptions) (*PaginatedResponse[AssistanceTransaction], error)`

`GET /api/assistance/grants/{key}/transactions/`. The award's transactions, latest first, as typed `AssistanceTransaction` rows. `PageOptions` carries only `Page` and `Limit` (default 100, max 500), because the route rejects a shape or filter with a `400`. A key that names no award returns an empty page rather than a `404`.

### `ListAssistanceGrantListings(ctx, key string, *PageOptions) (*PaginatedResponse[AssistanceAwardListing], error)`

`GET /api/assistance/grants/{key}/listings/`. The award's money broken out by assistance listing, primary listing first (`IsPrimary`), as typed `AssistanceAwardListing` rows. `Page` and `Limit` (default 10, max 100).

### Subgrants

Subgrant reports filed under financial-assistance awards, the assistance twin of subawards. The lists and iterators return `SubgrantRecord` rows and `GetSubgrant` a `*SubgrantRecord`.

| Method | Route |
| --- | --- |
| `ListSubgrants(ctx, *ListSubgrantsOptions)` / `IterateSubgrants` | `GET /api/assistance/subgrants/` |
| `GetSubgrant(ctx, key string, *GetEntityOptions)` | `GET /api/assistance/subgrants/{key}/` |
| `ListAssistance{Grant,Loan,DirectPayment,Other}Subgrants(ctx, key string, *ListSubgrantsOptions)` / `IterateAssistance…Subgrants` | `GET /api/assistance/{grants,loans,direct_payments,other}/{key}/subgrants/` |
| `ListEntitySubgrants(ctx, uei string, *ListSubgrantsOptions)` / `IterateEntitySubgrants` | `GET /api/entities/{uei}/subgrants/` |

The lists page by `Page` and take `ListSubgrantsOptions`: `AssistanceListing` (a substring of the prime's listings, for example `"12.300"`), `AwardKey`, `FAIN`, `FiscalYear` / `FiscalYearGte` / `FiscalYearLte`, `IncludeRetired *bool` (the lists hide retired reports unless it's true), `Key` (report UUIDs), `PrimeAssistanceGroup` (`grant`, `loan`, `direct_payment`, or `other`), `PrimeUEI`, `Recipient` (at least 2 characters), `SubUEI`, and `Ordering` (`last_modified_date` or `-last_modified_date`). The API returns `400` for any other param, so there's no `Extra`. `GetSubgrant` takes the report UUID and answers retired reports too; on the per-award routes, `{key}` is the assistance award key, and a retired key still resolves.

`ShapeSubgrantsMinimal` (`award_key,prime_recipient(uei,display_name),subgrant_recipient(uei,display_name)`) is the default shape on all seven. Name more fields in `Shape` for `subgrant_details(...)`, `fsrs_details(...)`, `place_of_performance(...)`, the office expands, and the rest.

---

## Vehicles

Vehicles provide a solicitation-centric grouping of related IDVs.

### `ListVehicles(ctx, *ListVehiclesOptions) (*PaginatedResponse[VehicleRecord], error)`

`GET /api/vehicles/`. Filters: `Search` (full-text), `VehicleType`, `TypeOfIDC`, `ContractType`, `SetAside`, `WhoCanUse`, `NAICSCode`, `PSCCode`, `ProgramAcronym`, `Agency`, `OrganizationID`, dollar/count bounds, fiscal year, award/last-date-to-order date ranges, `Ordering`.

> **Ordering allowlist.** Server enforces a strict allowlist; other values return `400`.

### `GetVehicle(ctx, uuid string, *GetVehicleOptions) (*VehicleRecord, error)`

`GET /api/vehicles/{uuid}/`. `GetVehicleOptions` embeds `GetEntityOptions` and adds `Search`, which narrows an `awardees(...)` expand in your shape to the IDVs whose identifiers, description, or awardee entity match; it doesn't filter the vehicle itself.

### `IterateVehicles(ctx, *ListVehiclesOptions) *Iterator[VehicleRecord]`

### `ListVehicleAwardees(ctx, uuid string, *ListVehicleAwardeesOptions) (*PaginatedResponse[VehicleAwardeeRecord], error)`

`GET /api/vehicles/{uuid}/awardees/`. The entities holding child IDVs under a vehicle. `ListVehicleAwardeesOptions` embeds `ListOptions` and adds `Search`, which keeps the awardee IDVs whose identifiers, description, or awardee entity match.

### `ListVehicleOrders(ctx, uuid string, *ListVehicleOrdersOptions) (*PaginatedResponse[ContractRecord], error)`

`GET /api/vehicles/{uuid}/orders/`. Task orders placed under a vehicle's child IDVs. `ListVehicleOrdersOptions` embeds `ListOptions` and adds `Ordering` (`award_date`, `obligated`, or `total_contract_value`; `-` for descending).

---

## Entities

### `ListEntities(ctx, *ListEntitiesOptions) (*PaginatedResponse[EntityRecord], error)`

`GET /api/entities/`. Federal vendors / recipients. Filters: `Search`, `CageCode`, `Cage`, `NAICS`, `Name`, `PSC`, `PurposeOfRegistrationCode`, `Socioeconomic`, `State`, `TotalAwardsObligated[Gte/Lte]`, `UEI`, `ZipCode`.

> `Cage` is the API's alias for `CageCode`; both filter the same field, and the server rejects a request that sets both.

### `GetEntity(ctx, key string, *GetEntityOptions) (*EntityRecord, error)`

`GET /api/entities/{key}/`. Key is the UEI or CAGE code. When `Shape` is empty, the server returns its comprehensive default; pass `ShapeEntitiesMinimal` for a slimmer payload.

### `IterateEntities(ctx, *ListEntitiesOptions) *Iterator[EntityRecord]`

### Entity sub-resources

All take a UEI plus `*EntitySubresourceOptions` (embeds `ListOptions` + `Ordering` + `Search` + `Extra`), except `ListEntitySubawards` (uses `EntitySubawardsOptions`) and `ListEntityLcats` (uses `EntityLcatsOptions`).

| Method | Endpoint |
| ------ | -------- |
| `ListEntityContracts(ctx, uei, *EntitySubresourceOptions)` | `GET /api/entities/{uei}/contracts/` |
| `ListEntityIDVs(ctx, uei, *EntitySubresourceOptions)` | `GET /api/entities/{uei}/idvs/` |
| `ListEntityOTAs(ctx, uei, *EntitySubresourceOptions)` | `GET /api/entities/{uei}/otas/` |
| `ListEntityOTIDVs(ctx, uei, *EntitySubresourceOptions)` | `GET /api/entities/{uei}/otidvs/` |
| `ListEntitySubawards(ctx, uei, *EntitySubawardsOptions)` | `GET /api/entities/{uei}/subawards/` |
| `ListEntityLcats(ctx, uei, *EntityLcatsOptions)` | `GET /api/entities/{uei}/lcats/` |
| `GetEntityBudgetFlows(ctx, uei, *EntityBudgetFlowsOptions)` | `GET /api/entities/{uei}/budget-flows/` |

They return `ContractRecord`, `IDVRecord`, `OTARecord`, `OTIDVRecord`, `SubawardRecord`, and `LcatRecord` rows respectively; `GetEntityBudgetFlows` returns an `*EntityBudgetFlowsPage`, whose `UEI` and `FiscalYear` (nil without a `FiscalYear` filter) are the page-level keys the API sends, of `EntityBudgetFlow` rows: an account-year's `FederalAccountSymbol` and `FiscalYear`, its budget context in `Account` (`*BudgetFlowAccount`), the `FundingOffice`, the contract totals, and the row's largest contracts as `[]BudgetFlowContract`, with `ContractsTruncated` and `PIIDs` as on `BudgetAccountRecipient`. Empty UEI is rejected client-side as `*ValidationError`.

`EntitySubawardsOptions` carries the subaward filters (`AwardKey`, `PrimeUEI`, `SubUEI`, `AwardingAgency`, `FundingAgency`, `FiscalYear[Gte/Lte]`, `Recipient`) plus `Ordering`. `EntityBudgetFlowsOptions` embeds `PageOptions` (`Page`, `Limit`) beside `FiscalYear`; budget flows are contract-side only.

### `GetEntityMetrics(ctx, uei string, months int, periodGrouping string, *MetricsOptions) (*MetricsResponse, error)`

`GET /api/entities/{uei}/metrics/{months}/{periodGrouping}/`. See [Metrics](#metrics) below.

---

## Opportunities, Notices, Forecasts, and Grants

### `ListOpportunities(ctx, *ListOpportunitiesOptions) (*PaginatedResponse[OpportunityRecord], error)`

`GET /api/opportunities/`. SAM.gov opportunities. Filters: `Active *bool`, `Agency`, `FirstNoticeDate[After/Before]`, `LastNoticeDate[After/Before]`, `NAICS`, `NoticeType`, `Ordering`, `PlaceOfPerformance`, `PSC`, `ResponseDeadline[After/Before]`, `Search`, `SetAside`, `SolicitationNumber`, `OpportunityID`, `Awarded *bool`, `AwardeeUEI`, `Domain`.

`Domain` picks which listing to search; the API defaults to `"sam"` and returns `*ValidationError` (HTTP 400) for a value it doesn't accept.

**Award fields** (Tango API 5.5.0). None is in a `Shape*` preset, so name the fields you want:

```go
opp, err := client.GetOpportunity(ctx, opportunityID, &tango.GetEntityOptions{
    Shape: "opportunity_id,title,awarded,award_date,award_amount,awardee,awardee_uei," +
        "award_count,solicitation_opportunity_id," +
        "awards(opportunity_id,notice_id,award_number,award_date,award_amount,awardee,awardee_uei)",
})
```

- `award_date`, `award_amount`, `awardee` and `awardee_uei` are filled only where SAM.gov posted an award notice; elsewhere they are null. `award_amount` is the text SAM.gov published, not a number.
- SAM.gov often posts an award as its own opportunity. When that award notice references its solicitation, the award's `solicitation_opportunity_id` points back to the solicitation, and the solicitation's `awards(...)` lists up to ten of the most recent linked awards; `award_count` is the full count. An award notice that does not reference its solicitation is not linked.
- `awarded` is true when the opportunity has an award of its own or has linked awards.
- The `Awarded` and `AwardeeUEI` filters (`AwardeeUEI` is case-insensitive and takes several) search every opportunity, not just active ones, so set `Active` to narrow to open opportunities.
- Notices accept `award_date`, `award_amount`, `awardee` and `awardee_uei` in `Shape` too.

**Attachment counts — `meta(attachments_count, files_count, links_count)`** (Tango API 5.9.0). An attachment's `type` is `file` (a document attached to the notice; only files have extracted text) or `link` (a URL the notice lists). `meta.files_count` counts the files and `meta.links_count` the links. `meta.attachments_count` still counts every attachment, links included, and an attachment of any other type counts only there, so files plus links need not equal it. **Null means unknown, not zero**: both new fields are null until the record has been counted. No `Shape*` preset names them. The opportunity embedded in a vehicle accepts them too: `opportunity(meta(files_count,links_count))`.

**Attachment extraction status — `attachments(extraction_status)`** (Tango API 5.11.0) on opportunities and notices reports `pending`, `extracting`, `completed`, `failed` or `unsupported` for each attachment, so you can tell why `extracted_text` is missing. It is returned only when named; `attachments(*)` does not carry it. `unsupported` marks a file type that cannot be extracted (for example ZIP or DWG); `failed` is a real extraction failure, though older files may still read `failed`.

```go
opp, err := client.GetOpportunity(ctx, opportunityID, &tango.GetEntityOptions{
    Shape: "opportunity_id,meta(attachments_count,files_count,links_count),attachments(name,type,extraction_status)",
})
```

**eBuy rows and the combined listing.** The request's `domain` query parameter decides what the rows hold. With no `domain` (or `sam`) every row is a SAM.gov opportunity shaped by `Shape`, and no row carries a `domain` key. `domain=ebuy` needs eBuy access (a linked GSA Schedule contract): without it the API returns 403, and where eBuy isn't enabled it returns 400. When `domain` includes `ebuy`, the API ignores `Shape` for every row:

- An eBuy row carries `domain: "ebuy"` and a fixed set of fields. `row.AsEbuyOpportunity()` decodes it into an `EbuyOpportunity` (`Domain`, `RequestID`, `RequestType`, `Title`, `Description`, `SetAsideType`, `ContractType`, `AwardMethod`, `ReferenceNumber`, `BuyerName`, `BuyerDepartment`, `BuyerAgency`, `PostedAt`, `ClosesAt`) and returns `ok == false` for any row whose `domain` is not `ebuy`. Every field except `Domain` can be null, `PostedAt` and `ClosesAt` are `*time.Time` read from ISO 8601 (a value with no offset being UTC), and keys the struct does not name, or a datetime that doesn't parse, land in `Extra`.
- A combined `sam,ebuy` listing returns its SAM rows first, each carrying `domain: "sam"` and the API's full unshaped fields (a notice with no parent opportunity carries `notice_id` instead of `opportunity_id`), followed by its eBuy rows. Read a SAM row's fields from the `OpportunityRecord`; keys outside the opportunity shape, such as `domain` and `notice_id`, sit in its `Extra`.
- A combined listing reports the parts it could not include in this page in `UpstreamWarnings` (for example `ebuy: unavailable`). When it cannot know the total it sends a null `count`, which `Count` reports as the number of rows on the page.

```go
for _, row := range page.Results {
    if opp, ok := row.AsEbuyOpportunity(); ok {
        if opp.Title != nil {
            fmt.Println("eBuy:", *opp.Title)
        }
        continue
    }
    if row.Title != nil {
        fmt.Println("SAM:", *row.Title)
    }
}
if len(page.UpstreamWarnings) > 0 {
    fmt.Println("not in this page:", page.UpstreamWarnings)
}
```

### `IterateOpportunities(ctx, *ListOpportunitiesOptions) *Iterator[OpportunityRecord]`

Rows follow the same rules as `ListOpportunities`, so `AsEbuyOpportunity` picks out the eBuy rows.

### `GetOpportunity(ctx, opportunityID string, *GetEntityOptions) (*OpportunityRecord, error)`

`GET /api/opportunities/{opportunity_id}/`. A single opportunity. Validates `opportunityID` non-empty client-side.

### `ListNotices(ctx, *ListNoticesOptions) (*PaginatedResponse[NoticeRecord], error)`

`GET /api/notices/`. Filters: `Active *bool`, `Agency`, `NAICS`, `NoticeType`, `PostedDate[After/Before]`, `PSC`, `ResponseDeadline[After/Before]`, `Search`, `SetAside`, `SolicitationNumber`.

Filter by organization with `Agency`; fetch one notice with `GetNotice`.

Notice shapes accept `attachment_count`, `file_count` and `link_count` (Tango API 5.9.0), with the same file/link split and the same null-means-unknown rule as `meta.files_count` / `meta.links_count` on opportunities, and `attachments(extraction_status)` (Tango API 5.11.0). The API returns the three counts when no shape is sent, but `ShapeNoticesMinimal` does not name them.

> **No ordering.** The notices viewset rejects every `?ordering=` value, so `ListNoticesOptions` deliberately omits an `Ordering` field (mirrors Python and Node).

### `IterateNotices(ctx, *ListNoticesOptions) *Iterator[NoticeRecord]`

### `GetNotice(ctx, noticeID string, *GetEntityOptions) (*NoticeRecord, error)`

`GET /api/notices/{notice_id}/`. A single notice. Validates `noticeID` non-empty client-side.

### `ListForecasts(ctx, *ListForecastsOptions) (*PaginatedResponse[ForecastRecord], error)`

`GET /api/forecasts/`. Filters: `Agency`, `AwardDate[After/Before]`, `FiscalYear[Gte/Lte]`, `Modified[After/Before]`, `NAICSCode`, `NAICSStartsWith`, `Ordering`, `Search`, `SourceSystem`, `Status`, `ID`.

### `IterateForecasts(ctx, *ListForecastsOptions) *Iterator[ForecastRecord]`

### `GetForecast(ctx, id string, *GetEntityOptions) (*ForecastRecord, error)`

`GET /api/forecasts/{id}/`. A single procurement forecast. Validates `id` non-empty client-side.

### `ListGrants(ctx, *ListGrantsOptions) (*PaginatedResponse[GrantRecord], error)`

`GET /api/grants/`. Filters: `Agency`, `ApplicantTypes`, `CFDANumber`, `GrantID`, `FundingCategories`, `FundingInstruments`, `OpportunityNumber`, `Ordering`, `PostedDate[After/Before]`, `ResponseDate[After/Before]`, `Search`, `Status`.

### `IterateGrants(ctx, *ListGrantsOptions) *Iterator[GrantRecord]`

### `GetGrant(ctx, grantID string, *GetEntityOptions) (*GrantRecord, error)`

`GET /api/grants/{grant_id}/`. A single grant opportunity. Validates `grantID` non-empty client-side.

---

## Protests

### `ListProtests(ctx, *ListProtestsOptions) (*PaginatedResponse[ProtestRecord], error)`

`GET /api/protests/`. Bid protests from GAO, the Court of Federal Claims (COFC) and the SBA Office of Hearings and Appeals (SBA OHA). Filters: `SourceSystem`, `Outcome`, `CaseType`, `Agency`, `CaseNumber`, `SolicitationNumber`, `NaicsCode` (SBA OHA size and NAICS appeals only), `Protester`, `Search`, `FiledDate[After/Before]`, `DecisionDate[After/Before]`.

> **No ordering.** The viewset rejects ordering; `ListProtestsOptions` deliberately omits the field.

### `IterateProtests(ctx, *ListProtestsOptions) *Iterator[ProtestRecord]`

### `GetProtest(ctx, caseID string, *GetEntityOptions) (*ProtestRecord, error)`

`GET /api/protests/{caseID}/`.
`caseID` is the UUID returned as `case_id` by `ListProtests`; the route does not accept a case number such as `B-423274` or `26-292`.
To look a case up by number, call `ListProtests` with `CaseNumber` set and read `case_id` from the result.

> **Typed return.** Returns `*ProtestRecord` with a field, nil when absent, for every scalar the API serves: the four dates (`FiledDate`, `PostedDate`, `DecisionDate`, `DueDate`) as `*Date`, and a `*string` for each of `CaseID`, `SourceSystem`, `CaseNumber`, `Title`, `Protester`, `Agency`, `SolicitationNumber`, `CaseType`, `Outcome`, `DocketURL`, `DecisionURL`, plus the opt-in `ChallengedParty`, `NAICSCode`, `SizeStandard`, `OutcomeReason`, `Judge`, `Digest`, and `DecisionText`; and `Organization *AwardOffice`, `Dockets []ProtestDocket`, `Decisions []ProtestDecision`, `ResolvedAgency *ProtestResolvedAgency`, and `ResolvedProtester *ProtestResolvedProtester`. `ListProtests` rows are the same model.

Use `Shape: "...,dockets(*),decisions(*)"` to include the nested docket and decision entries.

> **`decision_text` needs an Enterprise plan, on the case and on each docket.** Below that plan the key is **absent rather than null** (withheld and named in `meta.upgrade_hints`), so `DecisionText` stays `nil` on the case and on every `ProtestDocket`, whether you name `decision_text`, `dockets(decision_text)`, `dockets`, or `dockets(*)`. `ShapeProtestsMinimal` names neither `decision_text` nor `dockets`.

---

## Contract appeals

Contract Disputes Act appeal decisions from the two boards of contract appeals — the Civilian Board (CBCA) for civilian agencies, and the Armed Services Board (ASBCA) for defense.

> **These are not bid protests.** An appeal disputes a contracting officer's final decision under a contract the government already awarded — a claim for money, a termination, a default. A protest challenges the award itself and lives on [`/api/protests/`](#protests). The two resources share no identifiers and no vocabulary.

### `ListContractAppeals(ctx, *ListContractAppealsOptions) (*PaginatedResponse[ContractAppealRecord], error)`

`GET /api/contract_appeals/`. Filters: `Board`, `Docket`, `Appellant`, `Judge`, `DecisionType`, `DecisionDate[After/Before]`, `Listed`, `DocumentID`, `Search`, `Ordering`.

`Ordering` is one of `decision_date`, `appellant`, `first_listed_at` or `rank`, defaulting to `-decision_date`. `rank` is only meaningful alongside a non-empty `Search`.

`Listed` is a `*bool` so that `false` is a real filter value rather than an absent one. `Appellant` matches the contractor's name as the board published it — there is no entity resolution behind it, so a company that appears under two spellings needs two queries.

> **`Board` is the split that matters.** Docket numbering, decision-type wording and listing practice all differ between CBCA and ASBCA, so a filter tuned against one board's rows can return nothing against the other's.

> **An unshaped row carries only a core subset of the columns.** Pass `ShapeContractAppealsComprehensive` (or your own field list) when you need the rest. Every field on `ContractAppealRecord` is a pointer for exactly this reason: a missing field means "not asked for or not served", never "empty".

### `IterateContractAppeals(ctx, *ListContractAppealsOptions) *Iterator[ContractAppealRecord]`

### `GetContractAppeal(ctx, uuid string, *GetEntityOptions) (*ContractAppealRecord, error)`

`GET /api/contract_appeals/{uuid}/`.

> **Typed return.** Returns `*ContractAppealRecord` with named fields (`UUID`, `Board`, `DocketNumbers []string`, `DocketSource`, `DocketRaw`, `DecisionDate *Date`, `DecisionDateRaw`, `DecisionDateRepaired`, `Appellant`, `Judge`, `DecisionType`, `DecisionTypeRaw`, `URL`, `DocumentID`, `ListingURL`, `ListingYear`, `FirstListedAt *time.Time`, `Listed`, `TextStatus`, `TextCharCount`, `DecisionText`, `Extra map[string]any`).

> **The decision body is `decision_text`, on the Enterprise plan only.** Below that plan the key is **absent rather than null**, so `DecisionText` stays `nil` — never read `nil` as "this decision has no text". `TextStatus` and `TextCharCount` describe the extracted text at every plan and read as a pair: a status claiming text alongside a zero character count is a document that has not yielded any. Neither `Shape*` preset names `decision_text`; ask for it explicitly.

```go
rec, err := client.GetContractAppeal(ctx, uuid, &tango.GetEntityOptions{
    Shape: "uuid,board,decision_date,decision_text",
})
```

A consolidated appeal is decided once and carries several dockets, which is why `DocketNumbers` is a slice; `Docket` matches any one of them. `Listed` reports whether the decision is still on a board listing — a board rebuilds its index in place, so a decision can drop off one without being withdrawn.

Alerts on this resource use query type `contract_appeal` and deliver `alerts.contract_appeal.match`; see [`WEBHOOKS.md`](WEBHOOKS.md).

---

## Federal Register

Rules, proposed rules, notices and presidential documents published in the Federal Register since 1994 (Tango API 5.3.0+).

### `ListFederalRegisterDocuments(ctx, *ListFederalRegisterDocumentsOptions) (*PaginatedResponse[FederalRegisterDocumentRecord], error)`

`GET /api/federal_register/`. Filters, every one the endpoint accepts:

- `Search`: ranked full-text search over the title, abstract and action; wrap it in double quotes for a phrase.
- `DocumentNumber`: exact FR document number (for example `2016-31922`); several match any of them. A number the Federal Register reused before 2016 matches every document that carries it.
- `Type`: `Notice`, `Rule`, `Proposed Rule`, `Presidential Document`, `Correction`, `Sunshine Act Document` or `Uncategorized Document`, case-insensitive; several match any of them. Documents published before 2008 are mostly `Uncategorized Document`.
- `Agency`: a Tango organization name, abbreviation, code or organization key (for example `EPA`), matching a document when any agency it lists falls within that organization, so a department includes its sub-agencies; several match any of them.
- `FRAgency`: the Federal Register's own agency slug (for example `environmental-protection-agency`); several match any of them.
- `PublicationDate[After/Before]`, `EffectiveOn[After/Before]`, `CommentsCloseOn[After/Before]`: inclusive dates (`YYYY-MM-DD`).
- `CommentsOpen *bool`: true for documents whose comment period closes today or later, false for those already closed. Documents with no comment deadline match neither.
- `CFRTitle` (for example `40`) and `CFRPart` (for example `52`); `CFRPart` requires `CFRTitle`, and both must match the same CFR reference.
- `Significant *bool`: significant under Executive Order 12866.
- `RIN`: a Regulation Identifier Number (for example `2060-AV16`); several match any of them.
- `ExecutiveOrderNumber`: exact executive order number.
- `Ordering`: `publication_date` (the default, as `-publication_date`), `effective_on`, `comments_close_on`, `document_number` or `rank`. `rank` requires a non-empty `Search`.

`ShapeFederalRegisterMinimal` is the API's default list shape.

### `IterateFederalRegisterDocuments(ctx, *ListFederalRegisterDocumentsOptions) *Iterator[FederalRegisterDocumentRecord]`

Walk every document matching the options.

### `GetFederalRegisterDocument(ctx, documentUUID string, *GetEntityOptions) (*FederalRegisterDocumentRecord, error)`

`GET /api/federal_register/{uuid}/`. The route takes the document's `uuid`, **not its `document_number`**, which is not unique on its own: the Federal Register reused some numbers before 2016. Look a document up by number with `ListFederalRegisterDocuments` and `DocumentNumber`.

`full_text` (the document's plain text) is returned only when named in `Shape`, and neither `ShapeFederalRegisterMinimal` nor `ShapeFederalRegisterComprehensive` names it, since it can run to several MB.

```go
page, err := client.ListFederalRegisterDocuments(ctx, &tango.ListFederalRegisterDocumentsOptions{DocumentNumber: []string{"2016-31922"}})
if err != nil {
    return err
}
doc, err := client.GetFederalRegisterDocument(ctx, *page.Results[0].UUID, &tango.GetEntityOptions{
    Shape: tango.ShapeFederalRegisterComprehensive + ",full_text",
})
```

Alerts on this resource use query type `federal_register` and deliver `alerts.federal_register.match`; see [`WEBHOOKS.md`](WEBHOOKS.md).

---

## Award announcements

Federal award announcements from two sources, named on every row in `source` and `source_name` (Tango API 5.14.0+). The resource is available at every tier.

- `official_release` rows are the awards of $7.5 million or more that the Department of War publishes in its daily contracts release, with the text as published.
- `makegov_generated` rows cover new civilian IDVs of $25 million or more and every new OTA and OT IDV. They are written by MakeGov from FPDS data with a language model and **are not government text**.

A generated announcement is dropped when an official release covers the same award.

### `ListAwardAnnouncements(ctx, *ListAwardAnnouncementsOptions) (*PaginatedResponse[AwardAnnouncementRecord], error)`

`GET /api/news/award_announcements/`. Filters, every one the endpoint accepts:

- `Search`: full-text search over the title and text, where a title match ranks above a text match; wrap it in double quotes for a phrase.
- `Source`: `AwardAnnouncementSourceOfficialRelease` or `AwardAnnouncementSourceMakeGovGenerated`.
- `Agency`: the awarding organization, as a Tango agency name, abbreviation, code or organization key (for example `Navy`); several match any of them.
- `Component`: the DoD component as printed in the official release (for example `NAVY`), matched exactly but case-insensitively; several match any of them. Generated announcements have no component.
- `PublishedDate[After/Before]`, `AwardDate[After/Before]`: inclusive dates (`YYYY-MM-DD`).
- `AmountMin`, `AmountMax`: inclusive bounds on the announced amount in US dollars. `value_kind` on each row says what kind of figure `amount` is.
- `PIID`: a contract number named in the announcement, as printed or not (`N00019-25-C-0070` or `N0001925C0070`), since dashes and case are ignored; several match any of them.
- `Awardee`: case-insensitive substring of an awardee name, at least 3 characters; a shorter value returns `*ValidationError`.
- `UEI`: exact UEI of an awardee. Official releases print no UEI, so this matches only where one was resolved.
- `ActionType`, `AnnouncementType`: several match any of them.
- `Civilian`, `IsModification`, `IsMultipleAward` (all `*bool`).
- `SmallBusiness *bool`: true keeps announcements with at least one small-business awardee, false keeps those whose awardees are stated not to be small. Generated announcements state neither, so they match neither value.
- `IncludeWithdrawn *bool`: announcements DoD later withdrew are hidden from lists unless this is true.
- `Ordering`: `published_date`, `amount` or `rank`, with `-` for descending. The default is `-published_date`, or `-rank` under `Search`. `rank` requires a non-empty `Search`. Descending `published_date` and `amount` sort rows with no value last.

`ShapeAwardAnnouncementsMinimal` is the API's default list shape. It leaves out `text`, which can run past 16,000 characters; name `text` in `Shape` to get it on a list.

### `IterateAwardAnnouncements(ctx, *ListAwardAnnouncementsOptions) *Iterator[AwardAnnouncementRecord]`

Walk every announcement matching the options.

### `GetAwardAnnouncement(ctx, announcementUUID string, *GetEntityOptions) (*AwardAnnouncementRecord, error)`

`GET /api/news/award_announcements/{uuid}/`. A withdrawn announcement stays retrievable here, with `is_withdrawn` set. The default shape is `ShapeAwardAnnouncementsComprehensive`, which carries `text` and two expands: `awardees(name,uei,location,small_business)` and `organization(organization_id,office_code,office_name,agency_code,agency_name,department_code,department_name)`.

```go
page, err := client.ListAwardAnnouncements(ctx, &tango.ListAwardAnnouncementsOptions{
    Source:    tango.AwardAnnouncementSourceOfficialRelease,
    AmountMin: "100000000",
    Ordering:  []string{"-amount"},
})
if err != nil {
    return err
}
row, err := client.GetAwardAnnouncement(ctx, *page.Results[0].UUID, nil)
```

Alerts on this resource use query type `award_announcement` and deliver `alerts.award_announcement.match`; see [`WEBHOOKS.md`](WEBHOOKS.md).

---

## State and Local (SLED)

**Beta.** State, local and education procurement — solicitations that never appear on SAM.gov because they were never federal. Coverage is partial and grows one jurisdiction at a time.

This data does not join to the federal data: no UEI, no PIID, no agency-hierarchy key and no NAICS/PSC crosswalk. The `organization(*)` expand here is three strings, not the federal 7-key office payload.

### `ListSledOpportunities(ctx, *ListSledOpportunitiesOptions) (*PaginatedResponse[SledOpportunityRecord], error)`

`GET /api/sled/opportunities/`. Filters: `State`, `Jurisdiction`, `Status`, `Active`, `Agency`, `SolicitationNumber`, `SolicitationType`, `HasDocuments`, `RevisionKind`, `Naics`, `Nigp`, `Unspsc`, `Category`, `CategoryCode`, `Posted[After/Before]`, `ResponseDeadline[After/Before]`, `FirstSeen[After/Before]`, `ChangeSeenAfter`, `Modified[After/Before]`, `Platform`, `NativeID`, `ExternalID`, `Search`, `Ordering`, `Verbose`.

> **Leaving both `Status` and `Active` unset returns open solicitations only.** Only about a fifth of the corpus is open, and a portal drops a closed solicitation rather than restating it, so the API defaults the list to `status=open`. Set `Status` explicitly to page the whole corpus; `Status: "open|unknown"` also reaches the standing rosters and dateless RFIs that `unknown` covers. `GetSledOpportunity` returns a solicitation whatever its status.
>
> This method deliberately does not synthesize `status=open` client-side: doing so would make `Active: boolPtr(false)` unreachable, since `active=false` is the complement of open rather than an independent value.

> **`Status` is Tango's answer, not the portal's.** It is derived from the portal's word, the deadline and the clock, and refreshed every fifteen minutes. The portal's own word is served as `source_status`, is frozen at last capture, and is **not** filterable — most of what it calls open already has a passed deadline.

`Active` and `HasDocuments` are `*bool` so that `false` is a real filter value rather than an absent one. Use `Extra` for anything the struct does not name. `Verbose: true` adds `description` and `contact` to each list row; `description` is otherwise detail-only because its longest values run past 120,000 characters.

`Search` is ranked over title, agency, identifiers, category labels and description, widened by the solicitations whose *attachment text* matched. A row that matched on its description gains a `snippet` with the matching passage; a title-or-agency match carries none. Attachment matching contributes ids only.

`category_codes` scheme tagging is mid-migration, so **`Naics` matches only the small tagged share**. Use `CategoryCode` to match a code under any scheme, including the untagged pre-migration strings.

### `IterateSledOpportunities(ctx, *ListSledOpportunitiesOptions) *Iterator[SledOpportunityRecord]`

### `GetSledOpportunity(ctx, opportunityID string, *GetEntityOptions) (*SledOpportunityRecord, error)`

`GET /api/sled/opportunities/{opportunityID}/`. Returns the solicitation whatever its status.

> **`meta.attachment_count` can be lower than `len(attachments)`.** Some portals auto-generate a cover sheet alongside the real documents; it is listed and flagged `is_generated_summary`, but excluded from the count and from `has_documents`. The count answers "does this record hold its solicitation package"; the array answers "what files exist".

`size_bytes` and `char_count` only mean something as a pair — 3 MB that yielded no characters is a scan awaiting OCR. `raw(*)` needs a Small plan or above and is explicitly unstable: its shape varies by portal platform. The `changes` inside `revisions(*)`, which `ShapeSledOpportunitiesComprehensive` names, needs a Small plan too: below it each revision's `changes` key is absent rather than null (withheld and named in `meta.upgrade_hints`), so `SledOpportunityRevision.Changes` stays `nil`; `changed_fields` names what moved at every plan.

> **The document body is `attachments(extracted_text)`, on a Small plan or above** (API 4.25.1+). It must be **named** — no `Shape*` preset includes it and `attachments(*)` does not carry it, because the API resolves the body only for a caller who asked. Its key is **absent rather than null** whenever the text is not being served: below Small (withheld and named in `meta.upgrade_hints`), on a contested document, or where it could not be resolved. A **contested document never returns text at any plan**, because its stored bytes disagree with what the record advertised.
>
> Searching document text and reading it are separate: `Search` matches inside attachment text on every plan and returns no fragment of it.

```go
row, err := client.GetSledOpportunity(ctx, id, &tango.GetEntityOptions{
    Shape: "opportunity_id,attachments(name,size_bytes,extracted_text)",
})
```

### `ListSledOpportunityRevisions(ctx, opportunityID string, *ListSledOpportunityRevisionsOptions) (*PaginatedResponse[SledOpportunityRevision], error)`

`GET /api/sled/opportunities/{opportunityID}/revisions/`. Paging: the embedded `PageOptions` (`Page`, `Limit`). Filters: `Kind`, `SourceDeclared`, `Observed[After/Before]`. The route isn't shaped: every row is a `SledOpportunityRevision`, the model of the `revisions` expand, carrying `ObservedAt`, `Sequence`, `Kind`, `ChangedFields`, and `SourceDeclared`, plus `Changes` on a Small plan or above. `ObservedAt` is a `*time.Time`; the API sends it without an offset, and it is UTC.

`Changes` is a `*SledRevisionChanges` with one field per field that can move, nil unless it moved this revision. `Title`, `SourceStatus`, `Agency`, `SolicitationNumber`, and the three `Contact…` fields are `*SledRevisionTextChange` with `*string` sides. `Description` is a `*SledRevisionDescriptionChange`, whose `From` and `To` are `*SledRevisionText`: `Text` holds the value, cut to its first 500 characters when `Length` (the full length) is set. `DueDate` (the move behind `response_deadline`) and `PostedDate` are `*SledRevisionDateChange` with `*time.Time` sides, `CategoryCodes` is the sorted codes before and after, and `Files` lists the paths `Added`, `Removed`, and `Replaced` (same path, new content). A `From` is nil when the field was empty before.

> **`observed_at` is the scrape that saw the change, not the date the agency made it.** No state portal emits amendment notices, so `kind` is Tango's inference from the diff on about 95% of revisions, resolution is that state's crawl cadence, and history starts when Tango began reading the jurisdiction rather than when the solicitation was posted.

Unlike the `revisions(*)` expand, this route serves `enrichment` rows — Tango's own detail fetch filling in coverage rather than an agency amendment. Pass `Kind: "enrichment"` for only those. `changes` (the per-field before and after) needs a Small plan; `changed_fields` names what moved at every plan.

### `GetSledCoverage(ctx) (*SledCoverage, error)`

`GET /api/sled/opportunities/coverage/`. Takes no parameters; neither shaped nor paginated. Returns `GeneratedAt`, corpus `Totals` (`*SledCoverageTotals`: opportunity, forecast, and jurisdiction counts and a count per status), and one `SledStateCoverage` per state (its total, a count per status, its jurisdiction levels, and `LastChangeObservedAt`). Each count per status is a `*SledStatusCounts` with `Open`, `Closed`, `Awarded`, `Cancelled`, and `Unknown`; the API sends all five, zero included.

> **Call this before treating a per-state count as market size.** A thin result for a state is at least as likely to be a portal Tango does not read as a quiet market, and that is the ambiguity this endpoint exists to resolve.

Returns corpus totals plus one row per jurisdiction — the total, the count in each of the five statuses, the jurisdiction levels present, and when a solicitation there last changed. Every state row carries all five status buckets whether or not they have rows, so a total and two buckets never invite subtraction.

### `ListSledForecasts(ctx, *ListSledForecastsOptions) (*PaginatedResponse[SledForecastRecord], error)`

`GET /api/sled/forecasts/`. Filters: `State`, `Agency`, `ProcurementCategory`, `ProcurementMethod`, `ContractNumber`, `IncumbentName`, `Advertisement[After/Before]`, `FirstSeen[After/Before]`, `Modified[After/Before]`, `Search`, `Ordering`.

> **No liveness at all.** A forecast has no deadline to have passed, so there is no `Status` field, no `Active` field, and no open-only default. Currency is the caller's call from `estimated_advertisement_date`, which is the **start of the published quarter** rather than a posting date — `estimated_advertisement_raw` keeps the portal's own words, and a large share of rows publish no quarter at all.

`estimated_value(min,max,raw)` is parsed from a free-text award band at serve time. A band naming one number is a floor, so `max` is null — never read a missing `max` as an unbounded ceiling. `incumbent_name` is published text, not a resolved Tango entity.

### `IterateSledForecasts(ctx, *ListSledForecastsOptions) *Iterator[SledForecastRecord]`

### `GetSledForecast(ctx, forecastID string, *GetEntityOptions) (*SledForecastRecord, error)`

`GET /api/sled/forecasts/{forecastID}/`.

---

## Exclusions

SAM.gov exclusions: debarments, suspensions and other ineligibility actions.

### `ListExclusions(ctx, *ListExclusionsOptions) (*PaginatedResponse[ExclusionRecord], error)`

`GET /api/exclusions/`. Filters: `Active *bool`, `Delisted *bool`, `ClassificationType`, `ExclusionType`, `ExclusionProgram`, `ExcludingAgencyCode`, `ExcludingAgencyName`, `UEI`, `CageCode`, `NPI`, `EntityUEI`, `ActivateDate[After/Before]`, `TerminationDate[After/Before]`, `UpdateDate[After/Before]`, `Agency`, `Search`, `Ordering`.

`Agency` (Tango API 5.3.0+) scopes by the excluding agency as a Tango organization: a Tango agency name, abbreviation, code or organization key (for example `EPA`) that matches the whole organization subtree, so a department includes its sub-agencies; several match any of them. Exclusion shapes also accept `organization_id` and the `organization(...)` expand (the same seven keys as on budget accounts).

> **`Active` is derived at query time.** An exclusion is active when it is not delisted, has activated and has not terminated. Reaching a termination date changes the answer without any write, so it fires no alert. `Delisted` is different: it means SAM lifted or withdrew the exclusion.

Most exclusions name individuals and carry no UEI. `EntityUEI` matches only when an exclusion's UEI resolved to a registered entity.

### `IterateExclusions(ctx, *ListExclusionsOptions) *Iterator[ExclusionRecord]`

### `GetExclusion(ctx, exclusionKey string, *GetEntityOptions) (*ExclusionRecord, error)`

`GET /api/exclusions/{exclusion_key}/`.

---

## DIBBS

Defense Logistics Agency solicitations and awards from the DLA Internet Bid Board System. Whether an RFQ or RFP is open is derived at query time from its closing date.

### `ListDibbsRfqs(ctx, *ListDibbsRfqsOptions) (*PaginatedResponse[DibbsRfqRecord], error)`

`GET /api/dibbs/rfqs/`. Filters: `Open *bool`, `NSN`, `PartNumber`, `FSC`, `Solicitation`, `PurchaseRequest`, `SetAside` (`"Y"` / `"N"`), `StatusCode`, `Organization`, `QuantityMin` / `QuantityMax`, `ReturnByDate[After/Before]`, `IssueDate[After/Before]`, `Search`, `Ordering`, and, on a Small plan or above, `ApprovedSourceCAGECode`, `ApprovedPartNumber`, `ReferenceCAGECode` and `PriorAwardeeCAGECode` (below Small these four return a 403 `tier_required` `*APIError`).

The solicitation document's parsed data comes as five expands, each on a Small plan or above (Tango API 5.25.0+; `text` 5.26.0+). Below Small a shape naming them is not refused: the API leaves them out and names them in `meta.upgrade_hints.fields`.

| Expand | Field | What it holds |
| --- | --- | --- |
| `details` | `Details *DibbsRfqDetails` | The line's terms: buyer, CLIN, DPAS rating, delivery days, FOB, inspection and acceptance points, packaging, clause codes, first-article and drawing flags, and an excerpt. `nil` until the document is parsed. |
| `approved_sources` | `ApprovedSources []DibbsRfqApprovedSource` | CAGE code, part number and company name of each approved source. |
| `reference_drawings` | `ReferenceDrawings []DibbsRfqReferenceDrawing` | CAGE code, drawing number and kind (`BASIC` / `REFERENCE`). |
| `procurement_history` | `ProcurementHistory []DibbsRfqProcurementHistory` | The NSN's prior awards, newest first: CAGE code, contract number, quantity, unit cost, award date, surplus. |
| `text` | `Text *DibbsRfqText` | The solicitation PDF's text: `char_count`, `page_count`, `extraction_status`, `extracted_at`, and `extracted_text`. `nil` until the PDF is extracted. |

> **`text(extracted_text)` is retrieve-only.** The body averages about 68K characters, so `ListDibbsRfqs` returns 400 `unknown_field` for it and `text(*)` there fills only the counts, status and extraction time; fetch the body with `GetDibbsRfq`.

### `ListDibbsRfps(ctx, *ListDibbsRfpsOptions) (*PaginatedResponse[DibbsRfpRecord], error)`

`GET /api/dibbs/rfps/`. Filters: `Open *bool`, `NSN`, `PartNumber`, `FSC`, `Solicitation`, `BuyerCode`, `Organization`, `IssuedDate[After/Before]`, `ClosesDate[After/Before]`, `Search`, `Ordering`.

### `ListDibbsAwards(ctx, *ListDibbsAwardsOptions) (*PaginatedResponse[DibbsAwardRecord], error)`

`GET /api/dibbs/awards/`. One row per award line item. Filters: `NSN`, `PartNumber`, `FSC`, `Solicitation`, `AwardNumber`, `DeliveryOrderNumber`, `PurchaseRequest`, `AwardeeCage`, `Entity`, `Organization`, `AwardDate[After/Before]`, `PostedDate[After/Before]`, `TotalContractPriceMin` / `TotalContractPriceMax`, `Search`, `Ordering`.

> **Order-level money repeats per line.** `total_contract_price` is the whole order's price, carried on every line item of that order, so it does not sum across rows.

### `IterateDibbsRfqs`, `IterateDibbsRfps`, `IterateDibbsAwards`

Walk every row matching the options.

### `GetDibbsRfq`, `GetDibbsRfp`, `GetDibbsAward(ctx, uuid string, *GetEntityOptions)`

Return `*DibbsRfqRecord`, `*DibbsRfpRecord`, and `*DibbsAwardRecord`.

`GET /api/dibbs/{rfqs,rfps,awards}/{uuid}/`.

---

## SBIR and STTR

SBIR and STTR topics, and the solicitation cycles they are released under.

### `ListSbirTopics(ctx, *ListSbirTopicsOptions) (*PaginatedResponse[SbirTopicRecord], error)`

`GET /api/sbir/topics/`. Filters: `Activity` (`"open"`, `"closed"` or `"unknown"`), `Agency` (partial match on the raw agency text, not organization-resolved), `TopicNumber`, `SolicitationNumber`, `CycleName` (the DSIP solicitation cycle, exact, for example `DOD_SBIR_2026_P1_CBZ`; Tango API 5.3.1+, which also serves `cycle_name` on topics), `Year`, `DocSource`, `CloseDate[After/Before]`, `OpenDate[After/Before]`, `ReleaseDate[After/Before]`, `Search`, `Ordering`.

### `ListSbirSolicitations(ctx, *ListSbirSolicitationsOptions) (*PaginatedResponse[SbirSolicitationRecord], error)`

`GET /api/sbir/solicitations/`. Filters: `Activity` (`"open"` or `"closed"`), `Program` (`"SBIR"` / `"STTR"`), `SolicitationNumber`, `CycleName`, `SolicitationStatus`, `OutOfCycle *bool`, `Year`, `StartDate[After/Before]`, `EndDate[After/Before]`, `Search`, `Ordering`.

### `IterateSbirTopics`, `IterateSbirSolicitations`

Walk every row matching the options.

### `GetSbirTopic(ctx, topicID string, *GetEntityOptions) (*SbirTopicRecord, error)`, `GetSbirSolicitation(ctx, solicitationID string, *GetEntityOptions) (*SbirSolicitationRecord, error)`

`GET /api/sbir/topics/{topic_id}/` and `GET /api/sbir/solicitations/{solicitation_id}/`.

Topic and solicitation shapes accept the `organization(...)` expand (the same seven keys as on budget accounts).

---

## GSA eBuy

GSA eBuy requests (RFQs, RFPs and RFIs), Tango API 5.1.0 and later.

**Scoped to your own schedule contracts.** You see only requests posted under the GSA schedule contracts your account is linked to. The list and detail endpoints require the Pro tier or above (below it they return 403). With no linked contract the list is empty rather than an error, so use `GetEbuyAccess` to tell "no access" from "no matches".

Data caveats:

- `status` is frozen at the last-seen state. eBuy only carries currently-active requests, so a request that closes stops appearing rather than getting a final row; `Open` means "open the last time it was seen". Read `last_seen` for staleness.
- `contract_number` is accepted as a filter but never returned in any payload.
- `buyer_agency_code` and some other buyer and contact fields are sparse on older requests.

### `ListEbuyRequests(ctx, *ListEbuyRequestsOptions) (*PaginatedResponse[EbuyRequestRecord], error)`

`GET /api/ebuy/requests/`. Filters: `Search` (title, description, reference number, request id and attachment text; ranked by relevance unless `Ordering` is set), `RfqID`, `ReferenceNumber` (dash-insensitive), `RequestType` (`RFQ` / `RFP` / `RFI`), `Status` (`Open` / `Cancelled`, frozen), `Sin`, `Schedule`, `BuyerAgency` (as fed), `Agency` (name, abbreviation or code, including sub-agencies), `ContractNumber` (one of your own linked contracts; any other returns nothing), `IssueDate[After/Before]`, `CloseDate[After/Before]`, `Ordering` (`issue_date`, `close_date`, `last_seen`, `modified`; default `-issue_date`). Every list filter but `Ordering` matches any of its values. `ShapeEbuyRequestsMinimal` is the API's default list shape.

### `IterateEbuyRequests`

Walk every request matching the options.

### `GetEbuyRequest(ctx, rfqID string, *GetEntityOptions) (*EbuyRequestRecord, error)`

`GET /api/ebuy/requests/{rfq_id}/`. A request outside your scope returns `*NotFoundError`, the same as an unknown id. The default shape carries every field plus `organization(*)` and `attachments(*)`. An attachment with `is_link: true` is an outbound URL in `doc_path` with no stored document.

> **The document text is `attachments(extracted_text)`** (API 5.9.1+). It must be **named** — neither the default shape nor `attachments(*)` carries it, and no `Shape*` preset includes it. Its key is **absent rather than null** on an attachment with no text: a link, an empty scan, or a document not yet extracted.

```go
row, err := client.GetEbuyRequest(ctx, "RFQ1835158", &tango.GetEntityOptions{
    Shape: "rfq_id,attachments(doc_seq_num,doc_name,extracted_text)",
})
```

### `GetEbuyAttachmentURL(ctx, rfqID string, docSeqNum int) (string, error)`

`GET /api/ebuy/requests/{rfq_id}/attachments/{doc_seq_num}/download/`. The API redirects to a presigned URL valid for about five minutes; the SDK does not follow the redirect and returns the target, so fetch it promptly. A link entry returns `*EbuyLinkAttachmentError` (which unwraps to `*ValidationError`) with the link in `URL`; a document not captured yet returns `*NotFoundError`.

### `GetEbuyAccess(ctx) (*EbuyAccess, error)`

`GET /api/ebuy/access/`. `Enabled`, `Reason` (`"tier_required"` or `"no_contract_grant"`, nil when enabled; `tier_required` wins when both apply) and `Contracts` (your own linked contracts, sorted).

---

## IT Dashboard

### `ListItDashboard(ctx, *ListItDashboardOptions) (*PaginatedResponse[ItDashboardInvestmentRecord], error)`

`GET /api/itdashboard/`. Federal IT investments. **Filters are tier-gated** by the API:

- Free: `Search`, `AgencyName`, `Agency`, `PreviousUII`
- Pro: `AgencyCode`, `TypeOfInvestment`, `UpdatedTime[After/Before]`
- Business+: `CIORating`, `CIORatingMax`, `PerformanceRisk`

`Agency` (Tango API 5.3.0+) takes a Tango agency name, abbreviation, code or organization key (for example `EPA`) that matches the whole organization subtree, so a department includes its sub-agencies; several match any of them.

`PreviousUII` finds the investment or investments that superseded a retired UII.

Hitting a gated filter on a lower tier returns `403` (surfaces as `*APIError` with `StatusCode 403`).

CIO ratings: `1` = High Risk, `2` = Moderately High, `3` = Medium, `4` = Moderately Low, `5` = Low.

### `IterateItDashboard(ctx, *ListItDashboardOptions) *Iterator[ItDashboardInvestmentRecord]`

### `GetItDashboard(ctx, uii string, *GetEntityOptions) (*ItDashboardInvestmentRecord, error)`

`GET /api/itdashboard/{uii}/`. UII is the Unique Investment Identifier.

---

## GSA eLibrary

### `ListGsaElibraryContracts(ctx, *ListGsaElibraryContractsOptions) (*PaginatedResponse[GsaElibraryContractRecord], error)`

`GET /api/gsa_elibrary_contracts/`. Filters: `Active *bool`, `Delisted *bool`, `Schedule`, `ContractNumber`, `Key`, `PIID`, `UEI`, `SIN`, `Search`, `Ordering`.

> **The list returns only active contracts by default** (Tango API 5.27.0+). A contract is active when GSA still lists it on eLibrary and its current option period ends today or later. Setting `Active` or `Delisted` replaces that default: `Active` set to false returns the inactive ones, and `Delisted` set to true the ones GSA no longer lists. `GetGsaElibraryContract` returns a contract whatever its status, and the `gsa_elibrary` expand on IDVs and vehicle awardees is not filtered.

Each record carries `Active`, `Listed`, `DelistedOn` (when GSA stopped listing it, or nil), and `CurrentOptionPeriodEndDate`. The same four fields appear on the `gsa_elibrary` expand.

### `IterateGsaElibraryContracts(ctx, *ListGsaElibraryContractsOptions) *Iterator[GsaElibraryContractRecord]`

### `GetGsaElibraryContract(ctx, uuid string, *GetEntityOptions) (*GsaElibraryContractRecord, error)`

`GET /api/gsa_elibrary_contracts/{uuid}/`. Python-only on the sibling SDKs; included here for parity.

---

## LCATs

### `ListLcats(ctx, *ListLcatsOptions) (*PaginatedResponse[LcatRecord], error)`

Labor Categories. LCATs live under owner resources in the Tango API — there is no top-level `/api/lcats/` endpoint. `ListLcats` dispatches based on which field on `*ListLcatsOptions` is set:

- `UEI` set → `GET /api/entities/{uei}/lcats/`
- `IDVKey` set → `GET /api/idvs/{key}/lcats/`
- Both set → UEI wins (mirrors the Node SDK)
- Neither set → returns `*ValidationError`

The embedded `EntityLcatsOptions` carries `Ordering`, `Search`, plus the standard `ListOptions` (Page / Limit / Cursor / Shape / Flat / FlatLists).

### `IterateLcats(ctx, *ListLcatsOptions) *Iterator[LcatRecord]`

Same dispatch rules as `ListLcats`; the iterator walks pages of the dispatched endpoint.

See also: `ListEntityLcats(ctx, uei, *EntityLcatsOptions)` and `ListIDVLcats(ctx, key, *EntityLcatsOptions)`, and their iterators `IterateEntityLcats` and `IterateIDVLcats`, for direct sub-resource calls when you already know the owner type.

---

## Metrics

Rolling-window metrics aggregated by NAICS, PSC, or entity. All three concrete getters take `(code, months, periodGrouping, opts)` where `months > 0` and `periodGrouping` is typically `"month"`, `"quarter"`, or `"year"`. `MetricsOptions` (nil sends nothing) carries `FiscalYear` (align periods to the federal fiscal year), `GroupBy []string` (split each period by these fields, sent comma-joined; the API returns 400 for a field it can't group by), and `Rolling` (add rolling averages, which the API skips when `GroupBy` is set). `ListMetricsOptions` embeds `MetricsOptions`.

### `GetNAICSMetrics(ctx, code string, months int, periodGrouping string, *MetricsOptions) (*MetricsResponse, error)`

`GET /api/naics/{code}/metrics/{months}/{periodGrouping}/`. The three metrics routes return one `*MetricsResponse`: `Count`, `Description`, `Warning` when the API skipped an option, the owner in `NAICSCode`, `PSCCode` (both `*CodeDescription`), or `Recipient` (`*AwardRecipient`), and one `MetricsPeriod` per period in `Results` (`Year`, `Month` or `Quarter`, `Agency` or `Department` when `GroupBy` names it, `AwardsObligated`, `AwardsCount`, the entity route's `SubawardsObligated` and `SubawardsCount`, and `RollingAvg` when `Rolling` is set).

### `GetPSCMetrics(ctx, code string, months int, periodGrouping string, *MetricsOptions) (*MetricsResponse, error)`

`GET /api/psc/{code}/metrics/{months}/{periodGrouping}/`.

### `GetEntityMetrics(ctx, uei string, months int, periodGrouping string, *MetricsOptions) (*MetricsResponse, error)`

`GET /api/entities/{uei}/metrics/{months}/{periodGrouping}/`.

### `ListMetrics(ctx, ListMetricsOptions) (*MetricsResponse, error)`

Convenience dispatcher that routes to one of the three above based on `opts.OwnerType` (`tango.MetricsOwnerNAICS` / `MetricsOwnerPSC` / `MetricsOwnerEntity`).

```go
m, err := client.ListMetrics(ctx, tango.ListMetricsOptions{
    OwnerType:      tango.MetricsOwnerNAICS,
    OwnerID:        "541511",
    Months:         12,
    PeriodGrouping: "month",
})
```

Empty `OwnerID`, non-positive `Months`, empty `PeriodGrouping`, or unknown `OwnerType` all return `*ValidationError` client-side.

---

## Lookups

### `ListNAICS(ctx, *ListNAICSOptions) (*PaginatedResponse[NAICSRecord], error)`

`GET /api/naics/`. Filters: `Search`, `RevenueLimit[Gte/Lte]`, `EmployeeLimit[Gte/Lte]`.

### `GetNAICS(ctx, code string, *GetEntityOptions) (*NAICSRecord, error)`

`GET /api/naics/{code}/`.

### `ListPSC(ctx, *ListPSCOptions) (*PaginatedResponse[PSCRecord], error)`

`GET /api/psc/`. `HasAwards *bool`: true keeps only codes with contract award history.

### `GetPSC(ctx, code string, *GetEntityOptions) (*PSCRecord, error)`

`GET /api/psc/{code}/`.

### `ListMasSins(ctx, *ListMasSinsOptions) (*PaginatedResponse[MasSinRecord], error)`

`GET /api/mas_sins/`. MAS (Multiple Award Schedule) Special Item Numbers.

### `GetMasSin(ctx, sin string, *GetEntityOptions) (*MasSinRecord, error)`

`GET /api/mas_sins/{sin}/`.

### `ListAssistanceListings(ctx, *ListOptions) (*PaginatedResponse[AssistanceListingRecord], error)`

`GET /api/assistance_listings/`. The CFDA (Catalog of Federal Domestic Assistance) program catalog.

### `GetAssistanceListing(ctx, number string, *GetEntityOptions) (*AssistanceListingRecord, error)`

`GET /api/assistance_listings/{number}/`. Number is the CFDA number (e.g. `"10.001"`).

---

## Resolve and Validate

### `Resolve(ctx, ResolveInput) (*ResolveResult, error)`

`POST /api/resolve/`. Fuzzy-match a free-text name to ranked entity or organization candidates.

```go
result, err := client.Resolve(ctx, tango.ResolveInput{
    Name:       "Lockheed Martin",
    TargetType: tango.ResolveEntity,    // or tango.ResolveOrganization
    State:      "MD",                    // optional disambiguator
})
for _, c := range result.Candidates {
    fmt.Println(c.Identifier, c.DisplayName, c.MatchTier)
}
```

> **Typed return.** `*ResolveResult` (with `Count int`, `Candidates []ResolveCandidate`). Each candidate has `Identifier`, `DisplayName`, `MatchTier` (Pro+ only — Free responses omit this), and `Extra map[string]any` for forward-compatible fields.

Required fields: `Name`, `TargetType` (`"entity"` | `"organization"`). Both validated client-side.

### `Validate(ctx, ValidateInput) (*ValidateResult, error)`

`POST /api/validate/`. Validate the format of an identifier.

```go
result, err := client.Validate(ctx, tango.ValidateInput{
    Type:  tango.ValidateUEI,           // or ValidatePIID / ValidateSolicitation
    Value: "ABCDEF123456",
})
fmt.Println(result.Result)              // "valid" | "invalid" | "low_confidence"
```

`Value` is required client-side. `Result.Result` is `valid`, `not_valid`, or `low_confidence`; for a PIID that fails, `Result.Errors` lists each problem as a string.

---

## Webhooks

See [`WEBHOOKS.md`](WEBHOOKS.md) for the full guide. Quick reference:

### Endpoints

| Method | Endpoint |
| ------ | -------- |
| `ListWebhookEventTypes(ctx)` → `*WebhookEventTypesResponse` | `GET /api/webhooks/event-types/` |
| `ListWebhookEndpoints(ctx, *PageOptions)` → `*PaginatedResponse[WebhookEndpoint]` | `GET /api/webhooks/endpoints/` |
| `GetWebhookEndpoint(ctx, id)` → `*WebhookEndpoint` | `GET /api/webhooks/endpoints/{id}/` |
| `CreateWebhookEndpoint(ctx, WebhookEndpointCreateInput)` → `*WebhookEndpoint` | `POST /api/webhooks/endpoints/` |
| `UpdateWebhookEndpoint(ctx, id, WebhookEndpointUpdateInput)` → `*WebhookEndpoint` | `PATCH /api/webhooks/endpoints/{id}/` |
| `DeleteWebhookEndpoint(ctx, id) error` | `DELETE /api/webhooks/endpoints/{id}/` |
| `RotateWebhookEndpointSecret(ctx, id, WebhookEndpointRotateSecretInput)` → `*WebhookEndpoint` | `POST /api/webhooks/endpoints/{id}/rotate-secret/` |
| `TestWebhookEndpoint(ctx, endpointID)` → `*WebhookTestDeliveryResult` | `POST /api/webhooks/endpoints/test-delivery/` |
| `GetWebhookSamplePayload(ctx, eventType)` → `*WebhookSamplePayloadResponse` | `GET /api/webhooks/endpoints/sample-payload/?event_type={eventType}` |

`CreateWebhookEndpoint` validates `Name` + `CallbackURL` client-side (both required; `Name` is unique per user server-side).

`WebhookEndpoint.Secret` is set only on the endpoint `CreateWebhookEndpoint` and `RotateWebhookEndpointSecret` return; list, get, and update leave it nil. `PreviousSecretExpiresAt` is when a rotated-out secret stops signing. `RotateWebhookEndpointSecret` takes `OverlapHours` (0–168, server default 24; `0` retires the old secret at once). Both create and rotate return `*APIError` with status 503 and code `signing_secret_unavailable` when the server can't store a secret.

### Alerts

| Method | Endpoint |
| ------ | -------- |
| `ListWebhookAlerts(ctx, *ListWebhookAlertsOptions)` → `*PaginatedResponse[WebhookAlert]` | `GET /api/webhooks/alerts/` (pages with `Page` and `PageSize`, sent as `page_size`) |
| `GetWebhookAlert(ctx, id)` → `*WebhookAlert` | `GET /api/webhooks/alerts/{id}/` |
| `CreateWebhookAlert(ctx, WebhookAlertCreateInput)` → `*WebhookAlert` | `POST /api/webhooks/alerts/` |
| `UpdateWebhookAlert(ctx, id, WebhookAlertUpdateInput)` → `*WebhookAlert` | `PATCH /api/webhooks/alerts/{id}/` |
| `DeleteWebhookAlert(ctx, id) error` | `DELETE /api/webhooks/alerts/{id}/` |

`CreateWebhookAlert` validates `Name`, `QueryType`, non-empty `Filters` client-side. **`QueryType` is singular** (`"contract"`, not `"contracts"`).

---

## Meta

### `GetVersion(ctx) (*APIVersion, error)`

`GET /api/version/`. Returns the API's contract `Version` (such as `"5.20.0"`) and the `Date` of the running build, in HTTP date form.

### `ListAPIKeys(ctx) ([]APIKey, error)`

`GET /api/api-keys/`. Returns the authenticated user's API keys. The route doesn't paginate: it returns every key as a bare array, decoded into `APIKey` (`Name`, `Key`, `Created *time.Time`, `IsActive`, plus `Extra`).

---

## Client lifecycle and observability

These aren't resource methods but are part of the public surface — useful when wiring up logging, metrics, or per-environment configuration. See [`CLIENT.md`](CLIENT.md) for full details.

| Method | Returns | Purpose |
| ------ | ------- | ------- |
| `Client.BaseURL()` | `string` | The resolved base URL the client is hitting. |
| `Client.RateLimitInfo()` | `*RateLimitInfo` | Snapshot of the rate-limit headers from the most recent response. `nil` before any request. |
| `Client.LastResponseHeaders()` | `http.Header` | Headers from the most recent response (X-Request-Id, etc.). `nil` before any request. |

---

## Notes on conventions

- **`context.Context` is always first.** Even for methods that have no other knobs (`GetVersion`, `ListAPIKeys`), `ctx` is the first arg.
- **Options structs are pointers.** Passing `nil` is valid for any `*Xxx` opts argument and means "use SDK / server defaults". The SDK never panics on a nil opts.
- **Required path segments are validated client-side.** Empty `uei`, `key`, `code`, `id`, etc. return `*ValidationError` with `StatusCode: 0` before any network call.
- **Dates and datetimes are parsed.** A date field is a `*tango.Date`, a calendar date at midnight UTC: it reads `YYYY-MM-DD` and the compact `YYYYMMDD` some sources send, `String()` gives `YYYY-MM-DD`, `Time()` the `time.Time`, and `json.Marshal` writes `YYYY-MM-DD`. A datetime field is a `*time.Time`, read from ISO 8601; a value the API sends without an offset is UTC, and `json.Marshal` writes RFC 3339. A value that doesn't parse lands in the model's `Extra` instead of the field. Filter options that take a date are still strings in the API's `YYYY-MM-DD` form.
- **Every result is a typed model.** A model decodes field by field, reading each form the API sends a value in (a code sent as a number, a count or amount sent as a string, a flag sent as `"Y"` or `"N"`), so a value that fits none of its field's forms lands in `Extra` instead of failing the call.
- **The full method count is about 220.** This page lists every one, the iterators in one table under [Request defaults and iterators](#request-defaults-and-iterators). If you find a sibling-SDK method that isn't here, file an issue.
