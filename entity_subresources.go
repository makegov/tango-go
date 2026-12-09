package tango

import (
	"context"
	"net/url"
)

// EntitySubresourceOptions controls filtering and shaping for the
// entity sub-resource list endpoints that share a common parameter set:
// /api/entities/{uei}/contracts/, /idvs/, /otas/, /otidvs/.
//
// Mirrors the Node SDK EntitySubresourceOptions interface.
type EntitySubresourceOptions struct {
	ListOptions

	// Joiner is the separator between nested keys when Flat is true; it overrides ListOptions.Joiner and is sent only with Flat.
	Joiner string

	// Ordering is the server-side sort spec. Endpoint-specific allowlist;
	// prefix with "-" for descending.
	Ordering string

	// Search is a free-text search filter where supported by the endpoint.
	Search string

	// Extra forwards arbitrary query params that don't have a typed field.
	Extra map[string]any
}

func (o *EntitySubresourceOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &EntitySubresourceOptions{}
	}
	q := url.Values{}
	lo := o.ListOptions
	if o.Joiner != "" {
		lo.Joiner = o.Joiner
	}
	lo.applyTo(q, r)
	setIfNotEmpty(q, "ordering", o.Ordering)
	setIfNotEmpty(q, "search", o.Search)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// EntitySubawardsOptions filters the subaward sub-resources: /api/entities/{uei}/subawards/ and /api/contracts/{key}/subawards/.
// The subawards endpoints enforce a strict server-side ordering allowlist; pass values through as-is and let the server validate.
type EntitySubawardsOptions struct {
	ListOptions

	AwardKey       string
	PrimeUEI       string
	SubUEI         string
	AwardingAgency string
	FundingAgency  string
	FiscalYear     string
	FiscalYearGte  string
	FiscalYearLte  string
	Recipient      string

	// Ordering must match the subawards endpoint's allowlist (e.g.
	// "last_modified_date" / "-last_modified_date").
	Ordering string

	// Extra forwards arbitrary query params that don't have a typed field.
	Extra map[string]any
}

func (o *EntitySubawardsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &EntitySubawardsOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	setIfNotEmpty(q, "award_key", o.AwardKey)
	setIfNotEmpty(q, "prime_uei", o.PrimeUEI)
	setIfNotEmpty(q, "sub_uei", o.SubUEI)
	setIfNotEmpty(q, "awarding_agency", o.AwardingAgency)
	setIfNotEmpty(q, "funding_agency", o.FundingAgency)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "fiscal_year_gte", o.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year_lte", o.FiscalYearLte)
	setIfNotEmpty(q, "recipient", o.Recipient)
	setIfNotEmpty(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// EntityLcatsOptions filters /api/entities/{uei}/lcats/ and
// /api/idvs/{key}/lcats/. Minimal: pagination + shape + ordering + search.
type EntityLcatsOptions struct {
	ListOptions

	// Ordering is the server-side sort spec.
	Ordering string

	// Search is a free-text search filter.
	Search string

	// Extra forwards arbitrary query params that don't have a typed field.
	Extra map[string]any
}

func (o *EntityLcatsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &EntityLcatsOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	setIfNotEmpty(q, "ordering", o.Ordering)
	setIfNotEmpty(q, "search", o.Search)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// listEntitySubresource implements the shared path/params plumbing for
// the family of /api/entities/{uei}/<segment>/ endpoints that take
// EntitySubresourceOptions.
func listEntitySubresource[T any](ctx context.Context, c *Client, uei, segment, shape string, opts *EntitySubresourceOptions) (*PaginatedResponse[T], error) {
	if uei == "" {
		return nil, &ValidationError{&APIError{Message: "UEI is required"}}
	}
	q, err := opts.toQuery(cursorRoute(shape))
	if err != nil {
		return nil, err
	}
	return listGeneric[T](ctx, c, "/api/entities/"+pathEscape(uei)+"/"+segment+"/", q)
}

// ListEntityContracts lists contracts awarded to an entity
// (/api/entities/{uei}/contracts/).
func (c *Client) ListEntityContracts(ctx context.Context, uei string, opts *EntitySubresourceOptions) (*PaginatedResponse[ContractRecord], error) {
	return listEntitySubresource[ContractRecord](ctx, c, uei, "contracts", ShapeContractsMinimal, opts)
}

// IterateEntityContracts walks every one of the entity's contracts, following the cursor.
func (c *Client) IterateEntityContracts(ctx context.Context, uei string, opts *EntitySubresourceOptions) *Iterator[ContractRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *EntitySubresourceOptions) (*PaginatedResponse[ContractRecord], error) {
		return c.ListEntityContracts(ctx, uei, o)
	})
}

// ListEntityIDVs lists IDVs held by an entity
// (/api/entities/{uei}/idvs/).
func (c *Client) ListEntityIDVs(ctx context.Context, uei string, opts *EntitySubresourceOptions) (*PaginatedResponse[IDVRecord], error) {
	return listEntitySubresource[IDVRecord](ctx, c, uei, "idvs", ShapeIDVsMinimal, opts)
}

// IterateEntityIDVs walks every one of the entity's idvs, following the cursor.
func (c *Client) IterateEntityIDVs(ctx context.Context, uei string, opts *EntitySubresourceOptions) *Iterator[IDVRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *EntitySubresourceOptions) (*PaginatedResponse[IDVRecord], error) {
		return c.ListEntityIDVs(ctx, uei, o)
	})
}

// ListEntityOTAs lists Other Transaction Awards (OTAs) held by an entity
// (/api/entities/{uei}/otas/).
func (c *Client) ListEntityOTAs(ctx context.Context, uei string, opts *EntitySubresourceOptions) (*PaginatedResponse[OTARecord], error) {
	return listEntitySubresource[OTARecord](ctx, c, uei, "otas", ShapeOTAsMinimal, opts)
}

// IterateEntityOTAs walks every one of the entity's otas, following the cursor.
func (c *Client) IterateEntityOTAs(ctx context.Context, uei string, opts *EntitySubresourceOptions) *Iterator[OTARecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *EntitySubresourceOptions) (*PaginatedResponse[OTARecord], error) {
		return c.ListEntityOTAs(ctx, uei, o)
	})
}

// ListEntityOTIDVs lists Other Transaction IDVs (OTIDVs) held by an entity
// (/api/entities/{uei}/otidvs/).
func (c *Client) ListEntityOTIDVs(ctx context.Context, uei string, opts *EntitySubresourceOptions) (*PaginatedResponse[OTIDVRecord], error) {
	return listEntitySubresource[OTIDVRecord](ctx, c, uei, "otidvs", ShapeOTIDVsMinimal, opts)
}

// IterateEntityOTIDVs walks every one of the entity's otidvs, following the cursor.
func (c *Client) IterateEntityOTIDVs(ctx context.Context, uei string, opts *EntitySubresourceOptions) *Iterator[OTIDVRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *EntitySubresourceOptions) (*PaginatedResponse[OTIDVRecord], error) {
		return c.ListEntityOTIDVs(ctx, uei, o)
	})
}

// ListEntitySubawards lists subawards reported against contracts held by
// the given entity (/api/entities/{uei}/subawards/).
func (c *Client) ListEntitySubawards(ctx context.Context, uei string, opts *EntitySubawardsOptions) (*PaginatedResponse[SubawardRecord], error) {
	if uei == "" {
		return nil, &ValidationError{&APIError{Message: "UEI is required"}}
	}
	q, err := opts.toQuery(pageRoute(ShapeSubawardsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[SubawardRecord](ctx, c, "/api/entities/"+pathEscape(uei)+"/subawards/", q)
}

// IterateEntitySubawards walks every subaward reported against the entity's contracts.
func (c *Client) IterateEntitySubawards(ctx context.Context, uei string, opts *EntitySubawardsOptions) *Iterator[SubawardRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *EntitySubawardsOptions) (*PaginatedResponse[SubawardRecord], error) {
		return c.ListEntitySubawards(ctx, uei, o)
	})
}

// ListEntityLcats lists Labor Categories (LCATs) advertised by an entity
// (/api/entities/{uei}/lcats/).
func (c *Client) ListEntityLcats(ctx context.Context, uei string, opts *EntityLcatsOptions) (*PaginatedResponse[LcatRecord], error) {
	if uei == "" {
		return nil, &ValidationError{&APIError{Message: "UEI is required"}}
	}
	q, err := opts.toQuery(pageRoute(""))
	if err != nil {
		return nil, err
	}
	return listGeneric[LcatRecord](ctx, c, "/api/entities/"+pathEscape(uei)+"/lcats/", q)
}

// EntityBudgetFlowsOptions controls GetEntityBudgetFlows.
//
// The route takes page, limit and one narrowing filter; its rows are fixed rather than shape-driven.
type EntityBudgetFlowsOptions struct {
	Page  int
	Limit int

	// FiscalYear narrows the rows to one fiscal year; zero means every year.
	FiscalYear int
}

func (o *EntityBudgetFlowsOptions) setPage(page int, _ string) { o.Page = page }

func (o *EntityBudgetFlowsOptions) toQuery() url.Values {
	if o == nil {
		o = &EntityBudgetFlowsOptions{}
	}
	q := url.Values{}
	setIfNonZeroInt(q, "page", o.Page)
	setLimit(q, "limit", o.Limit, defaultPageSize)
	setIfNonZeroInt(q, "fiscal_year", o.FiscalYear)
	return q
}

// GetEntityBudgetFlows lists the federal accounts that paid an entity, with budget context, largest contract obligation first (/api/entities/{uei}/budget-flows/).
//
// Contract flows only; assistance and grant flows are not in this index.
// Each row carries the account's budget context and a capped contracts list; a row that hits the cap sets contracts_truncated and carries its full piids array.
func (c *Client) GetEntityBudgetFlows(ctx context.Context, uei string, opts *EntityBudgetFlowsOptions) (*PaginatedResponse[Record], error) {
	if uei == "" {
		return nil, &ValidationError{&APIError{Message: "entity UEI is required"}}
	}
	return listGeneric[Record](ctx, c, "/api/entities/"+pathEscape(uei)+"/budget-flows/", opts.toQuery())
}

// IterateEntityBudgetFlows walks every budget-flow row for the entity.
func (c *Client) IterateEntityBudgetFlows(ctx context.Context, uei string, opts *EntityBudgetFlowsOptions) *Iterator[Record] {
	return iterate(ctx, opts, func(ctx context.Context, o *EntityBudgetFlowsOptions) (*PaginatedResponse[Record], error) {
		return c.GetEntityBudgetFlows(ctx, uei, o)
	})
}
