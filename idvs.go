package tango

import (
	"context"
	"net/url"
)

// ListIDVsOptions filters /api/idvs/ (Indefinite Delivery Vehicles).
type ListIDVsOptions struct {
	ListOptions

	// Exact asks for an exact Count rather than the API's estimate past 1,000 matches; every page pays for a full count.
	Exact bool

	AwardDate          string
	AwardDateGte       string
	AwardDateLte       string
	AwardingAgency     []string
	FundingAgency      []string
	ExpiringGte        string
	ExpiringLte        string
	FiscalYear         string
	FiscalYearGte      string
	FiscalYearLte      string
	IDVType            string
	LastDateToOrderGte string
	LastDateToOrderLte string
	NAICS              []string
	Ordering           []string
	PIID               string
	// Key matches the award key the detail endpoint takes; several match any of them.
	Key                    []string
	PopStartDateGte        string
	PopStartDateLte        string
	PSC                    []string
	Recipient              string
	Search                 string
	SetAside               []string
	SolicitationIdentifier []string
	// UEI matches the recipient's UEI; several match any of them, up to 500 (Tango API 5.11.0 and later).
	UEI []string
	// CommercialItemAcquisitionProcedures filters by the FPDS commercial item acquisition procedures code, case-insensitive: "A" (commercial products/services), "B" (products or services pursuant to FAR 12.102(f)), "C" (services pursuant to FAR 12.102(g)), "D" (commercial procedures not used) or "E" (DoD Section 803 Commercial Solutions Opening).
	// Several codes match any of them (for example []string{"A", "E"}); an unknown or multi-character code matches nothing. Tango API 5.10.0 and later.
	CommercialItemAcquisitionProcedures []string

	Extra map[string]any
}

func (o *ListIDVsOptions) toQuery(r route) (url.Values, string, error) {
	if o == nil {
		o = &ListIDVsOptions{}
	}
	q := url.Values{}
	preset, err := o.ListOptions.applyTo(q, r)
	if err != nil {
		return nil, "", err
	}
	if o.Exact {
		q.Set("exact", "true")
	}
	setIfNotEmpty(q, "award_date", o.AwardDate)
	setIfNotEmpty(q, "award_date_gte", o.AwardDateGte)
	setIfNotEmpty(q, "award_date_lte", o.AwardDateLte)
	setPipe(q, "awarding_agency", o.AwardingAgency)
	setPipe(q, "funding_agency", o.FundingAgency)
	setIfNotEmpty(q, "expiring_gte", o.ExpiringGte)
	setIfNotEmpty(q, "expiring_lte", o.ExpiringLte)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "fiscal_year_gte", o.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year_lte", o.FiscalYearLte)
	setIfNotEmpty(q, "idv_type", o.IDVType)
	setIfNotEmpty(q, "last_date_to_order_gte", o.LastDateToOrderGte)
	setIfNotEmpty(q, "last_date_to_order_lte", o.LastDateToOrderLte)
	setPipe(q, "naics", o.NAICS)
	setComma(q, "ordering", o.Ordering)
	setIfNotEmpty(q, "piid", o.PIID)
	setPipe(q, "key", o.Key)
	setIfNotEmpty(q, "pop_start_date_gte", o.PopStartDateGte)
	setIfNotEmpty(q, "pop_start_date_lte", o.PopStartDateLte)
	setPipe(q, "psc", o.PSC)
	setIfNotEmpty(q, "recipient", o.Recipient)
	setIfNotEmpty(q, "search", o.Search)
	setPipe(q, "set_aside", o.SetAside)
	setPipe(q, "solicitation_identifier", o.SolicitationIdentifier)
	setPipe(q, "uei", o.UEI)
	setPipe(q, "commercial_item_acquisition_procedures", o.CommercialItemAcquisitionProcedures)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, "", err
	}
	return q, preset, nil
}

// ListIDVs queries /api/idvs/.
func (c *Client) ListIDVs(ctx context.Context, opts *ListIDVsOptions) (*PaginatedResponse[IDVRecord], error) {
	q, preset, err := opts.toQuery(cursorRoute(ShapeIDVsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[IDVRecord](ctx, c, "/api/idvs/", q, preset)
}

// GetIDV fetches a single IDV by key.
func (c *Client) GetIDV(ctx context.Context, key string, opts *GetEntityOptions) (*IDVRecord, error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "IDV key is required"}}
	}
	return getShaped[*IDVRecord](ctx, c, "/api/idvs/"+pathEscape(key)+"/", opts, ShapeIDVsComprehensive)
}

// IterateIDVs walks every IDV matching opts.
func (c *Client) IterateIDVs(ctx context.Context, opts *ListIDVsOptions) *Iterator[IDVRecord] {
	return iterate(ctx, opts, c.ListIDVs)
}
