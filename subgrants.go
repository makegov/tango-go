package tango

import (
	"context"
	"net/url"
)

const subgrantsPath = "/api/assistance/subgrants/"

// ListSubgrantsOptions filters the subgrant lists: ListSubgrants, the four per-award lists, and ListEntitySubgrants.
//
// The routes page by page number and return 400 for any param outside this set, so there is no Extra.
// Every route answers 404 until the API turns subgrants on for the deployment.
type ListSubgrantsOptions struct {
	ListOptions

	// AssistanceListing is a case-insensitive substring of the prime award's assistance listings (for example "12.300").
	AssistanceListing string
	// AwardKey is the prime assistance award's key.
	AwardKey string
	// FAIN is the prime award's FAIN, matched case-insensitively.
	FAIN string
	// FiscalYear, FiscalYearGte, and FiscalYearLte filter on the subgrant's fiscal year.
	FiscalYear    string
	FiscalYearGte string
	FiscalYearLte string
	// IncludeRetired, when true, also returns retired subgrant reports, which the lists hide by default.
	IncludeRetired *bool
	// Key is one or more subgrant report UUIDs; join several with "|".
	Key string
	// PrimeAssistanceGroup is the prime award's group: grant, loan, direct_payment, or other; join several with "|".
	PrimeAssistanceGroup string
	// PrimeUEI is the prime recipient's UEI.
	PrimeUEI string
	// Recipient searches for the subgrant recipient by name or identifier; it needs at least 2 characters.
	Recipient string
	// SubUEI is the subgrant recipient's UEI.
	SubUEI string
	// Ordering is "last_modified_date" or "-last_modified_date".
	Ordering string
}

func (o *ListSubgrantsOptions) toQuery(r route) (url.Values, string, error) {
	if o == nil {
		o = &ListSubgrantsOptions{}
	}
	q := url.Values{}
	preset, err := o.ListOptions.applyTo(q, r)
	if err != nil {
		return nil, "", err
	}
	setIfNotEmpty(q, "assistance_listing", o.AssistanceListing)
	setIfNotEmpty(q, "award_key", o.AwardKey)
	setIfNotEmpty(q, "fain", o.FAIN)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "fiscal_year_gte", o.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year_lte", o.FiscalYearLte)
	setIfNotNilBool(q, "include_retired", o.IncludeRetired)
	setIfNotEmpty(q, "key", o.Key)
	setIfNotEmpty(q, "prime_assistance_group", o.PrimeAssistanceGroup)
	setIfNotEmpty(q, "prime_uei", o.PrimeUEI)
	setIfNotEmpty(q, "recipient", o.Recipient)
	setIfNotEmpty(q, "sub_uei", o.SubUEI)
	setIfNotEmpty(q, "ordering", o.Ordering)
	return q, preset, nil
}

func (c *Client) listSubgrants(ctx context.Context, path string, opts *ListSubgrantsOptions) (*PaginatedResponse[SubgrantRecord], error) {
	q, preset, err := opts.toQuery(pageRoute(ShapeSubgrantsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[SubgrantRecord](ctx, c, path, q, preset)
}

// ListSubgrants lists financial-assistance subgrant reports (/api/assistance/subgrants/).
func (c *Client) ListSubgrants(ctx context.Context, opts *ListSubgrantsOptions) (*PaginatedResponse[SubgrantRecord], error) {
	return c.listSubgrants(ctx, subgrantsPath, opts)
}

// IterateSubgrants walks every subgrant report matching opts.
func (c *Client) IterateSubgrants(ctx context.Context, opts *ListSubgrantsOptions) *Iterator[SubgrantRecord] {
	return iterate(ctx, opts, c.ListSubgrants)
}

// GetSubgrant fetches one subgrant report by its UUID (/api/assistance/subgrants/{key}/); a retired report resolves too.
func (c *Client) GetSubgrant(ctx context.Context, key string, opts *GetEntityOptions) (*SubgrantRecord, error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "subgrant key is required"}}
	}
	return getShaped[*SubgrantRecord](ctx, c, subgrantsPath+pathEscape(key)+"/", opts, ShapeSubgrantsMinimal)
}

func (c *Client) listAwardSubgrants(ctx context.Context, path, noun, key string, opts *ListSubgrantsOptions) (*PaginatedResponse[SubgrantRecord], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: noun + " key is required"}}
	}
	return c.listSubgrants(ctx, path+pathEscape(key)+"/subgrants/", opts)
}

func (c *Client) iterateAwardSubgrants(ctx context.Context, path, noun, key string, opts *ListSubgrantsOptions) *Iterator[SubgrantRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *ListSubgrantsOptions) (*PaginatedResponse[SubgrantRecord], error) {
		return c.listAwardSubgrants(ctx, path, noun, key, o)
	})
}

// ListAssistanceGrantSubgrants lists the subgrants under one grant award (/api/assistance/grants/{key}/subgrants/); a retired key resolves.
func (c *Client) ListAssistanceGrantSubgrants(ctx context.Context, key string, opts *ListSubgrantsOptions) (*PaginatedResponse[SubgrantRecord], error) {
	return c.listAwardSubgrants(ctx, assistanceGrantsPath, "assistance grant", key, opts)
}

// IterateAssistanceGrantSubgrants walks every subgrant reported under the grant award.
func (c *Client) IterateAssistanceGrantSubgrants(ctx context.Context, key string, opts *ListSubgrantsOptions) *Iterator[SubgrantRecord] {
	return c.iterateAwardSubgrants(ctx, assistanceGrantsPath, "assistance grant", key, opts)
}

// ListAssistanceLoanSubgrants lists the subgrants reported under one loan award (/api/assistance/loans/{key}/subgrants/).
func (c *Client) ListAssistanceLoanSubgrants(ctx context.Context, key string, opts *ListSubgrantsOptions) (*PaginatedResponse[SubgrantRecord], error) {
	return c.listAwardSubgrants(ctx, assistanceLoansPath, "assistance loan", key, opts)
}

// IterateAssistanceLoanSubgrants walks every subgrant reported under the loan award.
func (c *Client) IterateAssistanceLoanSubgrants(ctx context.Context, key string, opts *ListSubgrantsOptions) *Iterator[SubgrantRecord] {
	return c.iterateAwardSubgrants(ctx, assistanceLoansPath, "assistance loan", key, opts)
}

// ListAssistanceDirectPaymentSubgrants lists the subgrants reported under one direct-payment award (/api/assistance/direct_payments/{key}/subgrants/).
func (c *Client) ListAssistanceDirectPaymentSubgrants(ctx context.Context, key string, opts *ListSubgrantsOptions) (*PaginatedResponse[SubgrantRecord], error) {
	return c.listAwardSubgrants(ctx, assistanceDirectPaymentsPath, "assistance direct payment", key, opts)
}

// IterateAssistanceDirectPaymentSubgrants walks every subgrant reported under the direct-payment award.
func (c *Client) IterateAssistanceDirectPaymentSubgrants(ctx context.Context, key string, opts *ListSubgrantsOptions) *Iterator[SubgrantRecord] {
	return c.iterateAwardSubgrants(ctx, assistanceDirectPaymentsPath, "assistance direct payment", key, opts)
}

// ListAssistanceOtherSubgrants lists the subgrants reported under one other-assistance award (/api/assistance/other/{key}/subgrants/).
func (c *Client) ListAssistanceOtherSubgrants(ctx context.Context, key string, opts *ListSubgrantsOptions) (*PaginatedResponse[SubgrantRecord], error) {
	return c.listAwardSubgrants(ctx, assistanceOtherPath, "assistance other", key, opts)
}

// IterateAssistanceOtherSubgrants walks every subgrant reported under the other-assistance award.
func (c *Client) IterateAssistanceOtherSubgrants(ctx context.Context, key string, opts *ListSubgrantsOptions) *Iterator[SubgrantRecord] {
	return c.iterateAwardSubgrants(ctx, assistanceOtherPath, "assistance other", key, opts)
}

// ListEntitySubgrants lists the subgrants an entity received, by its UEI (/api/entities/{uei}/subgrants/).
func (c *Client) ListEntitySubgrants(ctx context.Context, uei string, opts *ListSubgrantsOptions) (*PaginatedResponse[SubgrantRecord], error) {
	if uei == "" {
		return nil, &ValidationError{&APIError{Message: "UEI is required"}}
	}
	return c.listSubgrants(ctx, "/api/entities/"+pathEscape(uei)+"/subgrants/", opts)
}

// IterateEntitySubgrants walks every subgrant the entity received.
func (c *Client) IterateEntitySubgrants(ctx context.Context, uei string, opts *ListSubgrantsOptions) *Iterator[SubgrantRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *ListSubgrantsOptions) (*PaginatedResponse[SubgrantRecord], error) {
		return c.ListEntitySubgrants(ctx, uei, o)
	})
}
