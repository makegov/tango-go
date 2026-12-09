package tango

import (
	"context"
	"net/url"
)

// AgencyContractsOptions controls filtering and shaping for the agency
// contract sub-resource endpoints:
// /api/agencies/{code}/contracts/awarding/ and
// /api/agencies/{code}/contracts/funding/.
//
// Mirrors the Node SDK AgencyContractsOptions interface.
type AgencyContractsOptions struct {
	ListOptions

	// Joiner is the separator between nested keys when Flat is true; it overrides ListOptions.Joiner and is sent only with Flat.
	Joiner string

	// Ordering is the server-side sort spec. Endpoint-specific allowlist;
	// prefix with "-" for descending.
	Ordering string

	// Search is a free-text search filter.
	Search string

	// Extra forwards arbitrary query params that don't have a typed field.
	Extra map[string]any
}

func (o *AgencyContractsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &AgencyContractsOptions{}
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

// listAgencyContracts implements the shared plumbing for the
// /api/agencies/{code}/contracts/{which}/ endpoint family. "which" is
// "awarding" or "funding".
func (c *Client) listAgencyContracts(ctx context.Context, code, which string, opts *AgencyContractsOptions) (*PaginatedResponse[ContractRecord], error) {
	if code == "" {
		return nil, &ValidationError{&APIError{Message: "agency code is required"}}
	}
	q, err := opts.toQuery(cursorRoute(ShapeContractsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[ContractRecord](ctx, c, "/api/agencies/"+pathEscape(code)+"/contracts/"+which+"/", q)
}

// ListAgencyAwardingContracts lists contracts where the given agency is
// the awarding agency (/api/agencies/{code}/contracts/awarding/).
func (c *Client) ListAgencyAwardingContracts(ctx context.Context, code string, opts *AgencyContractsOptions) (*PaginatedResponse[ContractRecord], error) {
	return c.listAgencyContracts(ctx, code, "awarding", opts)
}

// ListAgencyFundingContracts lists contracts where the given agency is
// the funding agency (/api/agencies/{code}/contracts/funding/).
func (c *Client) ListAgencyFundingContracts(ctx context.Context, code string, opts *AgencyContractsOptions) (*PaginatedResponse[ContractRecord], error) {
	return c.listAgencyContracts(ctx, code, "funding", opts)
}

// IterateAgencyAwardingContracts walks every contract the agency awarded, following the cursor.
func (c *Client) IterateAgencyAwardingContracts(ctx context.Context, code string, opts *AgencyContractsOptions) *Iterator[ContractRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *AgencyContractsOptions) (*PaginatedResponse[ContractRecord], error) {
		return c.ListAgencyAwardingContracts(ctx, code, o)
	})
}

// IterateAgencyFundingContracts walks every contract the agency funded, following the cursor.
func (c *Client) IterateAgencyFundingContracts(ctx context.Context, code string, opts *AgencyContractsOptions) *Iterator[ContractRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *AgencyContractsOptions) (*PaginatedResponse[ContractRecord], error) {
		return c.ListAgencyFundingContracts(ctx, code, o)
	})
}
