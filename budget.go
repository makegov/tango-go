package tango

import (
	"context"
	"net/url"
)

// Values the API serves in a budget account's account_category today.
// The field is an open string, so treat any other value as a category this SDK does not know yet rather than an error.
const (
	// BudgetAccountCategoryBudgetary is an ordinary budgetary account.
	BudgetAccountCategoryBudgetary = "budgetary"
	// BudgetAccountCategoryCreditFinancing is a credit financing account, which carries no enacted budget authority (enacted_ba is null).
	BudgetAccountCategoryCreditFinancing = "credit_financing"
)

// Codes the API serves in a source_anomalies element today.
// The code is an open string, so new codes can appear without an SDK release.
const (
	// BudgetAnomalyContractExceedsObligations: reported contract obligations exceed the account's total obligations, and the served contract_obligated is capped.
	BudgetAnomalyContractExceedsObligations = "contract_exceeds_obligations"
	// BudgetAnomalyAssistanceExceedsObligations: reported assistance obligations exceed the account's total obligations; the value is flagged, not changed.
	BudgetAnomalyAssistanceExceedsObligations = "assistance_exceeds_obligations"
	// BudgetAnomalyContractWithoutObligations: contract obligations are reported against an account with no positive total obligations; the value is flagged, not changed.
	BudgetAnomalyContractWithoutObligations = "contract_without_obligations"
)

// BudgetSourceAnomaly is one element of a budget account's source_anomalies list: a problem found in the source data behind that account-year.
//
// The API serves source_anomalies in the default shape, as [] when the row is clean; BudgetAccountRecord.SourceAnomalies holds it.
// Every field is optional, so each is a pointer (or slice) and unknown keys land in Extra.
type BudgetSourceAnomaly struct {
	// Code names the problem, such as BudgetAnomalyContractExceedsObligations. It is an open string.
	Code *string `json:"code,omitempty"`
	// Field is the served field the anomaly is about (for example "contract_obligated").
	Field *string `json:"field,omitempty"`
	// BoundField is the field Field was checked against (for example "obligated_total").
	BoundField *string `json:"bound_field,omitempty"`
	// Action is "capped" when the served value was changed to respect BoundField, or "flagged" when it was left as reported.
	Action *string `json:"action,omitempty"`
	// ReportedValue is the value the source reported; ServedValue is what the API serves in Field.
	ReportedValue *float64 `json:"reported_value,omitempty"`
	ServedValue   *float64 `json:"served_value,omitempty"`
	// LikelyCause is a short machine-readable guess at why the source disagrees with itself.
	LikelyCause *string `json:"likely_cause,omitempty"`
	// AffectedFields lists the served fields whose values the anomaly bears on.
	AffectedFields []string `json:"affected_fields,omitempty"`
	// Message is a human-readable description of the anomaly.
	Message *string `json:"message,omitempty"`
	// Source points at the source data behind the anomaly.
	Source *BudgetSourceAnomalySource `json:"source,omitempty"`

	// Extra captures fields the server adds that aren't in the typed surface yet.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *BudgetSourceAnomaly) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a BudgetSourceAnomaly) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// BudgetSourceAnomalySource identifies the dataset behind a BudgetSourceAnomaly and, when available, the rows that produced it.
type BudgetSourceAnomalySource struct {
	Dataset    *string                  `json:"dataset,omitempty"`
	FiscalYear *int                     `json:"fiscal_year,omitempty"`
	Rows       []BudgetSourceAnomalyRow `json:"rows,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *BudgetSourceAnomalySource) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s BudgetSourceAnomalySource) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// BudgetSourceAnomalyRow is one source row behind a BudgetSourceAnomaly.
type BudgetSourceAnomalyRow struct {
	FiscalPeriod               *int     `json:"fiscal_period,omitempty"`
	PIID                       *string  `json:"piid,omitempty"`
	ParentPIID                 *string  `json:"parent_piid,omitempty"`
	TAS                        *string  `json:"tas,omitempty"`
	ReportingAgencyID          *string  `json:"reporting_agency_id,omitempty"`
	TransactionObligatedAmount *float64 `json:"transaction_obligated_amount,omitempty"`
	FileCSource                *string  `json:"file_c_source,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (r *BudgetSourceAnomalyRow) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, r) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (r BudgetSourceAnomalyRow) MarshalJSON() ([]byte, error) { return marshalShaped(r) }

// ListBudgetAccountsOptions filters /api/budget/accounts/ — one row per federal account and fiscal year, covering the budget lifecycle from request through outlay.
//
// The record is wide and shape-driven; ShapeBudgetAccountsMinimal is a compact starting point.
// The server's default shape includes data_through_period, account_category and source_anomalies, which BudgetAccountRecord types.
// The default ordering is newest fiscal year first, then largest enacted_ba, with null enacted_ba (credit financing accounts) last.
// Every dollar and ratio metric takes an exact filter and its __gte and __lte bounds.
type ListBudgetAccountsOptions struct {
	ListOptions

	// FederalAccountSymbol is an exact filter (e.g. "097-0100").
	FederalAccountSymbol string
	// FiscalYear is an exact filter.
	FiscalYear string
	// FiscalYearGte is the inclusive lower bound for fiscal_year.
	FiscalYearGte string
	// FiscalYearLte is the inclusive upper bound for fiscal_year.
	FiscalYearLte string
	// DataThroughPeriod is an exact filter on the File A fiscal period (1-12) the account-year's figures run through.
	DataThroughPeriod string
	// DataThroughPeriodGte is the inclusive lower bound for data_through_period.
	DataThroughPeriodGte string
	// DataThroughPeriodLte is the inclusive upper bound for data_through_period.
	DataThroughPeriodLte string
	// DataThroughPeriodIsNull, when set, keeps only rows with no File A data (true) or only rows with it (false).
	DataThroughPeriodIsNull *bool
	// AgencyCode is the owning agency's code (exact).
	AgencyCode string
	// BEACategory is the Budget Enforcement Act category, such as discretionary or mandatory (exact).
	BEACategory string
	// OnOffBudget is the on/off-budget flag (exact).
	OnOffBudget string
	// BureauName is an exact match on the bureau name.
	BureauName string
	// AccountTitleContains is a case-insensitive substring match on the account title.
	AccountTitleContains string
	// SubfunctionCode is the budget subfunction code (exact).
	SubfunctionCode string
	// AccountCategory is the account category (exact), such as BudgetAccountCategoryBudgetary or BudgetAccountCategoryCreditFinancing.
	AccountCategory string
	// AccountCategoryIn matches any of the listed account categories (account_category__in).
	AccountCategoryIn []string
	// Agency is a Tango organization: a name, abbreviation, code or organization key (for example "EPA"). It matches the whole organization subtree, so a department includes its sub-agencies; several match any of them.
	Agency []string
	// Search is a free-text search filter.
	Search string
	// Ordering is the server-side sort spec; prefix "-" for descending.
	Ordering []string

	// The *In filters match any of the listed values, sent comma-joined as the API's __in filters read them.
	AgencyCodeIn           []string
	BEACategoryIn          []string
	BureauNameIn           []string
	FederalAccountSymbolIn []string
	FiscalYearIn           []string
	SubfunctionCodeIn      []string
	// BureauNameContains is a case-insensitive substring match on the bureau name (bureau_name__icontains).
	BureauNameContains string

	// Metric filters: each dollar or ratio metric matches one value exactly, and its Gte and Lte twins are the inclusive bounds (__gte, __lte). Dollar amounts are in dollars; percentages are the API's own values.
	RequestedBA, RequestedBAGte, RequestedBALte                                                             string
	EnactedBA, EnactedBAGte, EnactedBALte                                                                   string
	EnactedBAYoYPct, EnactedBAYoYPctGte, EnactedBAYoYPctLte                                                 string
	EnactedBA5yrCAGR, EnactedBA5yrCAGRGte, EnactedBA5yrCAGRLte                                              string
	BAGrowthNextYearPct, BAGrowthNextYearPctGte, BAGrowthNextYearPctLte                                     string
	Apportioned, ApportionedGte, ApportionedLte                                                             string
	ApportionedToEnactedPct, ApportionedToEnactedPctGte, ApportionedToEnactedPctLte                         string
	ApportionedToEnactedPctCapped, ApportionedToEnactedPctCappedGte, ApportionedToEnactedPctCappedLte       string
	ObligatedTotal, ObligatedTotalGte, ObligatedTotalLte                                                    string
	ObligatedYoYPct, ObligatedYoYPctGte, ObligatedYoYPctLte                                                 string
	ObligatedToApportionedPct, ObligatedToApportionedPctGte, ObligatedToApportionedPctLte                   string
	ObligatedToApportionedPctCapped, ObligatedToApportionedPctCappedGte, ObligatedToApportionedPctCappedLte string
	ObligatedToEnactedPct, ObligatedToEnactedPctGte, ObligatedToEnactedPctLte                               string
	ObligatedToEnactedPctCapped, ObligatedToEnactedPctCappedGte, ObligatedToEnactedPctCappedLte             string
	OutlayedTotal, OutlayedTotalGte, OutlayedTotalLte                                                       string
	OutlayedToObligatedPct, OutlayedToObligatedPctGte, OutlayedToObligatedPctLte                            string
	OutlayedToObligatedPctCapped, OutlayedToObligatedPctCappedGte, OutlayedToObligatedPctCappedLte          string
	UnobligatedBalance, UnobligatedBalanceGte, UnobligatedBalanceLte                                        string
	UnobligatedPct, UnobligatedPctGte, UnobligatedPctLte                                                    string
	ContractObligated, ContractObligatedGte, ContractObligatedLte                                           string
	ContractOutlayed, ContractOutlayedGte, ContractOutlayedLte                                              string
	ContractShareOfObligatedCapped, ContractShareOfObligatedCappedGte, ContractShareOfObligatedCappedLte    string
	AssistanceObligated, AssistanceObligatedGte, AssistanceObligatedLte                                     string
	AssistanceOutlayed, AssistanceOutlayedGte, AssistanceOutlayedLte                                        string
	ActualVsRequestedContract, ActualVsRequestedContractGte, ActualVsRequestedContractLte                   string
	ActualVsRequestedContractCapped, ActualVsRequestedContractCappedGte, ActualVsRequestedContractCappedLte string

	// Extra carries filter keys without a typed field.
	Extra map[string]any
}

func (o *ListBudgetAccountsOptions) toQuery(r route) (url.Values, string, error) {
	if o == nil {
		o = &ListBudgetAccountsOptions{}
	}
	q := url.Values{}
	preset, err := o.ListOptions.applyTo(q, r)
	if err != nil {
		return nil, "", err
	}
	setIfNotEmpty(q, "federal_account_symbol", o.FederalAccountSymbol)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "fiscal_year__gte", o.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year__lte", o.FiscalYearLte)
	setIfNotEmpty(q, "data_through_period", o.DataThroughPeriod)
	setIfNotEmpty(q, "data_through_period__gte", o.DataThroughPeriodGte)
	setIfNotEmpty(q, "data_through_period__lte", o.DataThroughPeriodLte)
	setIfNotNilBool(q, "data_through_period__isnull", o.DataThroughPeriodIsNull)
	setIfNotEmpty(q, "agency_code", o.AgencyCode)
	setIfNotEmpty(q, "bea_category", o.BEACategory)
	setIfNotEmpty(q, "on_off_budget", o.OnOffBudget)
	setIfNotEmpty(q, "bureau_name", o.BureauName)
	setIfNotEmpty(q, "account_title__icontains", o.AccountTitleContains)
	setIfNotEmpty(q, "subfunction_code", o.SubfunctionCode)
	setIfNotEmpty(q, "account_category", o.AccountCategory)
	setComma(q, "account_category__in", o.AccountCategoryIn)
	setComma(q, "agency_code__in", o.AgencyCodeIn)
	setComma(q, "bea_category__in", o.BEACategoryIn)
	setComma(q, "bureau_name__in", o.BureauNameIn)
	setComma(q, "federal_account_symbol__in", o.FederalAccountSymbolIn)
	setComma(q, "fiscal_year__in", o.FiscalYearIn)
	setComma(q, "subfunction_code__in", o.SubfunctionCodeIn)
	setIfNotEmpty(q, "bureau_name__icontains", o.BureauNameContains)
	for _, m := range []struct{ key, exact, gte, lte string }{
		{"requested_ba", o.RequestedBA, o.RequestedBAGte, o.RequestedBALte},
		{"enacted_ba", o.EnactedBA, o.EnactedBAGte, o.EnactedBALte},
		{"enacted_ba_yoy_pct", o.EnactedBAYoYPct, o.EnactedBAYoYPctGte, o.EnactedBAYoYPctLte},
		{"enacted_ba_5yr_cagr", o.EnactedBA5yrCAGR, o.EnactedBA5yrCAGRGte, o.EnactedBA5yrCAGRLte},
		{"ba_growth_next_year_pct", o.BAGrowthNextYearPct, o.BAGrowthNextYearPctGte, o.BAGrowthNextYearPctLte},
		{"apportioned", o.Apportioned, o.ApportionedGte, o.ApportionedLte},
		{"apportioned_to_enacted_pct", o.ApportionedToEnactedPct, o.ApportionedToEnactedPctGte, o.ApportionedToEnactedPctLte},
		{"apportioned_to_enacted_pct_capped", o.ApportionedToEnactedPctCapped, o.ApportionedToEnactedPctCappedGte, o.ApportionedToEnactedPctCappedLte},
		{"obligated_total", o.ObligatedTotal, o.ObligatedTotalGte, o.ObligatedTotalLte},
		{"obligated_yoy_pct", o.ObligatedYoYPct, o.ObligatedYoYPctGte, o.ObligatedYoYPctLte},
		{"obligated_to_apportioned_pct", o.ObligatedToApportionedPct, o.ObligatedToApportionedPctGte, o.ObligatedToApportionedPctLte},
		{"obligated_to_apportioned_pct_capped", o.ObligatedToApportionedPctCapped, o.ObligatedToApportionedPctCappedGte, o.ObligatedToApportionedPctCappedLte},
		{"obligated_to_enacted_pct", o.ObligatedToEnactedPct, o.ObligatedToEnactedPctGte, o.ObligatedToEnactedPctLte},
		{"obligated_to_enacted_pct_capped", o.ObligatedToEnactedPctCapped, o.ObligatedToEnactedPctCappedGte, o.ObligatedToEnactedPctCappedLte},
		{"outlayed_total", o.OutlayedTotal, o.OutlayedTotalGte, o.OutlayedTotalLte},
		{"outlayed_to_obligated_pct", o.OutlayedToObligatedPct, o.OutlayedToObligatedPctGte, o.OutlayedToObligatedPctLte},
		{"outlayed_to_obligated_pct_capped", o.OutlayedToObligatedPctCapped, o.OutlayedToObligatedPctCappedGte, o.OutlayedToObligatedPctCappedLte},
		{"unobligated_balance", o.UnobligatedBalance, o.UnobligatedBalanceGte, o.UnobligatedBalanceLte},
		{"unobligated_pct", o.UnobligatedPct, o.UnobligatedPctGte, o.UnobligatedPctLte},
		{"contract_obligated", o.ContractObligated, o.ContractObligatedGte, o.ContractObligatedLte},
		{"contract_outlayed", o.ContractOutlayed, o.ContractOutlayedGte, o.ContractOutlayedLte},
		{"contract_share_of_obligated_capped", o.ContractShareOfObligatedCapped, o.ContractShareOfObligatedCappedGte, o.ContractShareOfObligatedCappedLte},
		{"assistance_obligated", o.AssistanceObligated, o.AssistanceObligatedGte, o.AssistanceObligatedLte},
		{"assistance_outlayed", o.AssistanceOutlayed, o.AssistanceOutlayedGte, o.AssistanceOutlayedLte},
		{"actual_vs_requested_contract", o.ActualVsRequestedContract, o.ActualVsRequestedContractGte, o.ActualVsRequestedContractLte},
		{"actual_vs_requested_contract_capped", o.ActualVsRequestedContractCapped, o.ActualVsRequestedContractCappedGte, o.ActualVsRequestedContractCappedLte},
	} {
		setIfNotEmpty(q, m.key, m.exact)
		setIfNotEmpty(q, m.key+"__gte", m.gte)
		setIfNotEmpty(q, m.key+"__lte", m.lte)
	}
	setPipe(q, "agency", o.Agency)
	setIfNotEmpty(q, "search", o.Search)
	setComma(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, "", err
	}
	return q, preset, nil
}

// ListBudgetAccounts queries /api/budget/accounts/.
func (c *Client) ListBudgetAccounts(ctx context.Context, opts *ListBudgetAccountsOptions) (*PaginatedResponse[BudgetAccountRecord], error) {
	q, preset, err := opts.toQuery(pageRoute(ShapeBudgetAccountsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[BudgetAccountRecord](ctx, c, "/api/budget/accounts/", q, preset)
}

// IterateBudgetAccounts walks every budget-account row matching opts.
func (c *Client) IterateBudgetAccounts(ctx context.Context, opts *ListBudgetAccountsOptions) *Iterator[BudgetAccountRecord] {
	return iterate(ctx, opts, c.ListBudgetAccounts)
}

// GetBudgetAccount fetches one account-year by its numeric id (/api/budget/accounts/{id}/).
func (c *Client) GetBudgetAccount(ctx context.Context, id string, opts *GetEntityOptions) (*BudgetAccountRecord, error) {
	if id == "" {
		return nil, &ValidationError{&APIError{Message: "budget account id is required"}}
	}
	return getShaped[*BudgetAccountRecord](ctx, c, "/api/budget/accounts/"+pathEscape(id)+"/", opts, ShapeBudgetAccountsMinimal)
}

// BudgetAccountQuartersOptions controls GetBudgetAccountQuarters.
//
// The route takes page, limit and one narrowing filter; its rows are fixed rather than shape-driven.
type BudgetAccountQuartersOptions struct {
	PageOptions

	// TAS narrows the rows to a single Treasury Account Symbol.
	// Omit it to get every TAS that rolls up under the federal account.
	TAS string
}

func (o *BudgetAccountQuartersOptions) toQuery() url.Values {
	if o == nil {
		o = &BudgetAccountQuartersOptions{}
	}
	q := o.query(defaultPageSize)
	setIfNotEmpty(q, "tas", o.TAS)
	return q
}

// BudgetAccountPage is one page of an account-year's quarters or recipients, with the account-year the API names beside the rows.
type BudgetAccountPage[T any] struct {
	PaginatedResponse[T]
	FederalAccountSymbol *string `json:"federal_account_symbol,omitempty"`
	FiscalYear           *int    `json:"fiscal_year,omitempty"`
}

func listBudgetAccountPage[T any](ctx context.Context, c *Client, path string, q url.Values) (*BudgetAccountPage[T], error) {
	page, raw, err := listRaw[T](ctx, c, path, q, "")
	if err != nil {
		return nil, err
	}
	head, err := decodePageHead(raw)
	if err != nil {
		return nil, err
	}
	return &BudgetAccountPage[T]{PaginatedResponse: *page, FederalAccountSymbol: head.FederalAccountSymbol, FiscalYear: head.FiscalYear}, nil
}

// BudgetAccountQuarter is one TAS-quarter of an account-year's obligations and outlays, as GetBudgetAccountQuarters returns it.
type BudgetAccountQuarter struct {
	// TAS is the Treasury Account Symbol the row covers; a federal account usually rolls up several.
	TAS     *string `json:"tas,omitempty"`
	Quarter *int    `json:"quarter,omitempty"`
	// Period is the reporting period the source labels the quarter with.
	Period              *string  `json:"period,omitempty"`
	ObligatedQuarterly  *float64 `json:"obligated_quarterly,omitempty"`
	OutlayedQuarterly   *float64 `json:"outlayed_quarterly,omitempty"`
	ObligatedCumulative *float64 `json:"obligated_cumulative,omitempty"`
	OutlayedCumulative  *float64 `json:"outlayed_cumulative,omitempty"`
	// QuarterlySource says how the quarter's flow was derived from the source's cumulative figures.
	QuarterlySource *string `json:"quarterly_source,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (b *BudgetAccountQuarter) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, b) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (b BudgetAccountQuarter) MarshalJSON() ([]byte, error) { return marshalShaped(b) }

// BudgetAccountRecipient is one funding office's contract flow to one recipient in an account-year, as GetBudgetAccountRecipients returns it.
type BudgetAccountRecipient struct {
	// RecipientID is the recipient's UEI, resolvable through GetEntity; Recipient is its resolved name, nil when the UEI has no entity.
	RecipientID *string          `json:"recipient_id,omitempty"`
	Recipient   *BudgetRecipient `json:"recipient,omitempty"`
	// FundingOrganizationID is the funding office's organization UUID, resolvable through GetOrganization; FundingOffice is its resolved hierarchy.
	FundingOrganizationID *string      `json:"funding_organization_id,omitempty"`
	FundingOffice         *AwardOffice `json:"funding_office,omitempty"`
	ContractObligated     *float64     `json:"contract_obligated,omitempty"`
	ContractOutlayed      *float64     `json:"contract_outlayed,omitempty"`
	NContracts            *int         `json:"n_contracts,omitempty"`
	// Contracts holds the row's largest contracts by obligation, at most 10.
	Contracts []BudgetFlowContract `json:"contracts,omitempty"`
	// ContractsTruncated is true when the row had more contracts than Contracts holds; PIIDs then lists every one of them.
	ContractsTruncated *bool    `json:"contracts_truncated,omitempty"`
	PIIDs              []string `json:"piids,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (b *BudgetAccountRecipient) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, b) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (b BudgetAccountRecipient) MarshalJSON() ([]byte, error) { return marshalShaped(b) }

// BudgetRecipient is the recipient a budget flow names, resolved from its UEI.
type BudgetRecipient struct {
	UEI               *string `json:"uei,omitempty"`
	LegalBusinessName *string `json:"legal_business_name,omitempty"`
	DBAName           *string `json:"dba_name,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (b *BudgetRecipient) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, b) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (b BudgetRecipient) MarshalJSON() ([]byte, error) { return marshalShaped(b) }

// BudgetFlowContract is one contract behind a BudgetAccountRecipient or EntityBudgetFlow row, in the minimal shape those routes send rather than a whole ContractRecord.
type BudgetFlowContract struct {
	// Key is the contract's key, resolvable through GetContract.
	Key       *string  `json:"key,omitempty"`
	PIID      *string  `json:"piid,omitempty"`
	AwardDate *Date    `json:"award_date,omitempty"`
	NAICSCode *string  `json:"naics_code,omitempty"`
	PSCCode   *string  `json:"psc_code,omitempty"`
	Obligated *float64 `json:"obligated,omitempty"`
	// PeriodOfPerformance carries StartDate, CurrentEndDate, and UltimateCompletionDate.
	PeriodOfPerformance *AwardPeriodOfPerformance `json:"period_of_performance,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (b *BudgetFlowContract) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, b) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (b BudgetFlowContract) MarshalJSON() ([]byte, error) { return marshalShaped(b) }

// GetBudgetAccountQuarters lists the quarterly TAS-grain obligation and outlay flow for one account-year (/api/budget/accounts/{id}/quarters/).
//
// It returns one row per (TAS, quarter), because a federal account usually rolls up several TAS.
// Coverage starts at FY2021; an earlier account-year returns an empty page.
func (c *Client) GetBudgetAccountQuarters(ctx context.Context, id string, opts *BudgetAccountQuartersOptions) (*BudgetAccountPage[BudgetAccountQuarter], error) {
	if id == "" {
		return nil, &ValidationError{&APIError{Message: "budget account id is required"}}
	}
	return listBudgetAccountPage[BudgetAccountQuarter](ctx, c, "/api/budget/accounts/"+pathEscape(id)+"/quarters/", opts.toQuery())
}

// IterateBudgetAccountQuarters walks every quarter row for the account.
func (c *Client) IterateBudgetAccountQuarters(ctx context.Context, id string, opts *BudgetAccountQuartersOptions) *Iterator[BudgetAccountQuarter] {
	return iterate(ctx, opts, func(ctx context.Context, o *BudgetAccountQuartersOptions) (*PaginatedResponse[BudgetAccountQuarter], error) {
		page, err := c.GetBudgetAccountQuarters(ctx, id, o)
		if err != nil {
			return nil, err
		}
		return &page.PaginatedResponse, nil
	})
}

// BudgetAccountRecipientsOptions controls GetBudgetAccountRecipients.
//
// The route takes page, limit and one narrowing filter; its rows are fixed rather than shape-driven.
type BudgetAccountRecipientsOptions struct {
	PageOptions

	// FundingOrganizationID narrows the rows to one funding office (an organization UUID, resolvable through GetOrganization).
	FundingOrganizationID string
}

func (o *BudgetAccountRecipientsOptions) toQuery() url.Values {
	if o == nil {
		o = &BudgetAccountRecipientsOptions{}
	}
	q := o.query(defaultPageSize)
	setIfNotEmpty(q, "funding_organization_id", o.FundingOrganizationID)
	return q
}

// GetBudgetAccountRecipients lists the funding-office by recipient contract flows for one account-year (/api/budget/accounts/{id}/recipients/), largest contract obligation first.
//
// Contract flows only.
// Each row carries resolved funding_office and recipient objects and a capped contracts list; a row that hits the cap sets contracts_truncated and carries its full piids array.
func (c *Client) GetBudgetAccountRecipients(ctx context.Context, id string, opts *BudgetAccountRecipientsOptions) (*BudgetAccountPage[BudgetAccountRecipient], error) {
	if id == "" {
		return nil, &ValidationError{&APIError{Message: "budget account id is required"}}
	}
	return listBudgetAccountPage[BudgetAccountRecipient](ctx, c, "/api/budget/accounts/"+pathEscape(id)+"/recipients/", opts.toQuery())
}

// IterateBudgetAccountRecipients walks every recipient row for the account.
func (c *Client) IterateBudgetAccountRecipients(ctx context.Context, id string, opts *BudgetAccountRecipientsOptions) *Iterator[BudgetAccountRecipient] {
	return iterate(ctx, opts, func(ctx context.Context, o *BudgetAccountRecipientsOptions) (*PaginatedResponse[BudgetAccountRecipient], error) {
		page, err := c.GetBudgetAccountRecipients(ctx, id, o)
		if err != nil {
			return nil, err
		}
		return &page.PaginatedResponse, nil
	})
}
