package tango

import (
	"context"
	"encoding/json"
	"net/url"
)

// ListContractsOptions are the filters and pagination params accepted by
// ListContracts. All fields are optional; embed ListOptions for
// pagination + shape control. SDK-friendly aliases (KeywordSearch,
// RecipientName, NAICSCode, PSCCode, RecipientUEI, SetAsideType) map to
// the canonical API names — passing both prefers the SDK alias to mirror
// the Node/Python SDKs.
type ListContractsOptions struct {
	ListOptions

	// Exact asks for an exact Count rather than the API's estimate past 1,000 matches; every page pays for a full count.
	Exact bool

	// Date / FY / dollar bounds
	AwardDate     string
	AwardDateGte  string
	AwardDateLte  string
	AwardType     string
	FiscalYear    string // accept as string to allow "2024" / "FY24" / range expressions
	FiscalYearGte string
	FiscalYearLte string
	ObligatedGte  string
	ObligatedLte  string

	// Period of performance / expiring
	PopStartDateGte string
	PopStartDateLte string
	PopEndDateGte   string
	PopEndDateLte   string
	ExpiringGte     string
	ExpiringLte     string

	// Agencies / identifiers
	AwardingAgency string
	FundingAgency  string
	PIID           string
	// Key matches the award key the detail endpoint takes; join several with "|".
	Key                    string
	SolicitationIdentifier string
	NAICS                  string
	PSC                    string
	Recipient              string
	// UEI matches the recipient's UEI; join several with "|" for OR, up to 500 (Tango API 5.11.0 and later).
	UEI      string
	SetAside string
	// CommercialItemAcquisitionProcedures filters by the FPDS commercial item acquisition procedures code, case-insensitive: "A" (commercial products/services), "B" (products or services pursuant to FAR 12.102(f)), "C" (services pursuant to FAR 12.102(g)), "D" (commercial procedures not used) or "E" (DoD Section 803 Commercial Solutions Opening).
	// Join codes with "|" for OR (for example "A|E"); an unknown or multi-character code matches nothing. Tango API 5.10.0 and later.
	CommercialItemAcquisitionProcedures string

	// SDK-friendly aliases (mirror Node/Python)
	NAICSCode     string // -> naics
	PSCCode       string // -> psc
	RecipientName string // -> recipient
	RecipientUEI  string // -> uei; accepts several UEIs joined by "|"
	SetAsideType  string // -> set_aside

	// Search + ordering
	Search   string
	Keyword  string // -> search
	Ordering string
	Sort     string // combined with Order -> ordering
	Order    string // "asc" | "desc"

	// Extra is an escape hatch for filter keys not yet first-classed on this struct; an entry replaces a typed param of the same name.
	// Values may be a string, number, bool, or []string (joined with "|"); any other type makes the call return *ValidationError.
	Extra map[string]any
}

func (o *ListContractsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListContractsOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	if o.Exact {
		q.Set("exact", "true")
	}

	setIfNotEmpty(q, "award_date", o.AwardDate)
	setIfNotEmpty(q, "award_date_gte", o.AwardDateGte)
	setIfNotEmpty(q, "award_date_lte", o.AwardDateLte)
	setIfNotEmpty(q, "award_type", o.AwardType)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "fiscal_year_gte", o.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year_lte", o.FiscalYearLte)
	setIfNotEmpty(q, "obligated_gte", o.ObligatedGte)
	setIfNotEmpty(q, "obligated_lte", o.ObligatedLte)
	setIfNotEmpty(q, "pop_start_date_gte", o.PopStartDateGte)
	setIfNotEmpty(q, "pop_start_date_lte", o.PopStartDateLte)
	setIfNotEmpty(q, "pop_end_date_gte", o.PopEndDateGte)
	setIfNotEmpty(q, "pop_end_date_lte", o.PopEndDateLte)
	setIfNotEmpty(q, "expiring_gte", o.ExpiringGte)
	setIfNotEmpty(q, "expiring_lte", o.ExpiringLte)
	setIfNotEmpty(q, "awarding_agency", o.AwardingAgency)
	setIfNotEmpty(q, "funding_agency", o.FundingAgency)
	setIfNotEmpty(q, "piid", o.PIID)
	setIfNotEmpty(q, "key", o.Key)
	setIfNotEmpty(q, "solicitation_identifier", o.SolicitationIdentifier)
	setIfNotEmpty(q, "naics", firstNonEmpty(o.NAICSCode, o.NAICS))
	setIfNotEmpty(q, "psc", firstNonEmpty(o.PSCCode, o.PSC))
	setIfNotEmpty(q, "recipient", firstNonEmpty(o.RecipientName, o.Recipient))
	setIfNotEmpty(q, "uei", firstNonEmpty(o.RecipientUEI, o.UEI))
	setIfNotEmpty(q, "set_aside", firstNonEmpty(o.SetAsideType, o.SetAside))
	setIfNotEmpty(q, "commercial_item_acquisition_procedures", o.CommercialItemAcquisitionProcedures)
	setIfNotEmpty(q, "search", firstNonEmpty(o.Keyword, o.Search))

	if o.Sort != "" {
		prefix := ""
		if o.Order == "desc" {
			prefix = "-"
		}
		q.Set("ordering", prefix+o.Sort)
	} else {
		setIfNotEmpty(q, "ordering", o.Ordering)
	}

	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListContracts queries /api/contracts/.
func (c *Client) ListContracts(ctx context.Context, opts *ListContractsOptions) (*PaginatedResponse[ContractRecord], error) {
	q, err := opts.toQuery(cursorRoute(ShapeContractsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[ContractRecord](ctx, c, "/api/contracts/", q)
}

// IterateContracts returns an Iterator that walks every contract matching
// the given options. The iterator follows ?page= or ?cursor= on the
// server's next URL automatically.
//
// Classic loop:
//
//	it := client.IterateContracts(ctx, &tango.ListContractsOptions{AwardingAgency: "9700"})
//	for it.Next() {
//	    if c := it.Item(); c.PIID != nil {
//	        fmt.Println(*c.PIID)
//	    }
//	}
//	if err := it.Err(); err != nil { return err }
//
// Go 1.23+ range-over-func:
//
//	for c, err := range client.IterateContracts(ctx, opts).Seq() {
//	    if err != nil { return err }
//	    if c.PIID != nil { fmt.Println(*c.PIID) }
//	}
func (c *Client) IterateContracts(ctx context.Context, opts *ListContractsOptions) *Iterator[ContractRecord] {
	if opts == nil {
		opts = &ListContractsOptions{}
	}
	return &Iterator[ContractRecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[ContractRecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListContracts(ctx, &next)
		},
	}
}

// GetContract fetches one contract by its award key (/api/contracts/{key}/).
func (c *Client) GetContract(ctx context.Context, key string, opts *GetEntityOptions) (*ContractRecord, error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "contract key is required"}}
	}
	return getGeneric[*ContractRecord](ctx, c, "/api/contracts/"+pathEscape(key)+"/", opts.toQuery(ShapeContractsMinimal))
}

// ListContractSubawards lists the subawards reported against one prime contract (/api/contracts/{key}/subawards/).
func (c *Client) ListContractSubawards(ctx context.Context, key string, opts *EntitySubawardsOptions) (*PaginatedResponse[SubawardRecord], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "contract key is required"}}
	}
	q, err := opts.toQuery(pageRoute(ShapeSubawardsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[SubawardRecord](ctx, c, "/api/contracts/"+pathEscape(key)+"/subawards/", q)
}

// IterateContractSubawards walks every subaward reported against the contract.
func (c *Client) IterateContractSubawards(ctx context.Context, key string, opts *EntitySubawardsOptions) *Iterator[SubawardRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *EntitySubawardsOptions) (*PaginatedResponse[SubawardRecord], error) {
		return c.ListContractSubawards(ctx, key, o)
	})
}

// ListContractTransactions lists the transaction history behind one contract (/api/contracts/{key}/transactions/).
// The route pages with page and limit and takes no filters or shape.
func (c *Client) ListContractTransactions(ctx context.Context, key string, opts *TransactionsOptions) (*PaginatedResponse[Record], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "contract key is required"}}
	}
	return listGeneric[Record](ctx, c, "/api/contracts/"+pathEscape(key)+"/transactions/", opts.toQuery())
}

// IterateContractTransactions walks the contract's whole transaction history.
func (c *Client) IterateContractTransactions(ctx context.Context, key string, opts *TransactionsOptions) *Iterator[Record] {
	return iterate(ctx, opts, func(ctx context.Context, o *TransactionsOptions) (*PaginatedResponse[Record], error) {
		return c.ListContractTransactions(ctx, key, o)
	})
}

// FiscalYearObligation is one element of an award's obligations_by_fiscal_year expand: the award's obligations in one federal fiscal year.
//
// Both fields are pointers because a shape can name either leaf alone (for example obligations_by_fiscal_year(fiscal_year)).
type FiscalYearObligation struct {
	// FiscalYear is the federal fiscal year (October starts the next one).
	FiscalYear *int `json:"fiscal_year,omitempty"`
	// Obligated is the sum of the award's transaction obligations dated in that year, rounded to cents.
	Obligated *float64 `json:"obligated,omitempty"`

	// Extra captures fields the server adds that aren't in the typed surface yet.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (f *FiscalYearObligation) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, f) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (f FiscalYearObligation) MarshalJSON() ([]byte, error) { return marshalShaped(f) }

// ObligationsByFiscalYear decodes the obligations_by_fiscal_year expand (Tango API 5.11.0) from a raw contract, IDV, OTA, OTIDV, or financial-assistance award Record.
// Request it with a shape such as "key,piid,obligations_by_fiscal_year(fiscal_year,obligated)"; years run oldest first.
//
// It returns nil when the row has no obligations_by_fiscal_year key (a shape that did not name it) or the value is null.
// The value is always null on IDVs and OTIDVs, whose transactions report a running lifetime total rather than each action's obligation, and null on a contract or OTA with no dated transaction.
//
// Deprecated: ContractRecord, IDVRecord, OTARecord, OTIDVRecord, and AssistanceAwardRecord carry this list in their ObligationsByFiscalYear field.
func ObligationsByFiscalYear(row Record) ([]FiscalYearObligation, error) {
	v, ok := row["obligations_by_fiscal_year"]
	if !ok || v == nil {
		return nil, nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	out := []FiscalYearObligation{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}
