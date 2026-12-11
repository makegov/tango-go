package tango

import (
	"context"
	"net/url"
)

// ListAssistanceListings queries /api/assistance_listings/ — the CFDA
// (Catalog of Federal Domestic Assistance) program catalog. Mirrors Node
// `listAssistanceListings` and Python `list_assistance_listings`.
//
// opts may be nil for defaults (server page size).
func (c *Client) ListAssistanceListings(ctx context.Context, opts *ListOptions) (*PaginatedResponse[AssistanceListingRecord], error) {
	q := url.Values{}
	preset, err := opts.applyTo(q, pageRoute(""))
	if err != nil {
		return nil, err
	}
	return listGeneric[AssistanceListingRecord](ctx, c, "/api/assistance_listings/", q, preset)
}

// IterateAssistanceListings walks every assistance listing.
func (c *Client) IterateAssistanceListings(ctx context.Context, opts *ListOptions) *Iterator[AssistanceListingRecord] {
	return iterate(ctx, opts, c.ListAssistanceListings)
}

// GetAssistanceListing fetches a single Assistance Listing (CFDA
// program) by its CFDA number (e.g. "10.001").
func (c *Client) GetAssistanceListing(ctx context.Context, number string, opts *GetEntityOptions) (*AssistanceListingRecord, error) {
	if number == "" {
		return nil, &ValidationError{&APIError{Message: "assistance listing number is required"}}
	}
	return getShaped[*AssistanceListingRecord](ctx, c, "/api/assistance_listings/"+pathEscape(number)+"/", opts, "")
}
