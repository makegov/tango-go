package tango

import (
	"context"
	"net/url"
)

// ListOfficesOptions filters /api/offices/. Embeds ListOptions for
// pagination + shape control; adds a Search knob to full-text-search
// office names and codes.
type ListOfficesOptions struct {
	ListOptions

	// Search is a free-text query matched against office name + code.
	Search []string
}

// ListOffices queries /api/offices/ — the canonical list of federal
// contracting offices (FPDS-NG hierarchy). Mirrors Node `listOffices`
// and Python `list_offices`.
func (c *Client) ListOffices(ctx context.Context, opts *ListOfficesOptions) (*PaginatedResponse[OfficeRecord], error) {
	if opts == nil {
		opts = &ListOfficesOptions{}
	}
	q := url.Values{}
	preset, err := opts.ListOptions.applyTo(q, pageRoute(""))
	if err != nil {
		return nil, err
	}
	setPipe(q, "search", opts.Search)
	return listGeneric[OfficeRecord](ctx, c, "/api/offices/", q, preset)
}

// IterateOffices walks every office matching opts.
func (c *Client) IterateOffices(ctx context.Context, opts *ListOfficesOptions) *Iterator[OfficeRecord] {
	return iterate(ctx, opts, c.ListOffices)
}

// GetOffice fetches a single office by its FPDS-NG office code; opts shapes the response, and nil sends the API's default shape.
func (c *Client) GetOffice(ctx context.Context, code string, opts *GetEntityOptions) (*OfficeRecord, error) {
	if code == "" {
		return nil, &ValidationError{&APIError{Message: "office code is required"}}
	}
	return getShaped[*OfficeRecord](ctx, c, "/api/offices/"+pathEscape(code)+"/", opts, "")
}
