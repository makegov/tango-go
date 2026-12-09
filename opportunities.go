package tango

import (
	"context"
	"encoding/json"
	"net/url"
)

// ListOpportunitiesOptions filters /api/opportunities/.
type ListOpportunitiesOptions struct {
	ListOptions

	// Exact asks for an exact Count rather than the API's estimate past 1,000 matches; every page pays for a full count.
	Exact bool

	Active                 *bool
	Agency                 string
	FirstNoticeDateAfter   string
	FirstNoticeDateBefore  string
	LastNoticeDateAfter    string
	LastNoticeDateBefore   string
	NAICS                  string
	NoticeType             string
	Ordering               string
	PlaceOfPerformance     string
	PSC                    string
	ResponseDeadlineAfter  string
	ResponseDeadlineBefore string
	Search                 string
	SetAside               string
	SolicitationNumber     string
	// OpportunityID matches the identifier the detail endpoint takes; join several with "|".
	OpportunityID string

	// Awarded keeps opportunities that have an award (true) or have none (false), whether the award was posted on the opportunity or linked to it from a separate award notice.
	// It searches every opportunity rather than only active ones. Tango API 5.5.0 and later.
	Awarded *bool
	// AwardeeUEI matches the awardee's UEI, case-insensitive; join several with "|". It searches every opportunity rather than only active ones. Tango API 5.5.0 and later.
	AwardeeUEI string
	// Domain picks which listing to search; the API defaults to "sam" and returns *ValidationError (HTTP 400) for a value it doesn't accept.
	Domain string

	Extra map[string]any
}

func (o *ListOpportunitiesOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListOpportunitiesOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	if o.Exact {
		q.Set("exact", "true")
	}
	setIfNotNilBool(q, "active", o.Active)
	setIfNotEmpty(q, "agency", o.Agency)
	setIfNotEmpty(q, "first_notice_date_after", o.FirstNoticeDateAfter)
	setIfNotEmpty(q, "first_notice_date_before", o.FirstNoticeDateBefore)
	setIfNotEmpty(q, "last_notice_date_after", o.LastNoticeDateAfter)
	setIfNotEmpty(q, "last_notice_date_before", o.LastNoticeDateBefore)
	setIfNotEmpty(q, "naics", o.NAICS)
	setIfNotEmpty(q, "notice_type", o.NoticeType)
	setIfNotEmpty(q, "ordering", o.Ordering)
	setIfNotEmpty(q, "place_of_performance", o.PlaceOfPerformance)
	setIfNotEmpty(q, "psc", o.PSC)
	setIfNotEmpty(q, "response_deadline_after", o.ResponseDeadlineAfter)
	setIfNotEmpty(q, "response_deadline_before", o.ResponseDeadlineBefore)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "set_aside", o.SetAside)
	setIfNotEmpty(q, "opportunity_id", o.OpportunityID)
	setIfNotEmpty(q, "solicitation_number", o.SolicitationNumber)
	setIfNotNilBool(q, "awarded", o.Awarded)
	setIfNotEmpty(q, "awardee_uei", o.AwardeeUEI)
	setIfNotEmpty(q, "domain", o.Domain)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListOpportunities queries /api/opportunities/.
//
// Every row is an OpportunityRecord; the request's domain query parameter decides what the rows hold.
// With no domain (or "sam") each row is a SAM.gov opportunity shaped by Shape, and no row carries a domain key.
// domain=ebuy needs eBuy access (a linked GSA Schedule contract): without it the API returns 403, and where eBuy isn't enabled it returns 400.
// When domain includes "ebuy" the API ignores Shape for every row: eBuy rows carry domain "ebuy" and a fixed set of fields, which OpportunityRecord.AsEbuyOpportunity decodes into an EbuyOpportunity.
// A combined "sam,ebuy" listing returns its SAM rows first, each carrying domain "sam" and the API's full unshaped fields (a notice with no parent opportunity carries notice_id instead of opportunity_id), followed by its eBuy rows.
// A combined listing reports the parts it could not include in this page in UpstreamWarnings, and when it cannot know the total it sends a null count, which Count reports as the number of rows on this page.
func (c *Client) ListOpportunities(ctx context.Context, opts *ListOpportunitiesOptions) (*PaginatedResponse[OpportunityRecord], error) {
	q, err := opts.toQuery(pageRoute(ShapeOpportunitiesMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[OpportunityRecord](ctx, c, "/api/opportunities/", q)
}

// IterateOpportunities walks every opportunity matching opts.
// Its rows follow the same rules as ListOpportunities, so EbuyOpportunityFromRecord picks out the eBuy rows.
func (c *Client) IterateOpportunities(ctx context.Context, opts *ListOpportunitiesOptions) *Iterator[OpportunityRecord] {
	if opts == nil {
		opts = &ListOpportunitiesOptions{}
	}
	return &Iterator[OpportunityRecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[OpportunityRecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListOpportunities(ctx, &next)
		},
	}
}

// EbuyOpportunity is a row of the opportunities list that came from the eBuy listing, which is any row whose domain is "ebuy".
//
// The API does not apply Shape to these rows and always sends every field below; any of them except Domain can be null.
// Decode one from a ListOpportunities or IterateOpportunities row with OpportunityRecord.AsEbuyOpportunity.
type EbuyOpportunity struct {
	// Domain is always "ebuy".
	Domain          string  `json:"domain"`
	RequestID       *string `json:"request_id,omitempty"`
	RequestType     *string `json:"request_type,omitempty"`
	Title           *string `json:"title,omitempty"`
	Description     *string `json:"description,omitempty"`
	SetAsideType    *string `json:"set_aside_type,omitempty"`
	ContractType    *string `json:"contract_type,omitempty"`
	AwardMethod     *string `json:"award_method,omitempty"`
	ReferenceNumber *string `json:"reference_number,omitempty"`
	BuyerName       *string `json:"buyer_name,omitempty"`
	BuyerDepartment *string `json:"buyer_department,omitempty"`
	BuyerAgency     *string `json:"buyer_agency,omitempty"`
	// PostedAt and ClosesAt are ISO 8601 datetimes, kept as the strings the API sent.
	PostedAt *string `json:"posted_at,omitempty"`
	ClosesAt *string `json:"closes_at,omitempty"`

	// Extra holds every key the struct does not name, plus any named key whose value was neither a string nor null, so nothing the API sent is lost.
	// Not serialized on the way out.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes one eBuy row, collecting the keys the struct does not name into Extra.
//
// It shares EbuyOpportunityFromRecord's decoding, so a named field of an unexpected type lands in Extra rather than failing the decode.
func (o *EbuyOpportunity) UnmarshalJSON(data []byte) error {
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	*o = ebuyOpportunityFromMap(m)
	return nil
}

// EbuyOpportunityFromRecord decodes a raw opportunities-list Record into an EbuyOpportunity.
//
// ok is false when the row's domain is not "ebuy", which is every SAM row.
// It never fails on an eBuy row: a field whose value is neither a string nor null is kept in Extra.
func EbuyOpportunityFromRecord(r Record) (opp EbuyOpportunity, ok bool) {
	if domain, _ := r["domain"].(string); domain != "ebuy" {
		return EbuyOpportunity{}, false
	}
	return ebuyOpportunityFromMap(r), true
}

func ebuyOpportunityFromMap(m map[string]any) EbuyOpportunity {
	out := EbuyOpportunity{}
	named := map[string]**string{
		"request_id":       &out.RequestID,
		"request_type":     &out.RequestType,
		"title":            &out.Title,
		"description":      &out.Description,
		"set_aside_type":   &out.SetAsideType,
		"contract_type":    &out.ContractType,
		"award_method":     &out.AwardMethod,
		"reference_number": &out.ReferenceNumber,
		"buyer_name":       &out.BuyerName,
		"buyer_department": &out.BuyerDepartment,
		"buyer_agency":     &out.BuyerAgency,
		"posted_at":        &out.PostedAt,
		"closes_at":        &out.ClosesAt,
	}
	for k, v := range m {
		s, isString := v.(string)
		if k == "domain" && (isString || v == nil) {
			out.Domain = s
			continue
		}
		if dst, ok := named[k]; ok && (isString || v == nil) {
			if isString {
				*dst = &s
			}
			continue
		}
		if out.Extra == nil {
			out.Extra = map[string]any{}
		}
		out.Extra[k] = v
	}
	return out
}

// ListNoticesOptions filters /api/notices/. The notices viewset rejects
// every ?ordering= value, so it isn't exposed here (mirrors Python/Node).
type ListNoticesOptions struct {
	ListOptions

	// Exact asks for an exact Count rather than the API's estimate past 1,000 matches; every page pays for a full count.
	Exact bool

	Active                 *bool
	Agency                 string
	NAICS                  string
	NoticeType             string
	PostedDateAfter        string
	PostedDateBefore       string
	PSC                    string
	ResponseDeadlineAfter  string
	ResponseDeadlineBefore string
	Search                 string
	SetAside               string
	SolicitationNumber     string

	// NoticeID is not sent: /api/notices/ has no notice_id filter, and the API returns 400 for a query param it doesn't read. Fetch one notice with GetNotice.
	//
	// Deprecated: ignored; removed in the next major version.
	NoticeID string
	// Department is not sent: /api/notices/ has no department filter, and the API returns 400 for a query param it doesn't read. Use Agency, which resolves a department's name, code, or abbreviation.
	//
	// Deprecated: ignored; removed in the next major version.
	Department string
	// Office is not sent: /api/notices/ has no office filter, and the API returns 400 for a query param it doesn't read. Use Agency with the office's organization UUID.
	//
	// Deprecated: ignored; removed in the next major version.
	Office string

	Extra map[string]any
}

func (o *ListNoticesOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListNoticesOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	if o.Exact {
		q.Set("exact", "true")
	}
	setIfNotNilBool(q, "active", o.Active)
	setIfNotEmpty(q, "agency", o.Agency)
	setIfNotEmpty(q, "naics", o.NAICS)
	setIfNotEmpty(q, "notice_type", o.NoticeType)
	setIfNotEmpty(q, "posted_date_after", o.PostedDateAfter)
	setIfNotEmpty(q, "posted_date_before", o.PostedDateBefore)
	setIfNotEmpty(q, "psc", o.PSC)
	setIfNotEmpty(q, "response_deadline_after", o.ResponseDeadlineAfter)
	setIfNotEmpty(q, "response_deadline_before", o.ResponseDeadlineBefore)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "set_aside", o.SetAside)
	setIfNotEmpty(q, "solicitation_number", o.SolicitationNumber)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListNotices queries /api/notices/.
func (c *Client) ListNotices(ctx context.Context, opts *ListNoticesOptions) (*PaginatedResponse[NoticeRecord], error) {
	q, err := opts.toQuery(pageRoute(ShapeNoticesMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[NoticeRecord](ctx, c, "/api/notices/", q)
}

// ListForecastsOptions filters /api/forecasts/.
type ListForecastsOptions struct {
	ListOptions

	Agency          string
	AwardDateAfter  string
	AwardDateBefore string
	FiscalYear      string
	FiscalYearGte   string
	FiscalYearLte   string
	ModifiedAfter   string
	ModifiedBefore  string
	NAICSCode       string
	NAICSStartsWith string
	Ordering        string
	Search          string
	SourceSystem    string
	Status          string

	// ID matches the forecast id the detail endpoint takes; join several with "|".
	ID string

	Extra map[string]any
}

func (o *ListForecastsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListForecastsOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	setIfNotEmpty(q, "agency", o.Agency)
	setIfNotEmpty(q, "award_date_after", o.AwardDateAfter)
	setIfNotEmpty(q, "award_date_before", o.AwardDateBefore)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "fiscal_year_gte", o.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year_lte", o.FiscalYearLte)
	setIfNotEmpty(q, "modified_after", o.ModifiedAfter)
	setIfNotEmpty(q, "modified_before", o.ModifiedBefore)
	setIfNotEmpty(q, "naics_code", o.NAICSCode)
	setIfNotEmpty(q, "naics_starts_with", o.NAICSStartsWith)
	setIfNotEmpty(q, "ordering", o.Ordering)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "source_system", o.SourceSystem)
	setIfNotEmpty(q, "id", o.ID)
	setIfNotEmpty(q, "status", o.Status)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListForecasts queries /api/forecasts/.
func (c *Client) ListForecasts(ctx context.Context, opts *ListForecastsOptions) (*PaginatedResponse[ForecastRecord], error) {
	q, err := opts.toQuery(pageRoute(ShapeForecastsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[ForecastRecord](ctx, c, "/api/forecasts/", q)
}

// ListGrantsOptions filters /api/grants/.
type ListGrantsOptions struct {
	ListOptions

	Agency             string
	ApplicantTypes     string
	CFDANumber         string
	GrantID            string
	FundingCategories  string
	FundingInstruments string
	OpportunityNumber  string
	Ordering           string
	PostedDateAfter    string
	PostedDateBefore   string
	ResponseDateAfter  string
	ResponseDateBefore string
	Search             string
	Status             string

	Extra map[string]any
}

func (o *ListGrantsOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListGrantsOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	setIfNotEmpty(q, "agency", o.Agency)
	setIfNotEmpty(q, "applicant_types", o.ApplicantTypes)
	setIfNotEmpty(q, "cfda_number", o.CFDANumber)
	setIfNotEmpty(q, "grant_id", o.GrantID)
	setIfNotEmpty(q, "funding_categories", o.FundingCategories)
	setIfNotEmpty(q, "funding_instruments", o.FundingInstruments)
	setIfNotEmpty(q, "opportunity_number", o.OpportunityNumber)
	setIfNotEmpty(q, "ordering", o.Ordering)
	setIfNotEmpty(q, "posted_date_after", o.PostedDateAfter)
	setIfNotEmpty(q, "posted_date_before", o.PostedDateBefore)
	setIfNotEmpty(q, "response_date_after", o.ResponseDateAfter)
	setIfNotEmpty(q, "response_date_before", o.ResponseDateBefore)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "status", o.Status)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListGrants queries /api/grants/.
func (c *Client) ListGrants(ctx context.Context, opts *ListGrantsOptions) (*PaginatedResponse[GrantRecord], error) {
	q, err := opts.toQuery(pageRoute(ShapeGrantsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[GrantRecord](ctx, c, "/api/grants/", q)
}

// IterateNotices walks every notice matching opts.
func (c *Client) IterateNotices(ctx context.Context, opts *ListNoticesOptions) *Iterator[NoticeRecord] {
	if opts == nil {
		opts = &ListNoticesOptions{}
	}
	return &Iterator[NoticeRecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[NoticeRecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListNotices(ctx, &next)
		},
	}
}

// IterateForecasts walks every forecast matching opts.
func (c *Client) IterateForecasts(ctx context.Context, opts *ListForecastsOptions) *Iterator[ForecastRecord] {
	if opts == nil {
		opts = &ListForecastsOptions{}
	}
	return &Iterator[ForecastRecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[ForecastRecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListForecasts(ctx, &next)
		},
	}
}

// IterateGrants walks every grant matching opts.
func (c *Client) IterateGrants(ctx context.Context, opts *ListGrantsOptions) *Iterator[GrantRecord] {
	if opts == nil {
		opts = &ListGrantsOptions{}
	}
	return &Iterator[GrantRecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[GrantRecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListGrants(ctx, &next)
		},
	}
}

// GetOpportunity fetches a single opportunity by its identifier
// (/api/opportunities/{opportunity_id}/).
func (c *Client) GetOpportunity(ctx context.Context, opportunityID string, opts *GetEntityOptions) (*OpportunityRecord, error) {
	if opportunityID == "" {
		return nil, &ValidationError{&APIError{Message: "opportunity_id is required"}}
	}
	return getGeneric[*OpportunityRecord](ctx, c, "/api/opportunities/"+pathEscape(opportunityID)+"/", opts.toQuery(ShapeOpportunitiesMinimal))
}

// GetNotice fetches a single notice by its identifier
// (/api/notices/{notice_id}/).
func (c *Client) GetNotice(ctx context.Context, noticeID string, opts *GetEntityOptions) (*NoticeRecord, error) {
	if noticeID == "" {
		return nil, &ValidationError{&APIError{Message: "notice_id is required"}}
	}
	return getGeneric[*NoticeRecord](ctx, c, "/api/notices/"+pathEscape(noticeID)+"/", opts.toQuery(ShapeNoticesMinimal))
}

// GetForecast fetches a single procurement forecast by its identifier
// (/api/forecasts/{id}/).
func (c *Client) GetForecast(ctx context.Context, id string, opts *GetEntityOptions) (*ForecastRecord, error) {
	if id == "" {
		return nil, &ValidationError{&APIError{Message: "forecast id is required"}}
	}
	return getGeneric[*ForecastRecord](ctx, c, "/api/forecasts/"+pathEscape(id)+"/", opts.toQuery(ShapeForecastsMinimal))
}

// GetGrant fetches a single grant opportunity by its identifier
// (/api/grants/{grant_id}/).
func (c *Client) GetGrant(ctx context.Context, grantID string, opts *GetEntityOptions) (*GrantRecord, error) {
	if grantID == "" {
		return nil, &ValidationError{&APIError{Message: "grant_id is required"}}
	}
	return getGeneric[*GrantRecord](ctx, c, "/api/grants/"+pathEscape(grantID)+"/", opts.toQuery(ShapeGrantsMinimal))
}
