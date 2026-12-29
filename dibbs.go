package tango

import (
	"context"
	"net/url"
)

// DLA Internet Bid Board System (DIBBS) — /api/dibbs/rfqs/, /api/dibbs/rfps/ and /api/dibbs/awards/.
//
// Every DIBBS record belongs to the Defense Logistics Agency.
// Whether an RFQ or RFP is open is derived at query time from its closing date, so a solicitation reaching that date changes Open without any write and fires no alert.

// ListDibbsRfqsOptions filters /api/dibbs/rfqs/ — DLA requests for quotation.
type ListDibbsRfqsOptions struct {
	ListOptions

	// Open filters on whether the RFQ still accepts quotes today (its return_by_date has not passed).
	// A pointer so that false is a real filter value rather than an absent one.
	Open *bool

	// Each list filter matches any of its values.
	// FSC is the four-digit Federal Supply Class, the first four digits of the NSN; any other value is a 400.
	NSN             []string
	PartNumber      []string
	FSC             []string
	Solicitation    []string
	PurchaseRequest []string
	// SetAside is "Y" or "N".
	SetAside   []string
	StatusCode []string
	// Organization matches the resolved organization's federal hierarchy key.
	Organization []string

	// These four match what the RFQ's solicitation document names and need a Small plan or above; below it the API returns 403 with code `tier_required`.
	// ApprovedSourceCAGECode and ApprovedPartNumber match the `approved_sources` expand, ReferenceCAGECode the `reference_drawings` expand, and PriorAwardeeCAGECode the `procurement_history` expand.
	ApprovedSourceCAGECode []string
	ApprovedPartNumber     []string
	ReferenceCAGECode      []string
	PriorAwardeeCAGECode   []string

	QuantityMin int
	QuantityMax int

	// Date bounds (wire format: YYYY-MM-DD).
	ReturnByDateAfter  string
	ReturnByDateBefore string
	IssueDateAfter     string
	IssueDateBefore    string

	Search []string
	// Ordering lists sort fields, each one of issue_date, modified, quantity or return_by_date; prefix "-" for descending.
	Ordering []string

	Extra map[string]any
}

func (o *ListDibbsRfqsOptions) toQuery(r route) (url.Values, string, error) {
	if o == nil {
		o = &ListDibbsRfqsOptions{}
	}
	q := url.Values{}
	preset, err := o.ListOptions.applyTo(q, r)
	if err != nil {
		return nil, "", err
	}
	setIfNotNilBool(q, "open", o.Open)
	setPipe(q, "nsn", o.NSN)
	setPipe(q, "part_number", o.PartNumber)
	setPipe(q, "fsc", o.FSC)
	setPipe(q, "solicitation", o.Solicitation)
	setPipe(q, "purchase_request", o.PurchaseRequest)
	setPipe(q, "set_aside", o.SetAside)
	setPipe(q, "status_code", o.StatusCode)
	setPipe(q, "organization", o.Organization)
	setPipe(q, "approved_source_cage_code", o.ApprovedSourceCAGECode)
	setPipe(q, "approved_part_number", o.ApprovedPartNumber)
	setPipe(q, "reference_cage_code", o.ReferenceCAGECode)
	setPipe(q, "prior_awardee_cage_code", o.PriorAwardeeCAGECode)
	setIfNonZeroInt(q, "quantity_min", o.QuantityMin)
	setIfNonZeroInt(q, "quantity_max", o.QuantityMax)
	setIfNotEmpty(q, "return_by_date_after", o.ReturnByDateAfter)
	setIfNotEmpty(q, "return_by_date_before", o.ReturnByDateBefore)
	setIfNotEmpty(q, "issue_date_after", o.IssueDateAfter)
	setIfNotEmpty(q, "issue_date_before", o.IssueDateBefore)
	setPipe(q, "search", o.Search)
	setComma(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, "", err
	}
	return q, preset, nil
}

// ListDibbsRfqs queries /api/dibbs/rfqs/.
// The `details`, `approved_sources`, `reference_drawings`, `procurement_history`, and `text` expands need a Small plan or above; `text` here omits `extracted_text`, which only GetDibbsRfq serves.
func (c *Client) ListDibbsRfqs(ctx context.Context, opts *ListDibbsRfqsOptions) (*PaginatedResponse[DibbsRfqRecord], error) {
	q, preset, err := opts.toQuery(pageRoute(ShapeDibbsRfqsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[DibbsRfqRecord](ctx, c, "/api/dibbs/rfqs/", q, preset)
}

// IterateDibbsRfqs walks every RFQ matching opts.
func (c *Client) IterateDibbsRfqs(ctx context.Context, opts *ListDibbsRfqsOptions) *Iterator[DibbsRfqRecord] {
	return iterate(ctx, opts, c.ListDibbsRfqs)
}

// GetDibbsRfq fetches one RFQ by uuid (/api/dibbs/rfqs/{uuid}/).
// Only this route serves `text(extracted_text)`, the full text of the RFQ's solicitation PDF; ListDibbsRfqs returns 400 for it.
func (c *Client) GetDibbsRfq(ctx context.Context, uuid string, opts *GetEntityOptions) (*DibbsRfqRecord, error) {
	if uuid == "" {
		return nil, &ValidationError{&APIError{Message: "DIBBS RFQ uuid is required"}}
	}
	return getShaped[*DibbsRfqRecord](ctx, c, "/api/dibbs/rfqs/"+pathEscape(uuid)+"/", opts, ShapeDibbsRfqsMinimal)
}

// ListDibbsRfpsOptions filters /api/dibbs/rfps/ — DLA requests for proposal.
type ListDibbsRfpsOptions struct {
	ListOptions

	// Open filters on whether the solicitation still accepts offers today (its closes_date has not passed).
	Open *bool

	// Each list filter matches any of its values.
	// FSC is the four-digit Federal Supply Class, the first four digits of the NSN; any other value is a 400.
	NSN          []string
	PartNumber   []string
	FSC          []string
	Solicitation []string
	BuyerCode    []string
	Organization []string

	// Date bounds (wire format: YYYY-MM-DD).
	IssuedDateAfter  string
	IssuedDateBefore string
	ClosesDateAfter  string
	ClosesDateBefore string

	Search []string
	// Ordering lists sort fields, each one of closes_date, issued_date or modified; prefix "-" for descending.
	Ordering []string

	Extra map[string]any
}

func (o *ListDibbsRfpsOptions) toQuery(r route) (url.Values, string, error) {
	if o == nil {
		o = &ListDibbsRfpsOptions{}
	}
	q := url.Values{}
	preset, err := o.ListOptions.applyTo(q, r)
	if err != nil {
		return nil, "", err
	}
	setIfNotNilBool(q, "open", o.Open)
	setPipe(q, "nsn", o.NSN)
	setPipe(q, "part_number", o.PartNumber)
	setPipe(q, "fsc", o.FSC)
	setPipe(q, "solicitation", o.Solicitation)
	setPipe(q, "buyer_code", o.BuyerCode)
	setPipe(q, "organization", o.Organization)
	setIfNotEmpty(q, "issued_date_after", o.IssuedDateAfter)
	setIfNotEmpty(q, "issued_date_before", o.IssuedDateBefore)
	setIfNotEmpty(q, "closes_date_after", o.ClosesDateAfter)
	setIfNotEmpty(q, "closes_date_before", o.ClosesDateBefore)
	setPipe(q, "search", o.Search)
	setComma(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, "", err
	}
	return q, preset, nil
}

// ListDibbsRfps queries /api/dibbs/rfps/.
func (c *Client) ListDibbsRfps(ctx context.Context, opts *ListDibbsRfpsOptions) (*PaginatedResponse[DibbsRfpRecord], error) {
	q, preset, err := opts.toQuery(pageRoute(ShapeDibbsRfpsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[DibbsRfpRecord](ctx, c, "/api/dibbs/rfps/", q, preset)
}

// IterateDibbsRfps walks every RFP matching opts.
func (c *Client) IterateDibbsRfps(ctx context.Context, opts *ListDibbsRfpsOptions) *Iterator[DibbsRfpRecord] {
	return iterate(ctx, opts, c.ListDibbsRfps)
}

// GetDibbsRfp fetches one RFP by uuid (/api/dibbs/rfps/{uuid}/).
func (c *Client) GetDibbsRfp(ctx context.Context, uuid string, opts *GetEntityOptions) (*DibbsRfpRecord, error) {
	if uuid == "" {
		return nil, &ValidationError{&APIError{Message: "DIBBS RFP uuid is required"}}
	}
	return getShaped[*DibbsRfpRecord](ctx, c, "/api/dibbs/rfps/"+pathEscape(uuid)+"/", opts, ShapeDibbsRfpsMinimal)
}

// ListDibbsAwardsOptions filters /api/dibbs/awards/ — DLA award line items.
//
// Each row is one line item of an order, so order-level money does not sum across rows.
type ListDibbsAwardsOptions struct {
	ListOptions

	// FSC is the four-digit Federal Supply Class, the first four digits of the NSN; any other value is a 400.
	NSN          []string
	PartNumber   []string
	FSC          []string
	Solicitation []string
	// AwardNumber is order-scoped: one award number spans every line item of the order.
	AwardNumber         []string
	DeliveryOrderNumber []string
	PurchaseRequest     []string
	// AwardeeCage is set on every row, whether or not the awardee resolved to a Tango entity.
	AwardeeCage []string
	// Entity matches the UEI of the resolved Tango entity, set only when the awardee's CAGE code matched a registered entity.
	Entity       []string
	Organization []string

	// Date bounds (wire format: YYYY-MM-DD).
	AwardDateAfter   string
	AwardDateBefore  string
	PostedDateAfter  string
	PostedDateBefore string

	// TotalContractPriceMin and TotalContractPriceMax bound the order's total contract price, which repeats on every line item of that order.
	TotalContractPriceMin string
	TotalContractPriceMax string

	Search []string
	// Ordering lists sort fields, each one of award_date, modified, posted_date or total_contract_price; prefix "-" for descending.
	Ordering []string

	Extra map[string]any
}

func (o *ListDibbsAwardsOptions) toQuery(r route) (url.Values, string, error) {
	if o == nil {
		o = &ListDibbsAwardsOptions{}
	}
	q := url.Values{}
	preset, err := o.ListOptions.applyTo(q, r)
	if err != nil {
		return nil, "", err
	}
	setPipe(q, "nsn", o.NSN)
	setPipe(q, "part_number", o.PartNumber)
	setPipe(q, "fsc", o.FSC)
	setPipe(q, "solicitation", o.Solicitation)
	setPipe(q, "award_number", o.AwardNumber)
	setPipe(q, "delivery_order_number", o.DeliveryOrderNumber)
	setPipe(q, "purchase_request", o.PurchaseRequest)
	setPipe(q, "awardee_cage", o.AwardeeCage)
	setPipe(q, "entity", o.Entity)
	setPipe(q, "organization", o.Organization)
	setIfNotEmpty(q, "award_date_after", o.AwardDateAfter)
	setIfNotEmpty(q, "award_date_before", o.AwardDateBefore)
	setIfNotEmpty(q, "posted_date_after", o.PostedDateAfter)
	setIfNotEmpty(q, "posted_date_before", o.PostedDateBefore)
	setIfNotEmpty(q, "total_contract_price_min", o.TotalContractPriceMin)
	setIfNotEmpty(q, "total_contract_price_max", o.TotalContractPriceMax)
	setPipe(q, "search", o.Search)
	setComma(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, "", err
	}
	return q, preset, nil
}

// ListDibbsAwards queries /api/dibbs/awards/.
func (c *Client) ListDibbsAwards(ctx context.Context, opts *ListDibbsAwardsOptions) (*PaginatedResponse[DibbsAwardRecord], error) {
	q, preset, err := opts.toQuery(pageRoute(ShapeDibbsAwardsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[DibbsAwardRecord](ctx, c, "/api/dibbs/awards/", q, preset)
}

// IterateDibbsAwards walks every award line item matching opts.
func (c *Client) IterateDibbsAwards(ctx context.Context, opts *ListDibbsAwardsOptions) *Iterator[DibbsAwardRecord] {
	return iterate(ctx, opts, c.ListDibbsAwards)
}

// GetDibbsAward fetches one award line item by uuid (/api/dibbs/awards/{uuid}/).
func (c *Client) GetDibbsAward(ctx context.Context, uuid string, opts *GetEntityOptions) (*DibbsAwardRecord, error) {
	if uuid == "" {
		return nil, &ValidationError{&APIError{Message: "DIBBS award uuid is required"}}
	}
	return getShaped[*DibbsAwardRecord](ctx, c, "/api/dibbs/awards/"+pathEscape(uuid)+"/", opts, ShapeDibbsAwardsMinimal)
}
