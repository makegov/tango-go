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
	AwardingAgency     string
	FundingAgency      string
	ExpiringGte        string
	ExpiringLte        string
	FiscalYear         string
	FiscalYearGte      string
	FiscalYearLte      string
	IDVType            string
	LastDateToOrderGte string
	LastDateToOrderLte string
	NAICS              string
	Ordering           string
	PIID               string
	// Key matches the award key the detail endpoint takes; join several with "|".
	Key                    string
	PopStartDateGte        string
	PopStartDateLte        string
	PSC                    string
	Recipient              string
	Search                 string
	SetAside               string
	SolicitationIdentifier string
	// UEI matches the recipient's UEI; join several with "|" for OR, up to 500 (Tango API 5.11.0 and later).
	UEI string
	// CommercialItemAcquisitionProcedures filters by the FPDS commercial item acquisition procedures code, case-insensitive: "A" (commercial products/services), "B" (products or services pursuant to FAR 12.102(f)), "C" (services pursuant to FAR 12.102(g)), "D" (commercial procedures not used) or "E" (DoD Section 803 Commercial Solutions Opening).
	// Join codes with "|" for OR (for example "A|E"); an unknown or multi-character code matches nothing. Tango API 5.10.0 and later.
	CommercialItemAcquisitionProcedures string

	Extra map[string]any
}

func (o *ListIDVsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListIDVsOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	if o.Exact {
		q.Set("exact", "true")
	}
	setIfNotEmpty(q, "award_date", o.AwardDate)
	setIfNotEmpty(q, "award_date_gte", o.AwardDateGte)
	setIfNotEmpty(q, "award_date_lte", o.AwardDateLte)
	setIfNotEmpty(q, "awarding_agency", o.AwardingAgency)
	setIfNotEmpty(q, "funding_agency", o.FundingAgency)
	setIfNotEmpty(q, "expiring_gte", o.ExpiringGte)
	setIfNotEmpty(q, "expiring_lte", o.ExpiringLte)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "fiscal_year_gte", o.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year_lte", o.FiscalYearLte)
	setIfNotEmpty(q, "idv_type", o.IDVType)
	setIfNotEmpty(q, "last_date_to_order_gte", o.LastDateToOrderGte)
	setIfNotEmpty(q, "last_date_to_order_lte", o.LastDateToOrderLte)
	setIfNotEmpty(q, "naics", o.NAICS)
	setIfNotEmpty(q, "ordering", o.Ordering)
	setIfNotEmpty(q, "piid", o.PIID)
	setIfNotEmpty(q, "key", o.Key)
	setIfNotEmpty(q, "pop_start_date_gte", o.PopStartDateGte)
	setIfNotEmpty(q, "pop_start_date_lte", o.PopStartDateLte)
	setIfNotEmpty(q, "psc", o.PSC)
	setIfNotEmpty(q, "recipient", o.Recipient)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "set_aside", o.SetAside)
	setIfNotEmpty(q, "solicitation_identifier", o.SolicitationIdentifier)
	setIfNotEmpty(q, "uei", o.UEI)
	setIfNotEmpty(q, "commercial_item_acquisition_procedures", o.CommercialItemAcquisitionProcedures)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListIDVs queries /api/idvs/.
func (c *Client) ListIDVs(ctx context.Context, opts *ListIDVsOptions) (*PaginatedResponse[IDVRecord], error) {
	q, err := opts.toQuery(cursorRoute(ShapeIDVsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[IDVRecord](ctx, c, "/api/idvs/", q)
}

// GetIDV fetches a single IDV by key.
func (c *Client) GetIDV(ctx context.Context, key string, opts *GetEntityOptions) (*IDVRecord, error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "IDV key is required"}}
	}
	return getGeneric[*IDVRecord](ctx, c, "/api/idvs/"+pathEscape(key)+"/", opts.toQuery(ShapeIDVsComprehensive))
}

// IterateIDVs walks every IDV matching opts.
func (c *Client) IterateIDVs(ctx context.Context, opts *ListIDVsOptions) *Iterator[IDVRecord] {
	if opts == nil {
		opts = &ListIDVsOptions{}
	}
	return &Iterator[IDVRecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[IDVRecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListIDVs(ctx, &next)
		},
	}
}
