package tango

import (
	"context"
	"net/url"
)

// ListGsaElibraryContractsOptions filters /api/gsa_elibrary_contracts/.
// Mirrors the Node `ListGsaElibraryContractsOptions` interface and the
// Python `list_gsa_elibrary_contracts` kwargs.
type ListGsaElibraryContractsOptions struct {
	ListOptions

	Schedule       string
	ContractNumber string
	Key            string
	PIID           string
	UEI            string
	SIN            string
	Search         string
	Ordering       string

	Extra map[string]any
}

func (o *ListGsaElibraryContractsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListGsaElibraryContractsOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	setIfNotEmpty(q, "schedule", o.Schedule)
	setIfNotEmpty(q, "contract_number", o.ContractNumber)
	setIfNotEmpty(q, "key", o.Key)
	setIfNotEmpty(q, "piid", o.PIID)
	setIfNotEmpty(q, "uei", o.UEI)
	setIfNotEmpty(q, "sin", o.SIN)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListGsaElibraryContracts queries /api/gsa_elibrary_contracts/ — GSA
// eLibrary contract listings.
func (c *Client) ListGsaElibraryContracts(ctx context.Context, opts *ListGsaElibraryContractsOptions) (*PaginatedResponse[GsaElibraryContractRecord], error) {
	q, err := opts.toQuery(pageRoute(ShapeGsaElibraryContractsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[GsaElibraryContractRecord](ctx, c, "/api/gsa_elibrary_contracts/", q)
}

// IterateGsaElibraryContracts walks every GSA eLibrary contract matching
// opts.
func (c *Client) IterateGsaElibraryContracts(ctx context.Context, opts *ListGsaElibraryContractsOptions) *Iterator[GsaElibraryContractRecord] {
	if opts == nil {
		opts = &ListGsaElibraryContractsOptions{}
	}
	return &Iterator[GsaElibraryContractRecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[GsaElibraryContractRecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListGsaElibraryContracts(ctx, &next)
		},
	}
}

// GetGsaElibraryContract fetches a single GSA eLibrary contract by UUID.
//
// Note: this is a Python-only method (the Node SDK has no equivalent
// single-record getter). Included here for parity with tango-python.
func (c *Client) GetGsaElibraryContract(ctx context.Context, uuid string, opts *GetEntityOptions) (*GsaElibraryContractRecord, error) {
	if uuid == "" {
		return nil, &ValidationError{&APIError{Message: "GSA eLibrary contract UUID is required"}}
	}
	return getGeneric[*GsaElibraryContractRecord](ctx, c, "/api/gsa_elibrary_contracts/"+pathEscape(uuid)+"/", opts.toQuery(ShapeGsaElibraryContractsMinimal))
}
