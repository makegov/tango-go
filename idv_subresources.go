package tango

import (
	"context"
)

// ListIDVAwards lists task-order awards under a parent IDV
// (/api/idvs/{key}/awards/). Filtering mirrors ListIDVs; pagination is
// cursor-based on the server side.
func (c *Client) ListIDVAwards(ctx context.Context, key string, opts *ListIDVsOptions) (*PaginatedResponse[Record], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "IDV key is required"}}
	}
	return listGeneric[Record](ctx, c, "/api/idvs/"+pathEscape(key)+"/awards/", opts.toQuery(cursorRoute))
}

// ListIDVChildIDVs lists child IDVs nested under a parent IDV
// (/api/idvs/{key}/idvs/). Filtering mirrors ListIDVs.
func (c *Client) ListIDVChildIDVs(ctx context.Context, key string, opts *ListIDVsOptions) (*PaginatedResponse[Record], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "IDV key is required"}}
	}
	return listGeneric[Record](ctx, c, "/api/idvs/"+pathEscape(key)+"/idvs/", opts.toQuery(cursorRoute))
}

// ListIDVTransactions lists the raw transaction history backing an IDV (/api/idvs/{key}/transactions/).
// The route pages with page and limit and takes no filters or shape.
func (c *Client) ListIDVTransactions(ctx context.Context, key string, opts *TransactionsOptions) (*PaginatedResponse[Record], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "IDV key is required"}}
	}
	return listGeneric[Record](ctx, c, "/api/idvs/"+pathEscape(key)+"/transactions/", opts.toQuery())
}

// ListIDVLcats lists Labor Categories (LCATs) under an IDV
// (/api/idvs/{key}/lcats/). Re-uses EntityLcatsOptions because the server
// accepts the same parameter shape on both /entities/{uei}/lcats/ and
// /idvs/{key}/lcats/.
func (c *Client) ListIDVLcats(ctx context.Context, key string, opts *EntityLcatsOptions) (*PaginatedResponse[Record], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "IDV key is required"}}
	}
	return listGeneric[Record](ctx, c, "/api/idvs/"+pathEscape(key)+"/lcats/", opts.toQuery(pageRoute))
}
