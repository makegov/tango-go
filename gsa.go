package tango

import (
	"context"
	"net/url"
)

// ListGsaElibraryContractsOptions filters /api/gsa_elibrary_contracts/.
// Mirrors the Node `ListGsaElibraryContractsOptions` interface and the
// Python `list_gsa_elibrary_contracts` kwargs.
//
// The API lists only active contracts unless Active or Delisted is set; either one replaces that default.
type ListGsaElibraryContractsOptions struct {
	ListOptions

	// Active filters on whether the contract is in force: GSA still lists it and its current option period ends today or later.
	// It is derived at query time, so an option period running out changes it without any write.
	// A pointer so that false is a real filter value rather than an absent one.
	Active *bool

	// Delisted filters on whether GSA has stopped listing the contract on eLibrary.
	Delisted *bool

	Schedule       string
	ContractNumber string
	Key            string
	PIID           string
	UEI            []string
	SIN            []string
	Search         []string
	Ordering       []string

	Extra map[string]any
}

func (o *ListGsaElibraryContractsOptions) toQuery(r route) (url.Values, string, error) {
	if o == nil {
		o = &ListGsaElibraryContractsOptions{}
	}
	q := url.Values{}
	preset, err := o.ListOptions.applyTo(q, r)
	if err != nil {
		return nil, "", err
	}
	setIfNotNilBool(q, "active", o.Active)
	setIfNotNilBool(q, "delisted", o.Delisted)
	setIfNotEmpty(q, "schedule", o.Schedule)
	setIfNotEmpty(q, "contract_number", o.ContractNumber)
	setIfNotEmpty(q, "key", o.Key)
	setIfNotEmpty(q, "piid", o.PIID)
	setPipe(q, "uei", o.UEI)
	setPipe(q, "sin", o.SIN)
	setPipe(q, "search", o.Search)
	setComma(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, "", err
	}
	return q, preset, nil
}

// ListGsaElibraryContracts queries /api/gsa_elibrary_contracts/ — GSA
// eLibrary contract listings.
//
// Only active contracts come back unless opts sets Active or Delisted.
func (c *Client) ListGsaElibraryContracts(ctx context.Context, opts *ListGsaElibraryContractsOptions) (*PaginatedResponse[GsaElibraryContractRecord], error) {
	q, preset, err := opts.toQuery(pageRoute(ShapeGsaElibraryContractsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[GsaElibraryContractRecord](ctx, c, "/api/gsa_elibrary_contracts/", q, preset)
}

// IterateGsaElibraryContracts walks every GSA eLibrary contract matching
// opts.
func (c *Client) IterateGsaElibraryContracts(ctx context.Context, opts *ListGsaElibraryContractsOptions) *Iterator[GsaElibraryContractRecord] {
	return iterate(ctx, opts, c.ListGsaElibraryContracts)
}

// GetGsaElibraryContract fetches a single GSA eLibrary contract by UUID.
//
// It returns the contract whatever its active or listed status.
//
// Note: this is a Python-only method (the Node SDK has no equivalent
// single-record getter). Included here for parity with tango-python.
func (c *Client) GetGsaElibraryContract(ctx context.Context, uuid string, opts *GetEntityOptions) (*GsaElibraryContractRecord, error) {
	if uuid == "" {
		return nil, &ValidationError{&APIError{Message: "GSA eLibrary contract UUID is required"}}
	}
	return getShaped[*GsaElibraryContractRecord](ctx, c, "/api/gsa_elibrary_contracts/"+pathEscape(uuid)+"/", opts, ShapeGsaElibraryContractsMinimal)
}
