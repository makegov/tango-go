<!-- markdownlint-disable MD024 MD013 -->
# Changelog

All notable changes to `github.com/makegov/tango-go` will be documented in this file.

This project follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [3.3.1] - 2026-12-30

### Fixed

- **An id or code that contains `/`, or is `.` or `..`, is refused before a request goes out**: a method that puts one in the path now returns a `*ValidationError`. No id the API accepts contains a slash.

## [3.3.0] - 2026-12-29

### Added

- **`ListDibbsRfqsOptions.ApprovedSourceCAGECode`, `ApprovedPartNumber`, `ReferenceCAGECode`, and `PriorAwardeeCAGECode`**, sent as `approved_source_cage_code`, `approved_part_number`, `reference_cage_code`, and `prior_awardee_cage_code` (`|`-joined); below the Small plan the API returns 403 `tier_required`.

### Changed

- **The DIBBS RFQ solicitation-document expand models say what each holds and that it needs a Small plan or above**, and `DibbsRfqText`, `ListDibbsRfqs`, `GetDibbsRfq`, and the API reference say `ExtractedText` comes only from `GetDibbsRfq`: `ListDibbsRfqs` returns 400 for `text(extracted_text)`.

### Internal / Infra

- **The pinned OR-filter classification lists the four new DIBBS RFQ filters as `|`-joined.**

## [3.2.0] - 2026-12-23

### Added

- **`DeadlineSuspect`, `DeadlineSuspectReason`, `NAICSSource`, and `ResponseTimezone` on `OpportunityRecord` and `NoticeRecord`**, typed from the Tango API 5.29.0 filter/shape contract.
- **`ContainsCUI` on `EbuyRequestRecord`, and `CUIMarking` and `CUIStatus` on `EbuyRequestAttachment`**, the eBuy CUI screening fields.
- **`ApprovedSources`, `Details`, `ProcurementHistory`, `ReferenceDrawings`, and `Text` on `DibbsRfqRecord`**, with their models `DibbsRfqApprovedSource`, `DibbsRfqDetails`, `DibbsRfqProcurementHistory`, `DibbsRfqReferenceDrawing`, and `DibbsRfqText`; a single-object expand (`details`, `text`) is a pointer and a list expand a slice.
- **`Name` and `ProgramAcronym` on `ContractVehicle`**, the `vehicle` expand of a contract.

### Changed

- **The eBuy default shapes request `contains_cui`, and `GetEbuyRequest`'s also requests each attachment's `cui_status` and `cui_marking`**, so a call with no shape fills the new CUI fields; the list preset again matches the API's own default shape.
- **The IT Dashboard default shapes request `organization(*)`**, so `ItDashboardInvestmentRecord.Organization` is filled on a call with no shape; both presets now match the API's own default list and detail shapes.

### Internal / Infra

- **The model generator's pinned contract is the Tango API 5.29.0 filter/shape contract**, which publishes response types. Every field already typed keeps its Go type; four fields prod has not sent a value for yet take their `unobserved.json` type.

## [3.1.0] - 2026-12-23

### Added

- **`Active`, `Listed`, `DelistedOn`, and `CurrentOptionPeriodEndDate` on `GsaElibraryContractRecord` and `IDVGsaElibrary`** (Tango API 5.27.0), also in `ShapeGsaElibraryContractsMinimal`. A contract is active while GSA lists it and its current option period has not ended.
- **`Active` and `Delisted` filters on `ListGsaElibraryContractsOptions`**, as `*bool` so false is a real filter value.

### Changed

- **`ListGsaElibraryContracts` returns only active contracts by default** (Tango API 5.27.0); setting `Active` or `Delisted` replaces that default. `GetGsaElibraryContract` and the `gsa_elibrary` expand are not filtered.
- **The README banner reads `Current version — vX.Y.Z.`** instead of `In development`, now that the module follows semantic versioning at v3; the release tool reads the new wording.

### Internal / Infra

- **The model generator reads the response types the API contract now publishes**, falling back to observed responses and `unobserved.json` where a type is `unknown` or absent; regenerating against the pinned contract changes no model. `docs/ARCHITECTURE.md` maps each contract type to Go.
- **The model generator's `unobserved.json` entries are just each field's class or JSON type**, and the generator no longer expects anything after it. `contract.json` and `or-filters.json` record the API commit they came from. Regeneration changes no model.

## [3.0.0] - 2026-12-16

### Added

- **`webhooks.VerifyTimestamped`** checks an `X-Tango-Webhook-Signature` value in constant time, accepting a match on any `v1`; `WithTolerance`, `WithClock`, and `WithAdditionalSecrets` (the old secret during a rotation) configure it and the receivers.
- **`webhooks.GenerateTimestamped`, `ParseTimestamped`, and `TimestampedDigest`**, plus the `TimestampedSignatureHeader`, `LegacySignatureHeader`, and `DefaultTolerance` constants. A zero or negative `WithTolerance` returns `ErrInvalidTolerance`, and `Middleware` panics on it.
- **`RotateWebhookEndpointSecret`** over `POST /api/webhooks/endpoints/{id}/rotate-secret/` issues a new signing secret, returned in `Secret`, and keeps the old one signing for `WebhookEndpointRotateSecretInput.OverlapHours` (0–168, server default 24).
- **`WebhookEndpoint.PreviousSecretExpiresAt`**, when a rotated-out secret stops signing, and **`WebhookSamplePayloadResponse.LegacySignatureHeader`**.

### Changed

- **`WebhookEndpoint.Secret` is nil on list, get, and update**: Tango API 5.22.0 returns the secret only from create and rotate.

### Breaking

- **The module path is now `github.com/makegov/tango-go/v3`**, as Go requires of a v2+ module; versions 1.x and 2.x were skipped to align the Go, Node, and Python SDKs at 3.0.0. Importers change `github.com/makegov/tango-go` (and `github.com/makegov/tango-go/webhooks`) to `github.com/makegov/tango-go/v3` (and `.../v3/webhooks`), then run `go get github.com/makegov/tango-go/v3`.
- **`webhooks.VerifyRequest` and `webhooks.Middleware` verify the timestamped `X-Tango-Webhook-Signature`** (Tango API 5.22.0), rejecting a `t` more than 300 seconds off, and check the deprecated `X-Tango-Signature` only with `webhooks.WithLegacyFallback()`. Existing calls compile unchanged (see `docs/WEBHOOKS.md#migrating-from-x-tango-signature`).
- **Verification failures are specific errors:** `ErrMissingSignature`, `ErrMalformedSignature`, `ErrTimestampOutOfTolerance`, and `ErrNoMatchingSignature`, each matching `ErrInvalidSignature` under `errors.Is`; a caller comparing with `== webhooks.ErrInvalidSignature` must switch to `errors.Is`.

### Deprecated

- **`webhooks.Generate`, `Verify`, `Parse`, and `SignatureHeader`**, which cover the body-only `X-Tango-Signature` header: it carries no timestamp, so a captured delivery verifies forever, and it is signed with the current secret only during a rotation. Tango stops sending the header in API v6.1.0 (January 2027).

## [0.5.0] - 2026-12-11

### Added

- **eBuy rows on the opportunities list:** `EbuyOpportunity` and `OpportunityRecord.AsEbuyOpportunity()` decode an opportunities-list row whose `domain` is `"ebuy"` into a typed struct with the eBuy listing's fixed fields (`RequestID`, `RequestType`, `Title`, `Description`, `SetAsideType`, `ContractType`, `AwardMethod`, `ReferenceNumber`, `BuyerName`, `BuyerDepartment`, `BuyerAgency`, and the `*time.Time` `PostedAt` and `ClosesAt`, every one nullable), keeping unrecognized keys and a datetime that doesn't parse in `Extra`; any other row reports `ok == false`. When `domain` includes `ebuy` the API does not apply `shape` to any row, so a combined `sam,ebuy` listing's SAM rows carry `domain: "sam"` and every field the API sent.
- **Financial-assistance awards** (Tango API 5.12.0): USAspending grants, loans, direct payments and other assistance, over `/api/assistance/grants/`, `/api/assistance/loans/`, `/api/assistance/direct_payments/` and `/api/assistance/other/`. Each group gets a `List…` / `Iterate…` / `Get…` trio plus its two sub-routes: `ListAssistanceGrants`, `IterateAssistanceGrants`, `GetAssistanceGrant`, `ListAssistanceGrantTransactions` and `ListAssistanceGrantListings`, and the same for `Loan(s)`, `DirectPayment(s)` and `Other`.

  The four lists share `ListAssistanceAwardsOptions`, which names every filter the API takes: the award filters assistance shares with contracts (`Key`, `UEI`, `Recipient`, `AwardingAgency`, `FundingAgency`, the award-date, fiscal-year and period-of-performance ranges, `ObligatedGte` / `ObligatedLte`, `Search`, `Ordering`) plus `FAIN`, `URI`, `CFDANumber`, `AssistanceType`, `RecordType`, `BusinessFundsIndicator`, `DisasterEmergencyFundCode`, `FundingOpportunityNumber`, `PopState`, `PopCountry` and `PopZip`. The lists page by cursor only. Grant awards are not the grant opportunities `ListGrants` serves.

  `Get…` returns a typed `*AssistanceAwardRecord` whose fields are the default shape, with nested `AssistanceTypeRef`, `AssistanceListingRef`, `AwardOffice`, `AssistanceRecipient`, `AssistancePlaceOfPerformance` and `AssistancePeriodOfPerformance`; anything a shape adds lands in `Extra`. A shape naming the bare `assistance_type` leaf, which the API returns as a code string rather than an object, fills `AssistanceType.Code`. A retired key resolves to the award that now carries it.

  The sub-routes return typed rows (`AssistanceTransaction`, `AssistanceAwardListing`) and take `PageOptions` (`Page`, `Limit`) rather than `ListOptions`, because they reject a shape or filter with a 400.
- **Typed models for every shaped resource:** 35 new models, from `ContractRecord` to `AssistanceListingRecord`, each typing every field and expand its resource's prod shape contract allows as optional fields, with nested expands as shared structs, and a leaf whose payload has fixed keys, such as an exclusion's addresses or an entity's federal obligations, typed as its own struct (see `docs/API_REFERENCE.md`). A field is typed by what it holds rather than by the JSON type one route happens to send, from the types prod sent across every route that returns the model (`internal/gen/models/observed-types.json`, the record all four SDKs share): a code or identifier is a `*string`, including `naics_code`, `naics.code`, `dod_transaction_number`, an opportunity's `department_id`, and IT Dashboard's agency, bureau, and detail codes, which the API sends as integers; an amount, ratio, or fee range is a `*float64`, including `award_amount`, `price_evaluation_percent_difference`, the grant funding ceiling, floor, and total, NAICS `revenue_limit`, and the IDV fee range; a count or index is an `*int`, including a notice history entry's `index`; an FPDS choice code that any award model sends as a `{code, description}` object is a `*CodeDescription` on every award model, so an IDV's `cost_or_pricing_data`, a vehicle's `set_aside` and `who_can_use`, an OTIDV's `idv_type`, and the stored transaction's `undefinitized_action` read their bare code into `Code`, the same type as on `ContractRecord`; and a Y/N indicator is a `*bool`, reading `"Y"` and `"N"` as the API sends them: `government_furnished_property`, `local_area_set_aside`, and `simplified_procedures_for_certain_commercial_items` on contracts, IDVs, vehicle awardees, and a vehicle's competition details, a contract's `purchase_card_as_payment_method`, an OTA's or OTIDV's `consortia`, and a DIBBS RFQ's `set_aside`. A NAICS expand is a `CodeDescription`, like a PSC.
- **Models keep what they don't name:** a key outside the model, a `Flat` response's dotted keys, and any value that fits none of its field's forms land in the model's `Extra` instead of failing the call, and `json.Marshal` on a model writes those keys back out beside its typed fields, a typed field winning when both name a key, and keeps an empty list or map the response sent (see `docs/ARCHITECTURE.md`).
- **Models read every form the API sends for a value.** The API passes many values through as its sources carry them, so one field can arrive as more than one JSON type; a code or identifier field takes a JSON number as its decimal text (`541512` reads `"541512"`), a count takes a digit string, an amount takes a decimal string such as `"0.00"`, and a flag takes `"Y"`, `"N"`, `"true"`, or `"false"` in any case. (see `docs/ARCHITECTURE.md`).
- **Dates and datetimes are parsed.** Every model's date field is a `*Date`, a new type holding a calendar date at midnight UTC, with `String()` (`YYYY-MM-DD`) and `Time()` (the `time.Time`); it reads `YYYY-MM-DD` and the compact `YYYYMMDD` some sources send, and `json.Marshal` writes `YYYY-MM-DD`. Every datetime field is a `*time.Time`, read from ISO 8601 with its offset as `Z`, `+HH:MM`, `+HHMM`, or `+HH` (a notice history entry's `posted_date` sends `+00`), or with none, which is UTC, and written as RFC 3339. A date or datetime that doesn't parse lands in the model's `Extra` rather than reading as nil.
- **`WebhookEndpoint.DisabledReason` and `DisabledAt`,** which say why and when an endpoint stopped receiving deliveries (`admin_disabled`, `auto_sustained_failures`, or `maintenance_freeze`), and **`WebhookSampleDelivery.DeliveryID`**; the API already sent all three, and they sat in `Extra`.
- **`AwardTransaction` types the whole stored transaction** the bare `transactions` leaf returns, on an award or inside an IDV's `awards` (Tango API 5.20.1 fills an IDV's child-award transactions, which were always null): beside the expand's five fields it adds `TransactionNumber`, `LastModifiedDate`, the created, approved, and closed by-and-date fields, `Status`, the completion and last-order dates, the option and order values, `NonGovernmentalDollars`, the undefinitized-action, contingency, and domestic-or-foreign codes as `*CodeDescription`, and `PurchaseCardAsPaymentMethod` and `ClosedStatus` as `*bool`.
- **Subgrants:** `ListSubgrants`, `GetSubgrant`, `ListAssistance{Grant,Loan,DirectPayment,Other}Subgrants`, and `ListEntitySubgrants`, each list with an iterator, take `ListSubgrantsOptions`, default to the new `ShapeSubgrantsMinimal`, and return `SubgrantRecord`.
- **40 iterators** beside the paged lists that had none, among them agencies, the agency and entity award sub-lists, the entity and IDV labor categories (`IterateEntityLcats`, `IterateIDVLcats`), assistance transactions and listings, budget quarters and recipients, contract and IDV transactions, the reference lists, SLED revisions, and both webhook lists (see `docs/API_REFERENCE.md`).
- **`APIError.Detail`, `Code`, and `Issues`**, read from every error response: `Detail` is the body's `detail`, else its `error`, which most of today's 4xx bodies send; `Issues` come only with a shape error today (see `docs/CLIENT.md#error-model`).
- **`Joiner` on `ListOptions` and `GetEntityOptions`**, so every shaped route takes it; it goes with `Flat`, and a `Joiner` without `Flat` returns `*ValidationError`.
- **`Exact`** on `ListContractsOptions`, `ListIDVsOptions`, `ListAssistanceAwardsOptions`, `ListNoticesOptions`, and `ListOpportunitiesOptions` asks the API for an exact `Count` instead of its estimate past 1,000 matches.
- **Budget account filters:** a typed exact-match filter for each of the 26 dollar and ratio metrics, plus `AgencyCodeIn`, `BEACategoryIn`, `BureauNameIn`, `FederalAccountSymbolIn`, `FiscalYearIn`, and `SubfunctionCodeIn` (sent comma-joined) and `BureauNameContains`.
- **`ServerDefaultShape` on `ListOptions` and `GetEntityOptions`**, which sends no shape, so the API applies its own default for the route; setting it with `Shape` returns `*ValidationError`.
- **`WithDefaultShapeMode(mode DefaultShapeMode) Option`** picks what a shaped list, get, or iterator sends when the caller leaves `Shape` empty: `DefaultShapeModeMinimal`, the default, sends the route's `Shape*` preset, and `DefaultShapeModeAPIDefault` sends no shape, so the API applies its own default (the request this SDK sent before presets became the default). A call's own `Shape` or `ServerDefaultShape` always wins over the mode, and any other mode value makes every request return `*ValidationError` (see `docs/SHAPES.md`).
- **Shape presets** `ShapeAssistanceAwardsMinimal`, `ShapeDibbsAwardsMinimal`, `ShapeDibbsRfpsMinimal`, `ShapeDibbsRfqsMinimal`, `ShapeExclusionsMinimal`, `ShapeSbirSolicitationsMinimal`, `ShapeSbirTopicsMinimal`, and `ShapeEbuyRequestsComprehensive`, matching tango-python.
- **Opportunities `Domain` filter:** `ListOpportunitiesOptions` gains `Domain`, sent as `domain`, which picks which listing to search. The API defaults to `"sam"` and returns `*ValidationError` (HTTP 400) for a value it doesn't accept. Empty by default, so existing calls send the same request.
- **`PaginatedResponse.UpstreamWarnings`:** the parts of a combined listing the API couldn't include in this page, such as `ebuy: unavailable`; nil when the response sends none. `Count` handling is unchanged.

- **Award announcements** (Tango API 5.14.0): `ListAwardAnnouncements` / `IterateAwardAnnouncements` / `GetAwardAnnouncement` over `/api/news/award_announcements/`, with `ListAwardAnnouncementsOptions` naming all twenty of the API's filters, the `ShapeAwardAnnouncementsMinimal` / `ShapeAwardAnnouncementsComprehensive` presets, and the `AwardAnnouncementSourceOfficialRelease` / `AwardAnnouncementSourceMakeGovGenerated` constants. The resource is available at every tier.

  Every row names its `source`. `official_release` rows are the Department of War's daily contracts release, with the text as published. `makegov_generated` rows are written by MakeGov from FPDS data with a language model and are not government text.

  `GetAwardAnnouncement` takes the announcement's `uuid`, and its default shape carries `text` and the `awardees` and `organization` expands. `text` is left out of the list default, since it can run past 16,000 characters. Announcements DoD later withdrew are hidden from lists unless `IncludeWithdrawn` is true, and stay retrievable by `uuid`. `Ordering: "rank"` requires a non-empty `Search`, matching the API. Alerts use query type `award_announcement` and deliver `alerts.award_announcement.match`.

### Changed

- **Breaking: shaped methods return typed models instead of `Record`.** Every shaped list, iterator, and get returns its model (`*PaginatedResponse[ContractRecord]`, `*ContractRecord`, and so on), so code that read `row["piid"]` reads `*row.PIID`.
- **Breaking: `ProtestRecord`'s 22 scalar fields are pointers,** 18 of them `*string` and its four dates `*Date`, so a field the shape left out or the API sent as null is nil rather than `""`, and `NaicsCode` is `NAICSCode`.
- **Breaking: `AgencyRecord.Department` is a `*DepartmentRecord`, and `ProtestRecord`'s expands are typed:** `Organization` is an `*AwardOffice`, `Dockets` and `Decisions` are `[]ProtestDocket` and `[]ProtestDecision`, and `ResolvedAgency` and `ResolvedProtester` are structs, not maps.
- **`AssistanceAwardRecord` and `DepartmentRecord` type every field their shape allows,** so `summary`, `listings`, `transactions`, `obligations_by_fiscal_year`, and the other non-default fields decode into named fields rather than `Extra`.
- **Behavior change: default shape.** A shaped list or detail call with no `Shape` now sends its route's `Shape*` preset, matching tango-python, so it returns the preset's fields instead of the API's wider default; set `ServerDefaultShape` for the old request (see `docs/SHAPES.md`).
- **Behavior change: default page size.** A list with no `Limit` now sends 25, or 100 on the transaction routes and 10 on the assistance award listings, where the API's own default was 10 on cached lists and 1,000 on reference lists; `ListWebhookAlerts` still sends none.
- **Behavior change: retries.** Only `GET` and `HEAD` requests are retried, so a write never runs twice, and a 429 is retried only when the server's wait is 10 seconds or less; a 5xx's `Retry-After` is now honored too.
- **Behavior change: `RateLimitError.RetryAfter`** is the server's full wait (`wait_in_seconds`, else `Retry-After`), so a daily-limit 429 reports hours instead of 10 seconds and comes back at once instead of being retried three times.
- **Behavior change: paging params.** Each list sends only the paging param its route reads, `Page` on page-numbered routes and `Cursor` on cursor routes, and returns `*ValidationError` for the other one instead of dropping it; `ListAgencies` no longer caps `Limit` at 100.
- **Breaking: `GetAgency`, `GetAssistanceListing`, `GetBusinessType`, `GetMasSin`, `GetNAICS`, `GetOrganization`, and `GetPSC` take `*GetEntityOptions`**, since their routes are shaped; pass `nil` for the old request.
- **Breaking: `GetNAICSMetrics`, `GetPSCMetrics`, and `GetEntityMetrics` take `*MetricsOptions`** (`FiscalYear`, `GroupBy`, `Rolling`), and `ListMetricsOptions` embeds `MetricsOptions`; pass `nil` for the old request.
- **Breaking: `GetVehicle` takes `*GetVehicleOptions` and `ListVehicleAwardees` `*ListVehicleAwardeesOptions`**, each adding `Search`, **and `ListVehicleOrders` takes `*ListVehicleOrdersOptions`**, adding `Ordering`; each embeds the options type it replaces.
- `ShapeBudgetAccountsMinimal` now equals the API's default shape, adding 19 fields, and `ShapeContractAppealsComprehensive` drops `decision_date_raw`, `document_id`, and `listing_url` to match the API's detail default.
- **Breaking: `Extra` refuses a bare list, a map, `nil`, and the `page`, `cursor`, and `limit` keys** with `*ValidationError`; wrap a list in `Pipe`, `Comma`, or `Repeated`, which send `a|b`, `a,b`, or one key per item, and page through the typed options.
- **Breaking: a filter the API reads as a list takes `[]string`,** sent `|`-joined where the API ORs it and `,`-joined for every `Ordering` and opportunities `Domain`, so `UEI: "X"` becomes `UEI: []string{"X"}` (see `docs/API_REFERENCE.md`).
- **Breaking: `GetOffice` and `GetDepartment` take `*GetEntityOptions`, and `ListAgenciesOptions` embeds `ListOptions`,** since all three routes shape their responses; pass `nil` for the old request, and set `Page` and `Limit` through `ListOptions`.

### Breaking

- **`ProtestRecord`'s `FiledDate`, `PostedDate`, `DecisionDate`, and `DueDate` are `*Date`, `ContractAppealRecord.DecisionDate` is a `*Date`, and `ContractAppealRecord.FirstListedAt` is a `*time.Time`,** parsed rather than the strings the API sends; read a date's text with `String()`.
- **The webhook models' timestamps are `*time.Time`:** `WebhookEndpoint.CreatedAt` and `UpdatedAt`, `WebhookAlert.CreatedAt` and `LastCheckedAt`, and `WebhookSampleDelivery.Timestamp`, read from ISO 8601, a value the API sends without an offset being UTC.
- **`DepartmentRecord.Code` is a `*string`,** like every code. The API sends a department's code as an integer (`97`), which now reads as `"97"`; `CGAC` keeps the zero-padded form.
- **The fixed-schema routes return typed rows instead of `Record`,** each decoded like the shaped models, so a value the route sends in another form reads into its field and an unknown key lands in `Extra`:
  - `ListContractTransactions`, `ListIDVTransactions`, and their iterators return `AwardTransaction`, the model of an award's `transactions` expand, whose `ActionType` is a `*CodeDescription`: the routes send the code and description, the expand the code alone, which lands in `Code`.
  - `GetBudgetAccountQuarters` returns `BudgetAccountQuarter` rows and `GetBudgetAccountRecipients` `BudgetAccountRecipient` rows, each on a `*BudgetAccountPage` that also carries the account-year the API sends beside the rows (`FederalAccountSymbol`, `FiscalYear`), and `GetEntityBudgetFlows` returns `EntityBudgetFlow` rows on an `*EntityBudgetFlowsPage` carrying `UEI` and `FiscalYear`; each budget flow's contracts are `[]BudgetFlowContract`, the minimal contract the routes send (`Key`, `PIID`, `AwardDate`, `NAICSCode`, `PSCCode`, `Obligated`, and a `PeriodOfPerformance` with its start, current end, and ultimate completion dates) rather than a whole `ContractRecord`, and the iterators yield the rows as before.
  - `GetNAICSMetrics`, `GetPSCMetrics`, `GetEntityMetrics`, and `ListMetrics` return `*MetricsResponse`, its periods as `[]MetricsPeriod`.
  - `GetVersion` returns `*APIVersion`, `GetSledCoverage` `*SledCoverage`, and `ListSledOpportunityRevisions` and its iterator `SledOpportunityRevision`, the model of the `revisions` expand.
  - A SLED coverage row's `ByStatus` is a `*SledStatusCounts` with `Open`, `Closed`, `Awarded`, `Cancelled`, and `Unknown`, the five statuses the API always sends, rather than a map keyed by status.
  - A SLED revision's `Changes` is a `*SledRevisionChanges` with one field per field that can move: a short text field's `From` and `To` are `*string`, the description's are `*SledRevisionText` (`Text`, plus the full `Length` when the API cut a value over 500 characters), `DueDate` and `PostedDate` have `*time.Time` sides, `CategoryCodes` has the sorted codes before and after, and `Files` lists the paths `Added`, `Removed`, and `Replaced`.
- **`Record` is gone,** since no method returns a `map[string]any` any more.
- **`WebhookTestDeliveryResult.ResponseBody` is gone.** The API never returns the endpoint's reply from a test delivery, so the field was always nil; read `StatusCode` and `Message`, and your endpoint's own logs for the body.

### Removed

- **Breaking: `BudgetSourceAnomalies`, `BudgetDataThroughPeriod`, and `ObligationsByFiscalYear`,** which read a raw `Record` no shaped method returns now; read `BudgetAccountRecord.SourceAnomalies`, `BudgetAccountRecord.DataThroughPeriod`, and each award model's `ObligationsByFiscalYear` field instead.
- **Breaking: `ListNoticesOptions.NoticeID`, `Department`, and `Office`.** `/api/notices/` has no such filters, so the API ignored them and returned unfiltered results. Use `Agency` to filter by organization and `GetNotice` to fetch one notice.
- **Breaking: `ShapeSledRevisionsMinimal`,** since `ListSledOpportunityRevisions` isn't a shaped route.
- **Breaking: `WebhookEndpointCreateInput.EventTypes` and `WebhookEndpointUpdateInput.EventTypes`,** which the API drops.
- **Breaking: `AgencyRecord.AgencyID`,** which was never populated, since the API's agency payload has no `agency_id`; use `Code`.

### Fixed

- **`json.Marshal` dropped `Extra` on `APIKey`, `EbuyAccess`, `EbuyOpportunity`, and the webhook models;** they now write it back out like the shaped models, and the webhook models and `APIKey` keep a mistyped value in `Extra` instead of failing the decode.
- **Iterators start at the caller's `Page` or `Cursor`.** Every iterator fetched the first page, so resuming from a saved cursor or page started over; the first fetch now uses the one the options set.
- **Breaking: `ListAPIKeys` failed on every call.** The API returns a bare array, which the SDK decoded into a map; it now returns `[]APIKey` (`Name`, `Key`, `Created` as a `*time.Time`, `IsActive`).
- **Breaking: `Validate` failed on a PIID with errors.** `ValidateResult.Errors` is now `[]string`, as the API sends it, and `Result` is documented as `valid`, `not_valid`, or `low_confidence`.
- **Breaking: the transaction routes take `PageOptions`** (`Page`, `Limit`) instead of `ListOptions`, whose `Shape` the API rejects there with a 400.
- **Breaking: `AgencyContractsOptions`, `EntitySubresourceOptions`, `ListOTAsOptions`, `ListOTIDVsOptions`, `ListOTIDVAwardsOptions`, and `ListVehiclesOptions` drop their own `Joiner`**, which silently won over `ListOptions.Joiner`; set `ListOptions.Joiner` instead.
- **Breaking: `BudgetAccountQuartersOptions`, `BudgetAccountRecipientsOptions`, and `EntityBudgetFlowsOptions` embed `PageOptions`**, so a literal sets `PageOptions: tango.PageOptions{Page: 2, Limit: 50}` instead of `Page` and `Limit` directly.
- **Breaking: `ListSledOpportunityRevisionsOptions` embeds `PageOptions`** (`Page`, `Limit`) instead of `ListOptions`, so it no longer sends the cursor, shape, flat, and flat_lists the route ignores.
- **Breaking: `ListWebhookEndpoints` takes `PageOptions` (`Page`, `Limit`) and `ListWebhookAlerts` takes `ListWebhookAlertsOptions` (`Page`, `PageSize`, sent as `page_size`)**, so neither sends the cursor or shaping params its route ignores.
- **Breaking: `ListIDVAwards` takes `ListContractsOptions`.** It took `ListIDVsOptions`, so it sent IDV-only filters the route ignores and couldn't send `award_type`, `obligated_gte`/`lte`, or `pop_end_date_gte`/`lte`.
- **Breaking: `ListOrganizationsOptions.Type` is `[]string`**, each value sent as its own `type=` key, the only way the API reads several types; a `|`-joined string matched nothing.
- **`RateLimitError.LimitType` reported a premium endpoint's budget as `daily`**; it now reports `premium_daily`.
- **`IsRetryable` treated failures raised before a request was sent**, such as an unbuildable URL or body, as retryable; it now retries only errors from a sent request.
- **`Extra` sent an empty string** for a value of any type but string, int, int64, float64, or bool; every integer and float width now encodes, and any other type returns `*ValidationError` without a request.
- **`ListContractTransactions` and `ListIDVTransactions` no longer send `Cursor`.** Both routes page by page number only, so the API ignored `cursor` and, because `Cursor` wins over `Page` in `ListOptions`, a caller setting both got page 1; the API now returns 400 for it. `Page` is sent instead.

### Internal / Infra

- **The typed models are generated from a pinned shape contract and the pinned prod observations.** `go generate ./...` runs `internal/gen/models`, which derives the type map (`types.json`) from `observed-types.json`, the JSON types prod sent at every sampled path, shared by all four SDKs and pinned with its example values stripped, and from the API's model field type for a field prod never sent a value for (`unobserved.json`). It refuses to run when a field has neither, or when the type map and the API's contract snapshot disagree, and writes the models and their decode fixtures; CI fails on a stale regeneration (see `docs/ARCHITECTURE.md#generated-models`).
- **Decode fixtures come from the contract with realistic values,** never values derived from each Go type, in two forms: each field's one form, and the other form the API may send it in, which must decode to the first. A test requires every contract key at every depth to land in a typed field, and another checks each fixed-schema struct against `observed-types.json`.
- **The type map follows prod's responses,** checked by decoding recorded responses from every typed route: MAS SIN NAICS codes are strings, protest dockets carry `base_case_number`, and Federal Register `agencies` and SLED `category_codes` get their own structs.
- **The pinned shape contract is Tango API 5.20.3's** (`internal/gen/models/contract.json`, from commit 7549d9efc); only its version changed from 5.20.1, so regeneration changes no model. Tango API 5.20.2 withholds a protest docket's `decision_text` below the Enterprise plan, like the case's, so the protest docs and the `ProtestRecord`, `ProtestDocket`, and `GetProtest` doc comments say the key is absent rather than null below that plan, and the `GetSledOpportunity` docs say the same of each revision's `changes` in the `revisions(*)` expand below Small. Its other fixes need no SDK change: a GSA eLibrary contract with no UEI reads `UEI` as nil instead of `"None"`, `meta(notice_type(code,type))` on opportunities and notices fills `Meta.NoticeType` instead of returning a 400, and a vehicle's `opportunity(office)` fills `Opportunity.Office` instead of returning a 500. Tango API 5.20.3 sends opportunity, notice, attachment, and notice-history datetimes in UTC as `+00:00` with whole seconds, a form the models already parse.
- **A test checks every typed filter's encoding against a pinned copy of the API's list of multi-value params,** `internal/gen/models/or-filters.json`, so a filter typed or joined differently from how the API splits it fails the build.
- **Releases cut on labeled merge**: a merged PR labeled `version:patch`, `version:minor`, or `version:major` bumps `Version` and the README banner, graduates the changelog, tags, and publishes the GitHub Release with that version's notes; `skip version` keeps a PR out.
- **Changelog fragments**: a PR adds `changelog.d/<branch>.md` instead of editing `CHANGELOG.md`, and the changelog check enforces it. See `CONTRIBUTING.md`.
- **Docs dispatch holds no credential**: `docs-dispatch.yml` assumes an AWS role over GitHub OIDC and invokes the `sdk-docs-dispatch` Lambda instead of minting a GitHub App token.

## [0.4.0] - 2026-10-29

### Added

- **DIBBS `FSC` filter** (Tango API 5.13.0): `ListDibbsRfqsOptions`, `ListDibbsRfpsOptions` and `ListDibbsAwardsOptions` gain `FSC`, sent as `fsc`, filtering by Federal Supply Class (the first four digits of the NSN, e.g. `6515`). Several classes are OR'd with `|` (`6515|6530`), and the filter combines with every other filter. Each value must be exactly four digits; anything else returns `*ValidationError` (HTTP 400). `fsc` also works in `dibbs_rfq` and `dibbs_rfp` alert filter definitions.

## [0.3.1] - 2026-10-19

### Fixed

- **`RateLimitError.LimitType` was always empty.** It was read only from an `X-RateLimit-Type` header the Tango API does not send. It is now taken from the rate the 429's `detail` names, so `Rate limit exceeded for daily. Please try again in 16 hours, 58 minutes.` reports `daily` and `Rate limit exceeded for burst. Please try again in 45 seconds.` reports `burst`, matching tango-python. A premium endpoint's per-endpoint daily budget reports `daily`. An `X-RateLimit-Type` header still wins if the server sends one, and `LimitType` stays empty when the 429 names neither limit.

## [0.3.0] - 2026-10-19

Catches the SDK up to Tango API 5.11.0, matching tango-python 1.18.1.

### Added

- **GSA eBuy** (Tango API 5.1.0): `ListEbuyRequests` / `IterateEbuyRequests` / `GetEbuyRequest` over `/api/ebuy/requests/`, `GetEbuyAttachmentURL` for `/api/ebuy/requests/{rfq_id}/attachments/{doc_seq_num}/download/`, and `GetEbuyAccess` (typed `*EbuyAccess`) for `/api/ebuy/access/`. `ListEbuyRequestsOptions` names every filter the endpoint accepts, and `ShapeEbuyRequestsMinimal` lands in `shapes.go`.

  Requests are scoped to the caller's own linked GSA schedule contracts and require the Pro tier or above. With no linked contract the list is empty rather than an error, which is what `GetEbuyAccess` exists to disambiguate. A request outside scope returns `*NotFoundError`, the same as an unknown id.

  `GetEbuyAttachmentURL` does not follow the API's redirect: it returns the short-lived (about five minutes) presigned URL from the `Location` header. A link entry returns `*EbuyLinkAttachmentError` carrying the link in `URL`. Redirect handling is per request, so the client's shared `*http.Client` is unchanged.

  `status` is frozen at the last-seen state, since a request that closes stops appearing rather than getting a final row; read `last_seen` for staleness. `contract_number` is a filter only and is never returned.

- **`attachments(extracted_text)` — eBuy attachment text** (Tango API 5.9.1). This SDK returns `Record` and passes `Shape` through unchanged, so the leaf needs no code change; it is documented on `GetEbuyRequest` and in `docs/API_REFERENCE.md`. The leaf must be **named**: neither the default shape nor `attachments(*)` carries it, and `ShapeEbuyRequestsMinimal` does not include it. The **key is absent rather than null** on an attachment with no text (a link, an empty scan, or a document not yet extracted).

- **Budget account categories and source anomalies** (Tango API 5.7.0). `/api/budget/accounts/` now serves `account_category` (`budgetary` or `credit_financing` today; an open string) and `source_anomalies` (a list of source-data problems, `[]` when clean) in its default shape. `ListBudgetAccountsOptions` gains `AccountCategory` and `AccountCategoryIn`. `BudgetSourceAnomalies(row)` decodes the list into `[]BudgetSourceAnomaly`, with `BudgetSourceAnomalySource` and `BudgetSourceAnomalyRow` for the source rows behind it; every field is optional and unknown keys land in `Extra`. Constants name today's categories (`BudgetAccountCategory*`) and anomaly codes (`BudgetAnomaly*`).
- **Budget account `data_through_period`** (Tango API 5.8.0). `/api/budget/accounts/` now serves `data_through_period` in its default shape, right after `fiscal_year`: the File A fiscal period (1–12) an account-year's figures run through, so the latest fiscal year is partial until it reaches 12; null when the row has no File A data. `BudgetDataThroughPeriod(row)` reads it as `(period, ok)`, and `ListBudgetAccountsOptions` gains `DataThroughPeriod`, `DataThroughPeriodGte`, `DataThroughPeriodLte` and `DataThroughPeriodIsNull`.
- **Vehicle company counts** (Tango API 5.8.0): `ShapeVehiclesMinimal` and `ShapeVehiclesComprehensive` now request `holder_count` (distinct companies holding one of the vehicle's IDVs) and `order_winner_count` (distinct companies that have won a task order under it), next to `awardee_count`.
- **Federal Register documents** (Tango API 5.3.0): `ListFederalRegisterDocuments` / `IterateFederalRegisterDocuments` / `GetFederalRegisterDocument` over `/api/federal_register/`, with `ListFederalRegisterDocumentsOptions` naming all seventeen of the API's filters, and the `ShapeFederalRegisterMinimal` / `ShapeFederalRegisterComprehensive` presets. These are the rules, proposed rules, notices and presidential documents published in the Federal Register since 1994. `CommentsOpen` and `Significant` are `*bool`, so `false` reaches the server.

  `GetFederalRegisterDocument` takes the document's `uuid`, not its `document_number`, because a document number is not unique on its own: the Federal Register reused some before 2016. Look a document up by number with `ListFederalRegisterDocuments` and `DocumentNumber`. `full_text` is returned only when named in `Shape`, and neither preset names it, since it can run to several MB. `Ordering: "rank"` requires a non-empty `Search`, matching the API. Alerts use query type `federal_register` and deliver `alerts.federal_register.match`.
- **`Agency` filter on `ListBudgetAccountsOptions`, `ListExclusionsOptions` and `ListItDashboardOptions`** (Tango API 5.3.0). It takes a Tango agency name, abbreviation, code or organization key (for example `EPA`) and matches the whole organization subtree, so a department includes its sub-agencies; join several with `|`. On exclusions it scopes by the excluding agency. On IT Dashboard it is available at every plan.
- **`CycleName` on `ListSbirTopicsOptions`** filters topics by their DSIP solicitation cycle (for example `DOD_SBIR_2026_P1_CBZ`), and topics serve a `cycle_name` field (Tango API 5.3.1).
- **`Awarded` and `AwardeeUEI` on `ListOpportunitiesOptions`** (Tango API 5.5.0). Both search every opportunity rather than only active ones. Opportunity and notice shapes accept the new award leaves and the `awards(...)` expand; see `docs/API_REFERENCE.md`.
- **`PaginatedResponse.CountType`**: `"exact"` or `"approximate"`, read from the API's `X-Results-CountType` header on every list method (empty when the API doesn't send it). Past 1,000 matches the contract, IDV, opportunity and notice lists may return a query-planner estimate as `Count`, which can be well off; this is how a caller tells the two apart. It is taken from each response itself, so concurrent calls on one client can't see each other's value the way `LastResponseHeaders` can.
- **`PaginatedResponse.Meta`** now carries the response-level `meta` block the API returns, with three accessors over it: `UnresolvedAgencyTokens()` (agency tokens that matched nothing, per filter), `ResolvedAgencies()` (the organization each token did match) and `AgencyWarnings()` (the API's notes). The SDK dropped `meta` before. Each `meta.resolved_filters` entry that resolved also carries `matched_by` (Tango API 5.9.0): `key` (an organization UUID), `code` (a 3-digit CGAC or 4-digit FPDS code), `name` (the organization's name, including a department's everyday name, a spelling variant or a rename), `alias` (an abbreviation or the organization's own alias) or `fuzzy` (a looser text match, worth checking against the resolved name). An entry that did not resolve has no `matched_by`. All three accessors return empty rather than failing when `meta` is absent or malformed.
- **`CommercialItemAcquisitionProcedures` on `ListContractsOptions` and `ListIDVsOptions`** (Tango API 5.10.0), so also on `ListIDVAwards` and `ListIDVChildIDVs`. Filters by the FPDS commercial item acquisition procedures code: `A` (commercial products/services), `B` (products or services pursuant to FAR 12.102(f)), `C` (services pursuant to FAR 12.102(g)), `D` (commercial procedures not used) or `E` (DoD Section 803 Commercial Solutions Opening). Codes are case-insensitive and pipe-separated for OR, for example `"A|E"`; an unknown or multi-character code matches nothing. The API does not offer it on OTAs or OTIDVs.
- **`ObligationsByFiscalYear(row)`** decodes the `obligations_by_fiscal_year(fiscal_year, obligated)` shape expand on contracts, IDVs, OTAs and OTIDVs (Tango API 5.11.0) into `[]FiscalYearObligation`, each year's obligations rounded to cents. The expand is always null on IDVs and OTIDVs, whose transactions report a running lifetime total.
- **`HasAwards` on the new `ListPSCOptions`**: true keeps only PSC codes with contract award history (see Changed).

### Changed

- `ShapeBudgetAccountsMinimal` now includes `data_through_period`, `account_category` and `source_anomalies`, so a capped `contract_obligated` arrives with the anomaly that explains it.
- The API's default ordering for `/api/budget/accounts/` now puts null `enacted_ba` (credit financing accounts) last within each fiscal year. No SDK change is needed; pass `Ordering` to sort otherwise.
- **Breaking: `ListPSC` takes `*ListPSCOptions`** instead of `*ListOptions`, so it can carry `HasAwards`. Wrap existing options as `&tango.ListPSCOptions{ListOptions: opts}`; a `nil` argument still works.
- **`ListItDashboardOptions` documents the API's current filter tiers.** `AgencyName` (and the new `Agency`) is available at every plan, not Business+ only.
- Documented that `RecipientUEI` / `UEI` on `ListContractsOptions` (and `UEI` on the IDV, OTA and OTIDV options) accepts several UEIs joined by `|`, up to 500 (Tango API 5.11.0); the SDK already passed the value through unchanged.
- Documented the shape fields this SDK passes through as `Record` without a code change: the `organization(...)` expand and `organization_id` on budget accounts, exclusions and SBIR topics and solicitations (Tango API 5.3.0); `meta(files_count, links_count)` on opportunities, `file_count` / `link_count` on notices and `opportunity(meta(files_count,links_count))` on vehicles (Tango API 5.9.0), which are null until counted, so null means unknown, not zero; and `attachments(extraction_status)` on opportunities and notices (Tango API 5.11.0), which reports `pending`, `extracting`, `completed`, `failed` or `unsupported` per attachment so you can tell why `extracted_text` is missing.
- `CreateWebhookAlert` documents the current alert query types, including `federal_register` and `ebuy_request`, and points at `ListWebhookEventTypes` as the authority.

### Deprecated

- **`awardee_count` on vehicles** is deprecated by the Tango API as an alias of `order_winner_count`, and is removed at the API's next major version. The vehicle shapes still request it so existing readers keep working; read `order_winner_count` instead.

### Fixed

- **API errors now carry the server's reason.** A 403 or other non-2xx response the SDK had no dedicated error type for returned an `*APIError` whose `Message` was only `API request failed with status 403`, so a caller refused for a G2X-only shape field or a plan-gated filter couldn't tell why. `Message` now ends with the API's own explanation (`API request failed with status 403: G2X shape fields are not allowed for your account.`), read from the body's `error`, `message` or `detail`, including one nested under `detail`. The parsed body stays on `ResponseData`. Non-JSON bodies, such as a proxy's 502 page, keep the old message.

## [0.2.0] - 2026-09-23

Pre-1.0 (SemVer 0.x): the breaking changes below ship without a deprecation cycle, and each is marked **Breaking**.

### Added

- **Budget accounts** (`budget.go`): `ListBudgetAccounts` / `IterateBudgetAccounts` (`GET /api/budget/accounts/`), `GetBudgetAccount`, `GetBudgetAccountQuarters` and `GetBudgetAccountRecipients`, with `ListBudgetAccountsOptions` (including `BureauName`, `AccountTitleContains` and `SubfunctionCode`), `BudgetAccountQuartersOptions` (`TAS`), `BudgetAccountRecipientsOptions` (`FundingOrganizationID`) and the `ShapeBudgetAccountsMinimal` preset. The metric range filters (for example `enacted_ba__gte`) go through `Extra`.
- **`GetEntityBudgetFlows`** (`GET /api/entities/{uei}/budget-flows/`) with `EntityBudgetFlowsOptions` (`Page`, `Limit`, `FiscalYear`): the federal accounts that paid an entity, contract flows only.
- **Singleton detail GETs**: `GetContract`, `GetSubaward`, `GetOpportunity`, `GetNotice`, `GetForecast` and `GetGrant`, each taking `*GetEntityOptions` for shaping.
- **Contract sub-routes**: `ListContractSubawards` (`GET /api/contracts/{key}/subawards/`, taking `*EntitySubawardsOptions`) and `ListContractTransactions` (`GET /api/contracts/{key}/transactions/`, taking `*ListOptions`).
- **Exclusions** (parity with tango-python and tango-node): `ListExclusions` / `IterateExclusions` / `GetExclusion` over `/api/exclusions/`, with every filter the endpoint accepts on `ListExclusionsOptions`. `Active` is derived at query time, so an exclusion reaching its termination date changes it without firing an alert.
- **DIBBS** (parity with tango-python and tango-node): `ListDibbsRfqs` / `ListDibbsRfps` / `ListDibbsAwards`, their `Iterate…` and `Get…` counterparts, and one options struct per resource naming every filter. Award rows are order line items, so the order-level `total_contract_price` does not sum across rows.
- **SBIR/STTR** (parity with tango-python and tango-node): `ListSbirTopics` / `ListSbirSolicitations`, their `Iterate…` and `Get…` counterparts, and options structs naming every filter.
- **New typed filters on existing lists**: `Key` on `ListContractsOptions`, `ListIDVsOptions`, `ListOTAsOptions`, `ListOTIDVsOptions` and `ListOTIDVAwardsOptions`; `OpportunityID` on `ListOpportunitiesOptions`; `NoticeID`, `Department` and `Office` on `ListNoticesOptions`; `ID` on `ListForecastsOptions`; `GrantID` on `ListGrantsOptions`; `PreviousUII` on `ListItDashboardOptions`; `Verbose` on `ListSledOpportunitiesOptions`; `Cage` on `ListEntitiesOptions` (the API's alias for `cage_code`; the server rejects a request that sets both).
- **Subaward filters on `EntitySubawardsOptions`**: `AwardKey`, `PrimeUEI`, `SubUEI`, `AwardingAgency`, `FundingAgency`, `FiscalYear[Gte/Lte]` and `Recipient`, used by both `ListEntitySubawards` and `ListContractSubawards`.
- **`DepartmentRecord`**, the typed return of `GetDepartment` (see Changed).
- **Contract Disputes Act appeal decisions** (Tango API 4.26.0). `ListContractAppeals` / `GetContractAppeal` / `IterateContractAppeals` cover `/api/contract_appeals/` — decisions from the Civilian Board of Contract Appeals (CBCA) and the Armed Services Board of Contract Appeals (ASBCA). `ListContractAppealsOptions` names every filter the endpoint accepts (`Board`, `Docket`, `Appellant`, `Judge`, `DecisionType`, `DecisionDate[After/Before]`, `Listed`, `DocumentID`, `Search`, `Ordering`), and two `Shape*` presets land in `shapes.go`.

  **These are not bid protests.** An appeal disputes a contracting officer's final decision under a contract the government already awarded; a protest challenges the award itself and stays on `ListProtests`. The two resources share no identifiers and no vocabulary, so neither one's filters mean anything against the other's rows.

  `GetContractAppeal` returns a typed `*ContractAppealRecord`, as `GetProtest` does for a protest. Every field on it is a pointer, because an unshaped list row carries only a core subset of the columns and **`decision_text` is served on the Enterprise plan only, absent rather than null below it** — so `nil` has to keep meaning "not served to you" rather than collapsing into an empty string. `TextStatus` and `TextCharCount` describe the extracted text at every plan and read as a pair: a status claiming text alongside a zero character count is a document that has not yielded any.

  Neither `ShapeContractAppealsMinimal` nor `ShapeContractAppealsComprehensive` names `decision_text`, so no suggested shape makes a detail fetch ask for a body most callers cannot read; `TestContractAppealShapesDoNotNameTheEnterpriseDecisionText` pins that. `Listed` is a `*bool` rather than a `bool`, so `false` reaches the server as a filter value instead of vanishing into the zero value.

- **`attachments(extracted_text)` — SLED document bodies on the Small plan and above** (Tango API 4.25.1; parity with tango-python and tango-node). This SDK returns `Record`, so the leaf needs no schema change — what it needed was saying so. Documented on `GetSledOpportunity`, on `ShapeSledOpportunitiesComprehensive` and in `docs/API_REFERENCE.md`: the leaf must be **named** (no `Shape*` preset includes it, and `attachments(*)` does not carry it, because the API resolves the body only for a caller who asked); the **key is absent rather than null** when the text is not being served; and a **contested document never returns text at any plan**. `TestSledShapesDoNotNameThePaidDocumentBody` pins the presets. Searching document text stays ungated on every plan and returns no fragment of it.

- **State, local and education (SLED) procurement** (Tango API 4.25.0; parity with tango-python and tango-node). `ListSledOpportunities` / `GetSledOpportunity`, `ListSledOpportunityRevisions`, `GetSledCoverage`, `ListSledForecasts` / `GetSledForecast`, plus `IterateSledOpportunities` and `IterateSledForecasts`. Three options structs cover every one of the API's 27 solicitation filters and 13 forecast filters as a named field, and five `Shape*` presets land in `shapes.go`.

  Four behaviors are documented on the options structs because each misleads a caller who assumes federal semantics. **Leaving both `Status` and `Active` unset returns open solicitations only** — that default is the API's, and `ListSledOpportunities` deliberately does not synthesize `status=open`, since doing so would make `Active: boolPtr(false)` unreachable (pinned by a test). **`Status` is Tango-derived and refreshed every fifteen minutes**; the portal's own word is served as `source_status`, is frozen at last capture, and is not a liveness filter. **Category scheme tagging is mid-migration**, so `Naics` matches only the small tagged share and `CategoryCode` is the escape hatch. And **`meta.attachment_count` can be lower than `len(attachments)`**, because an auto-generated portal cover sheet is listed and flagged `is_generated_summary` but excluded from the count.

  `Active`, `HasDocuments` and `SourceDeclared` are `*bool` rather than `bool`, so `false` reaches the server as a filter value instead of vanishing into the zero value — the same reason `setIfNotNilBool` exists.

  `ShapeSledRevisionsMinimal` omits `changes` on purpose: the per-field before/after needs a Small plan, so naming it in a suggested shape would 403 a Free caller. `changed_fields` is in the shape and available at every plan.

- **`ListProtestsOptions.NaicsCode`** filters protests by the NAICS code at issue in an SBA OHA size or NAICS appeal. GAO and COFC cases never match it.
- **`ShapeSledOpportunitiesMinimal` and `ShapeSledOpportunitiesComprehensive` now include `delisted_at`**, matching the API's own default SLED shapes, so a caller can see when a portal stopped listing a solicitation.

### Changed

- **Breaking: `ProtestRecord` now matches the fields the API returns.** `Agency` and `Protester` are `string` (they were `map[string]any`), and the docket entries moved from `Docket` (tagged `docket`) to `Dockets` (tagged `dockets`). Code that reads `rec.Agency["..."]`, `rec.Protester["..."]` or `rec.Docket` must be updated. `ProtestRecord` also gains every other field the API serves: `Title`, `SolicitationNumber`, `PostedDate`, `DueDate`, `DocketURL`, `DecisionURL`, `Organization`, `Decisions`, and the opt-in `ChallengedParty`, `NaicsCode`, `SizeStandard`, `OutcomeReason`, `Judge`, `Digest` and `DecisionText`.
- **Breaking: `GetDepartment` returns `*DepartmentRecord`** instead of `Record`. The API serves a department's `code` as an integer (the Department of Defense is `97`), so `DepartmentRecord.Code` is an `*int`. Code that read `rec["code"]` should read `*rec.Code`.

### Removed

- **Breaking: `GetIDVSummary` and `ListIDVSummaryAwards`.** They called `/api/idvs/{id}/summary/` and `/api/idvs/{id}/summary/awards/`, which have never existed in the Tango API. Use `GetIDV` with a richer shape and `ListIDVAwards` instead.
- **Breaking: `SearchOpportunityAttachments` and `SearchOpportunityAttachmentsOptions`.** The API retired `/api/opportunities/attachment-search/`, which now returns 404 for every query. Match attachment text with `Search` on `ListOpportunities`.

### Fixed

- **`GetProtest` failed to decode every response that included `agency` or `protester`**, which is every unshaped call, because the API returns those fields as strings. It now decodes the real payload.
- **`GetProtest` documentation** now says the route takes the case's UUID `case_id`, not a case number such as `B-423274`; look a case up by number with `ListProtests` and `CaseNumber`. The protest docs now name all three sources: GAO, the Court of Federal Claims and the SBA Office of Hearings and Appeals.
- **`ListWebhookAlerts` ignored `Limit`.** The alerts route sizes its pages with `page_size`, not `limit`, so the SDK now sends `Limit` as `page_size`.

### Documentation

- New **Contract appeals** section in `docs/API_REFERENCE.md` covering all three methods, the protest distinction, and the Enterprise gate on the decision body. Alerts on this resource use query type `contract_appeal` and deliver `alerts.contract_appeal.match`.
- New **State & Local (SLED)** section in `docs/API_REFERENCE.md` covering all six methods and both defaults that surprise people.
- `docs/WEBHOOKS.md` troubleshooting gained the date-lapse rule and its one exception. An exclusion or DIBBS solicitation reaching its date fires nothing, because open/closed is derived at query time — but `alerts.sled_opportunity.match` **does** fire on a closing, since SLED liveness is a stored column a fifteen-minute sweep writes.
- New **Exclusions**, **DIBBS** and **SBIR / STTR** sections in `docs/API_REFERENCE.md`, and corrected signatures and descriptions for the budget, contract and entity sub-resource methods.
- The README's resource table now lists every resource with a list method, and its version banner reads v0.2.0.

## [0.1.0] - 2026-05-15

First public release of the Tango Go SDK.

This is an initial **v0.1.0** rather than v1.0.0 (which `tango-node` and `tango-python` are at) — the surface here is the core of the API, not the full surface. The transport, error model, retry/rate-limit handling, and webhook signing are at sibling-SDK quality and are not expected to change. The list of resource methods is intentionally a subset; more endpoints will land in 0.x releases before tagging 1.0.0.

### Added

#### Client core

- `tango.NewClient(...Option)` constructor with functional options:
  `WithAPIKey`, `WithBaseURL`, `WithTimeout`, `WithRetries`, `WithRetryBackoff`,
  `WithHTTPClient`, `WithUserAgent`. `TANGO_API_KEY` and `TANGO_BASE_URL`
  environment variables are honored as fallbacks.
- `X-API-KEY` authentication (matches `tango-node` / `tango-python`).
- Typed error tree: `*APIError` (base), `*AuthError` (401), `*NotFoundError`
  (404), `*ValidationError` (400), `*RateLimitError` (429, with `RetryAfter`
  + `LimitType`), `*TimeoutError`. All compose via `errors.As`/`errors.Is`.
  `IsRetryable(err)` exposes the SDK's retry decision.
- Automatic retry on 5xx / 408 / 429 / network errors with exponential
  backoff (default 250ms base, doubling, capped at 10s). Server
  `Retry-After` header overrides backoff.
- `Client.RateLimitInfo()` and `Client.LastResponseHeaders()` for
  observability (parity with the Python `rate_limit_info` /
  `last_response_headers` properties).
- Generic `PaginatedResponse[T]` envelope; cursor extracted from `next`
  URL for keyset endpoints.
- `Iterator[T]` (returned by every `IterateXxx` method) walks every
  result of a paginated endpoint, following either `?page=` or
  `?cursor=`. Go 1.23+ `Iterator[T].Seq()` returns an `iter.Seq2` for
  range-over-func use.
- All 21 shape presets exported as `ShapeXxx` constants — same values
  as the JS/Python `ShapeConfig.*` enums.

#### Typed models

- Typed response models in `models.go` mirroring the named interfaces in
  `tango-node/src/types.ts` and `tango-node/src/models/Webhooks.ts`:
  `AgencyRecord`, `WebhookEndpoint`, `WebhookEventType`,
  `WebhookEventTypesResponse`, `WebhookSampleDelivery`,
  `WebhookSamplePayloadResponse`, `WebhookTestDeliveryResult`,
  `WebhookAlert`. Each carries an `Extra map[string]any` for
  forward-compatible fields the server adds, populated via a custom
  `UnmarshalJSON`. Pointer-typed optional fields distinguish "absent"
  from server-supplied zero values.
- Input types: `WebhookEndpointCreateInput`,
  `WebhookEndpointUpdateInput`, `WebhookAlertCreateInput`,
  `WebhookAlertUpdateInput`.
- `Client.GetAgency` returns a typed `*AgencyRecord` — use the named
  fields (`AgencyID`, `Name`, `Abbreviation`, `Code`, `Department`) or
  `AgencyRecord.Extra` for forward-compatible fields not in the typed
  surface.
- `Client.GetProtest` returns a typed `*ProtestRecord` (list results
  stay as `Record`).

#### Resource methods

Core resources:

- `ListAgencies`, `GetAgency`, `ListContracts` / `IterateContracts`,
  `ListEntities` / `GetEntity` / `IterateEntities`, `ListIDVs` /
  `GetIDV` / `IterateIDVs`, `ListVehicles` / `GetVehicle` /
  `IterateVehicles`, `ListOpportunities` / `IterateOpportunities`,
  `ListNotices` / `IterateNotices`, `ListForecasts` /
  `IterateForecasts`, `ListGrants` / `IterateGrants`,
  `ListOrganizations` / `GetOrganization`, `ListNAICS` / `GetNAICS`,
  `ListPSC` / `GetPSC`, `ListSubawards`, `Resolve`, `Validate`,
  `GetVersion`.

Sub-resources:

- Entities: `ListEntityContracts`, `ListEntityIDVs`, `ListEntityOTAs`,
  `ListEntityOTIDVs`, `ListEntitySubawards`, `ListEntityLcats`.
- IDVs: `ListIDVAwards`, `ListIDVChildIDVs`, `ListIDVTransactions`,
  `ListIDVLcats`.
- Agencies: `ListAgencyAwardingContracts`,
  `ListAgencyFundingContracts`.
- Vehicles: `ListVehicleAwardees`, `ListVehicleOrders`.

OTAs / OTIDVs / Protests / IT Dashboard / GSA eLibrary / LCATs:

- `ListOTAs`, `IterateOTAs`, `GetOTA`.
- `ListOTIDVs`, `IterateOTIDVs`, `GetOTIDV`, plus
  `ListOTIDVAwards` / `IterateOTIDVAwards`.
- `ListProtests`, `IterateProtests`, `GetProtest`.
- `ListItDashboard`, `IterateItDashboard`, `GetItDashboard`. Filters
  are tier-gated by the API; see godoc on `ListItDashboardOptions` for
  the free / pro / business+ split.
- `ListGsaElibraryContracts`, `IterateGsaElibraryContracts`,
  `GetGsaElibraryContract`.
- `ListLcats`, `IterateLcats` — router: dispatches to
  `/api/entities/{uei}/lcats/` when `UEI` is set, or
  `/api/idvs/{key}/lcats/` when `IDVKey` is set. Returns
  `*ValidationError` if neither is set.

Lookups, reference data, and metrics:

- `ListBusinessTypes`, `GetBusinessType`.
- `ListOffices` (with `Search`), `GetOffice`.
- `ListDepartments`, `GetDepartment` — `ListDepartments` is marked
  `Deprecated:` in godoc; prefer `ListOrganizations` with `Level=1`.
- `ListMasSins` (with `Search`), `GetMasSin`.
- `ListAssistanceListings`, `GetAssistanceListing`.
- `GetNAICSMetrics`, `GetPSCMetrics`, `GetEntityMetrics`, plus
  `ListMetrics(ctx, ListMetricsOptions)` — a dispatcher that routes by
  `OwnerType` (`naics` | `psc` | `entity`). Constants
  `MetricsOwnerNAICS`, `MetricsOwnerPSC`, `MetricsOwnerEntity`.
- `SearchOpportunityAttachments` — required `Q`, optional `TopK` +
  `IncludeExtractedText`.
- `ListAPIKeys` (non-paginated).

#### Webhooks

- `tango/webhooks` signing subpackage: `Generate`, `Verify`, `Parse`,
  plus `VerifyRequest(*http.Request, secret)` and an `http.Handler`
  `Middleware(secret, next)` helper. HMAC-SHA256, raw-body,
  constant-time comparison — wire-compatible with the JS/Python SDKs.
- Client-side webhook CRUD in `webhooks_api.go` (root `tango` package,
  distinct from the `webhooks/` signing subpackage):
  `ListWebhookEventTypes`, `ListWebhookEndpoints`, `GetWebhookEndpoint`,
  `CreateWebhookEndpoint`, `UpdateWebhookEndpoint`,
  `DeleteWebhookEndpoint`, `TestWebhookEndpoint`,
  `GetWebhookSamplePayload`, `ListWebhookAlerts`, `GetWebhookAlert`,
  `CreateWebhookAlert`, `UpdateWebhookAlert`, `DeleteWebhookAlert`.
  Client-side validation rejects empty `Name`/`CallbackURL` on
  `CreateWebhookEndpoint` and empty `Filters` on `CreateWebhookAlert`,
  matching the `tango-node` 1.0.0 behavior.
