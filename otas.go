package tango

import (
	"context"
	"net/url"
)

// ListOTAsOptions filters /api/otas/ (Other Transaction Authority award
// actions). Mirror of the Node `ListOTAsOptions` interface and the Python
// `list_otas` kwargs.
//
// All date / fiscal-year fields are wire-format strings (see the SDK
// design note: dates stay strings to match the API). Empty fields are
// omitted from the request.
type ListOTAsOptions struct {
	ListOptions

	// Joiner is the separator between nested keys when Flat is true (e.g. "." or "__"); it overrides ListOptions.Joiner and is sent only with Flat.
	Joiner string

	// Identifiers + agencies
	AwardingAgency string
	FundingAgency  string
	PIID           string
	// Key matches the award key the detail endpoint takes; join several with "|".
	Key       string
	Recipient string
	// UEI matches the recipient's UEI; join several with "|" for OR, up to 500 (Tango API 5.11.0 and later).
	UEI string

	// Dollar / fiscal-year bounds
	FiscalYear    string
	FiscalYearGte string
	FiscalYearLte string

	// Date bounds
	AwardDate       string
	AwardDateGte    string
	AwardDateLte    string
	ExpiringGte     string
	ExpiringLte     string
	PopStartDateGte string
	PopStartDateLte string
	PopEndDateGte   string
	PopEndDateLte   string

	// Classification
	PSC string

	// Search + ordering
	Search   string
	Ordering string

	// Extra is an escape hatch for filter keys not first-classed here.
	Extra map[string]any
}

func (o *ListOTAsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListOTAsOptions{}
	}
	q := url.Values{}
	lo := o.ListOptions
	if o.Joiner != "" {
		lo.Joiner = o.Joiner
	}
	lo.applyTo(q, r)
	setIfNotEmpty(q, "awarding_agency", o.AwardingAgency)
	setIfNotEmpty(q, "funding_agency", o.FundingAgency)
	setIfNotEmpty(q, "piid", o.PIID)
	setIfNotEmpty(q, "key", o.Key)
	setIfNotEmpty(q, "recipient", o.Recipient)
	setIfNotEmpty(q, "uei", o.UEI)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "fiscal_year_gte", o.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year_lte", o.FiscalYearLte)
	setIfNotEmpty(q, "award_date", o.AwardDate)
	setIfNotEmpty(q, "award_date_gte", o.AwardDateGte)
	setIfNotEmpty(q, "award_date_lte", o.AwardDateLte)
	setIfNotEmpty(q, "expiring_gte", o.ExpiringGte)
	setIfNotEmpty(q, "expiring_lte", o.ExpiringLte)
	setIfNotEmpty(q, "pop_start_date_gte", o.PopStartDateGte)
	setIfNotEmpty(q, "pop_start_date_lte", o.PopStartDateLte)
	setIfNotEmpty(q, "pop_end_date_gte", o.PopEndDateGte)
	setIfNotEmpty(q, "pop_end_date_lte", o.PopEndDateLte)
	setIfNotEmpty(q, "psc", o.PSC)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListOTAs queries /api/otas/ — OTA (Other Transaction Authority) award
// actions.
func (c *Client) ListOTAs(ctx context.Context, opts *ListOTAsOptions) (*PaginatedResponse[OTARecord], error) {
	q, err := opts.toQuery(cursorRoute(ShapeOTAsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[OTARecord](ctx, c, "/api/otas/", q)
}

// IterateOTAs walks every OTA matching opts.
func (c *Client) IterateOTAs(ctx context.Context, opts *ListOTAsOptions) *Iterator[OTARecord] {
	if opts == nil {
		opts = &ListOTAsOptions{}
	}
	return &Iterator[OTARecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[OTARecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListOTAs(ctx, &next)
		},
	}
}

// GetOTA fetches a single OTA by key.
func (c *Client) GetOTA(ctx context.Context, key string, opts *GetEntityOptions) (*OTARecord, error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "OTA key is required"}}
	}
	return getGeneric[*OTARecord](ctx, c, "/api/otas/"+pathEscape(key)+"/", opts.toQuery(ShapeOTAsMinimal))
}

// ListOTIDVsOptions filters /api/otidvs/ (Other Transaction IDV parents).
// Same filter set as ListOTAsOptions per the sibling SDKs.
type ListOTIDVsOptions struct {
	ListOptions

	// Joiner is the separator between nested keys when Flat is true; it overrides ListOptions.Joiner and is sent only with Flat.
	Joiner string

	AwardingAgency string
	FundingAgency  string
	PIID           string
	// Key matches the award key the detail endpoint takes; join several with "|".
	Key       string
	Recipient string
	// UEI matches the recipient's UEI; join several with "|" for OR, up to 500 (Tango API 5.11.0 and later).
	UEI string

	FiscalYear    string
	FiscalYearGte string
	FiscalYearLte string

	AwardDate       string
	AwardDateGte    string
	AwardDateLte    string
	ExpiringGte     string
	ExpiringLte     string
	PopStartDateGte string
	PopStartDateLte string
	PopEndDateGte   string
	PopEndDateLte   string

	PSC string

	Search   string
	Ordering string

	Extra map[string]any
}

func (o *ListOTIDVsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListOTIDVsOptions{}
	}
	q := url.Values{}
	lo := o.ListOptions
	if o.Joiner != "" {
		lo.Joiner = o.Joiner
	}
	lo.applyTo(q, r)
	setIfNotEmpty(q, "awarding_agency", o.AwardingAgency)
	setIfNotEmpty(q, "funding_agency", o.FundingAgency)
	setIfNotEmpty(q, "piid", o.PIID)
	setIfNotEmpty(q, "key", o.Key)
	setIfNotEmpty(q, "recipient", o.Recipient)
	setIfNotEmpty(q, "uei", o.UEI)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "fiscal_year_gte", o.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year_lte", o.FiscalYearLte)
	setIfNotEmpty(q, "award_date", o.AwardDate)
	setIfNotEmpty(q, "award_date_gte", o.AwardDateGte)
	setIfNotEmpty(q, "award_date_lte", o.AwardDateLte)
	setIfNotEmpty(q, "expiring_gte", o.ExpiringGte)
	setIfNotEmpty(q, "expiring_lte", o.ExpiringLte)
	setIfNotEmpty(q, "pop_start_date_gte", o.PopStartDateGte)
	setIfNotEmpty(q, "pop_start_date_lte", o.PopStartDateLte)
	setIfNotEmpty(q, "pop_end_date_gte", o.PopEndDateGte)
	setIfNotEmpty(q, "pop_end_date_lte", o.PopEndDateLte)
	setIfNotEmpty(q, "psc", o.PSC)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListOTIDVs queries /api/otidvs/ — OTIDV parent records.
func (c *Client) ListOTIDVs(ctx context.Context, opts *ListOTIDVsOptions) (*PaginatedResponse[OTIDVRecord], error) {
	q, err := opts.toQuery(cursorRoute(ShapeOTIDVsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[OTIDVRecord](ctx, c, "/api/otidvs/", q)
}

// IterateOTIDVs walks every OTIDV matching opts.
func (c *Client) IterateOTIDVs(ctx context.Context, opts *ListOTIDVsOptions) *Iterator[OTIDVRecord] {
	if opts == nil {
		opts = &ListOTIDVsOptions{}
	}
	return &Iterator[OTIDVRecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[OTIDVRecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListOTIDVs(ctx, &next)
		},
	}
}

// GetOTIDV fetches a single OTIDV by key.
func (c *Client) GetOTIDV(ctx context.Context, key string, opts *GetEntityOptions) (*OTIDVRecord, error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "OTIDV key is required"}}
	}
	return getGeneric[*OTIDVRecord](ctx, c, "/api/otidvs/"+pathEscape(key)+"/", opts.toQuery(ShapeOTIDVsMinimal))
}

// ListOTIDVAwardsOptions filters /api/otidvs/{key}/awards/. Same filter
// shape as ListOTAsOptions per the Node interface.
type ListOTIDVAwardsOptions struct {
	ListOptions

	// Joiner is the separator between nested keys when Flat is true; it overrides ListOptions.Joiner and is sent only with Flat.
	Joiner string

	AwardingAgency string
	FundingAgency  string
	PIID           string
	// Key matches the award key the detail endpoint takes; join several with "|".
	Key       string
	Recipient string
	UEI       string

	FiscalYear    string
	FiscalYearGte string
	FiscalYearLte string

	AwardDate       string
	AwardDateGte    string
	AwardDateLte    string
	ExpiringGte     string
	ExpiringLte     string
	PopStartDateGte string
	PopStartDateLte string
	PopEndDateGte   string
	PopEndDateLte   string

	PSC string

	Search   string
	Ordering string

	Extra map[string]any
}

func (o *ListOTIDVAwardsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListOTIDVAwardsOptions{}
	}
	q := url.Values{}
	lo := o.ListOptions
	if o.Joiner != "" {
		lo.Joiner = o.Joiner
	}
	lo.applyTo(q, r)
	setIfNotEmpty(q, "awarding_agency", o.AwardingAgency)
	setIfNotEmpty(q, "funding_agency", o.FundingAgency)
	setIfNotEmpty(q, "piid", o.PIID)
	setIfNotEmpty(q, "key", o.Key)
	setIfNotEmpty(q, "recipient", o.Recipient)
	setIfNotEmpty(q, "uei", o.UEI)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "fiscal_year_gte", o.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year_lte", o.FiscalYearLte)
	setIfNotEmpty(q, "award_date", o.AwardDate)
	setIfNotEmpty(q, "award_date_gte", o.AwardDateGte)
	setIfNotEmpty(q, "award_date_lte", o.AwardDateLte)
	setIfNotEmpty(q, "expiring_gte", o.ExpiringGte)
	setIfNotEmpty(q, "expiring_lte", o.ExpiringLte)
	setIfNotEmpty(q, "pop_start_date_gte", o.PopStartDateGte)
	setIfNotEmpty(q, "pop_start_date_lte", o.PopStartDateLte)
	setIfNotEmpty(q, "pop_end_date_gte", o.PopEndDateGte)
	setIfNotEmpty(q, "pop_end_date_lte", o.PopEndDateLte)
	setIfNotEmpty(q, "psc", o.PSC)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListOTIDVAwards queries /api/otidvs/{key}/awards/ — the child awards
// under a given OTIDV parent.
func (c *Client) ListOTIDVAwards(ctx context.Context, key string, opts *ListOTIDVAwardsOptions) (*PaginatedResponse[OTARecord], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "OTIDV key is required"}}
	}
	q, err := opts.toQuery(cursorRoute(ShapeContractsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[OTARecord](ctx, c, "/api/otidvs/"+pathEscape(key)+"/awards/", q)
}

// IterateOTIDVAwards walks every child award under the given OTIDV.
func (c *Client) IterateOTIDVAwards(ctx context.Context, key string, opts *ListOTIDVAwardsOptions) *Iterator[OTARecord] {
	if opts == nil {
		opts = &ListOTIDVAwardsOptions{}
	}
	return &Iterator[OTARecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[OTARecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListOTIDVAwards(ctx, key, &next)
		},
	}
}
