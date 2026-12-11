package tango

import (
	"context"
)

// ListIDVAwards lists the task-order awards under a parent IDV (/api/idvs/{key}/awards/).
// The rows are contracts, so it takes the contract filters (ListContractsOptions), and it pages by cursor.
func (c *Client) ListIDVAwards(ctx context.Context, key string, opts *ListContractsOptions) (*PaginatedResponse[ContractRecord], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "IDV key is required"}}
	}
	q, preset, err := opts.toQuery(cursorRoute(ShapeContractsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[ContractRecord](ctx, c, "/api/idvs/"+pathEscape(key)+"/awards/", q, preset)
}

// IterateIDVAwards walks every task-order award under the IDV, following the cursor.
func (c *Client) IterateIDVAwards(ctx context.Context, key string, opts *ListContractsOptions) *Iterator[ContractRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *ListContractsOptions) (*PaginatedResponse[ContractRecord], error) {
		return c.ListIDVAwards(ctx, key, o)
	})
}

// ListIDVChildIDVs lists child IDVs nested under a parent IDV
// (/api/idvs/{key}/idvs/). Filtering mirrors ListIDVs.
func (c *Client) ListIDVChildIDVs(ctx context.Context, key string, opts *ListIDVsOptions) (*PaginatedResponse[IDVRecord], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "IDV key is required"}}
	}
	q, preset, err := opts.toQuery(cursorRoute(ShapeIDVsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[IDVRecord](ctx, c, "/api/idvs/"+pathEscape(key)+"/idvs/", q, preset)
}

// IterateIDVChildIDVs walks every child IDV under the IDV, following the cursor.
func (c *Client) IterateIDVChildIDVs(ctx context.Context, key string, opts *ListIDVsOptions) *Iterator[IDVRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *ListIDVsOptions) (*PaginatedResponse[IDVRecord], error) {
		return c.ListIDVChildIDVs(ctx, key, o)
	})
}

// ListIDVTransactions lists the transaction history backing an IDV (/api/idvs/{key}/transactions/), each row an AwardTransaction.
// The route pages with page and limit and takes no filters or shape.
func (c *Client) ListIDVTransactions(ctx context.Context, key string, opts *PageOptions) (*PaginatedResponse[AwardTransaction], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "IDV key is required"}}
	}
	return listGeneric[AwardTransaction](ctx, c, "/api/idvs/"+pathEscape(key)+"/transactions/", opts.query(transactionsPageSize), "")
}

// IterateIDVTransactions walks the IDV's whole transaction history.
func (c *Client) IterateIDVTransactions(ctx context.Context, key string, opts *PageOptions) *Iterator[AwardTransaction] {
	return iterate(ctx, opts, func(ctx context.Context, o *PageOptions) (*PaginatedResponse[AwardTransaction], error) {
		return c.ListIDVTransactions(ctx, key, o)
	})
}

// ListIDVLcats lists Labor Categories (LCATs) under an IDV
// (/api/idvs/{key}/lcats/). Re-uses EntityLcatsOptions because the server
// accepts the same parameter shape on both /entities/{uei}/lcats/ and
// /idvs/{key}/lcats/.
func (c *Client) ListIDVLcats(ctx context.Context, key string, opts *EntityLcatsOptions) (*PaginatedResponse[LcatRecord], error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "IDV key is required"}}
	}
	q, preset, err := opts.toQuery(pageRoute(""))
	if err != nil {
		return nil, err
	}
	return listGeneric[LcatRecord](ctx, c, "/api/idvs/"+pathEscape(key)+"/lcats/", q, preset)
}

// IterateIDVLcats walks every labor category attached to the IDV.
func (c *Client) IterateIDVLcats(ctx context.Context, key string, opts *EntityLcatsOptions) *Iterator[LcatRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *EntityLcatsOptions) (*PaginatedResponse[LcatRecord], error) {
		return c.ListIDVLcats(ctx, key, o)
	})
}
