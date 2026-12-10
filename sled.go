package tango

import (
	"context"
	"encoding/json"
	"net/url"
	"time"
)

// State, local and education (SLED) procurement — /api/sled/opportunities/ and
// /api/sled/forecasts/. Solicitations that never appear on SAM.gov because they
// were never federal.
//
// Beta: coverage is partial and grows one jurisdiction at a time. There is no
// national SLED feed, so a thin per-state result is at least as likely to be a
// portal Tango does not read as a quiet market — GetSledCoverage answers that.
//
// This data does not join to the federal data. There is no UEI, no PIID, no
// agency-hierarchy key and no NAICS/PSC crosswalk; the organization expand here
// is three strings, not the federal 7-key office payload.

// ListSledOpportunitiesOptions filters /api/sled/opportunities/. Mirrors the
// Python `list_sled_opportunities` kwargs and the Node
// `ListSledOpportunitiesOptions` interface.
//
// Two things behave unlike the federal endpoints.
//
// Leaving both Status and Active unset returns open solicitations only — the API
// defaults the list to status=open, because only about a fifth of the corpus is
// open and portals drop a closed solicitation rather than restating it. Set
// Status explicitly to page the whole corpus. GetSledOpportunity returns a
// solicitation whatever its status.
//
// Status is Tango-derived liveness, refreshed every fifteen minutes. The
// portal's own word is served as source_status, is frozen at last capture, and
// is not filterable — most of what it calls open already has a passed deadline.
type ListSledOpportunitiesOptions struct {
	ListOptions

	// State is a two-letter state or territory code; several match any of them.
	State []string

	// Jurisdiction is the level of government: "state", "local", "education",
	// or "unknown" for the aggregator rows that cannot tell state from local.
	Jurisdiction []string

	// Status is "open", "closed", "awarded", "cancelled" or "unknown". With
	// Active also unset the API returns open only; "unknown" is hidden by that
	// default and reachable with "open|unknown".
	Status []string

	// Active is sugar for federal-shaped callers: true is status=open, false is
	// its complement (so it includes "unknown"). A pointer so that false is a
	// real filter value rather than an absent one.
	Active *bool

	// Agency is a substring match on the buyer's published text (min 2
	// characters). No code resolution behind it — state agencies have no entry
	// in the federal organization tree.
	Agency []string

	// SolicitationNumber is the number a human would quote. Null on roughly a
	// third of the corpus, where the portal publishes none.
	SolicitationNumber []string

	// SolicitationType is "rfp", "ifb", "rfq", "rfi", "itb", "sole_source",
	// "grant" or "other". "null" (the portal states no type) is a distinct
	// answer from "other" (a type the vocabulary does not recognize).
	SolicitationType []string

	// HasDocuments filters on whether the solicitation advertises at least one
	// document. A pointer so false is distinguishable from unset.
	HasDocuments *bool

	// RevisionKind matches the kind of the most recent substantive revision:
	// "deadline_change", "status_change", "documents_added",
	// "documents_removed", "documents_replaced", "title_change" or
	// "content_change".
	RevisionKind []string

	// Naics matches within the "naics" category scheme only, and is thin on
	// purpose: scheme tagging is mid-migration, so only a small share of
	// entries are tagged NAICS. Prefer CategoryCode unless you need scheme
	// precision.
	Naics []string

	// Nigp matches within the "nigp" scheme, the most widely tagged of the four.
	Nigp []string

	// Unspsc matches within the "unspsc" scheme.
	Unspsc []string

	// Category matches within the "text" scheme, where the code is the portal's
	// own human label.
	Category []string

	// CategoryCode matches a code under ANY scheme, including the untagged
	// pre-migration strings. The escape hatch when a scheme-specific filter
	// returns less than you expected.
	CategoryCode []string

	// Date bounds (wire format: YYYY-MM-DD).
	PostedAfter            string
	PostedBefore           string
	ResponseDeadlineAfter  string
	ResponseDeadlineBefore string

	// FirstSeenAfter / FirstSeenBefore bound when Tango FIRST OBSERVED the
	// solicitation. FirstSeenAfter is the polling primitive: everything new
	// since your last call.
	FirstSeenAfter  string
	FirstSeenBefore string

	// ChangeSeenAfter bounds when Tango OBSERVED the last substantive change.
	// A scrape date, not an amendment date: a state portal restates one page in
	// place and publishes no amendment date, so the resolution is that state's
	// crawl cadence. There is no ChangeSeenBefore — the API exposes only the
	// lower bound.
	ChangeSeenAfter string

	ModifiedAfter  string
	ModifiedBefore string

	// Platform, NativeID and ExternalID are support filters for reproducing a
	// specific record with us. Platform identifies the source portal's platform
	// family. None appears in a response shape and none is a stable value.
	// ExternalID accepts at most 500 values.
	Platform   []string
	NativeID   []string
	ExternalID []string

	// Search is a ranked full-text query over title, agency, identifiers,
	// category labels and description, widened by the solicitations whose
	// ATTACHMENT text matched (min 2 characters). A row that matched on its
	// description gains a "snippet" field; a title-or-agency match carries none.
	Search []string

	// Ordering lists sort fields, each one of rank, response_deadline, posted_date, first_seen_at,
	// last_seen_at, last_change_seen_at, modified. "rank" requires a non-empty
	// Search.
	Ordering []string

	// Verbose adds description and contact to each list row.
	// description is otherwise detail-only, because its longest values run past 120,000 characters.
	Verbose bool

	Extra map[string]any
}

func (o *ListSledOpportunitiesOptions) toQuery(r route) (url.Values, string, error) {
	if o == nil {
		o = &ListSledOpportunitiesOptions{}
	}
	q := url.Values{}
	preset, err := o.ListOptions.applyTo(q, r)
	if err != nil {
		return nil, "", err
	}
	setPipe(q, "state", o.State)
	setPipe(q, "jurisdiction", o.Jurisdiction)
	setPipe(q, "status", o.Status)
	setIfNotNilBool(q, "active", o.Active)
	setPipe(q, "agency", o.Agency)
	setPipe(q, "solicitation_number", o.SolicitationNumber)
	setPipe(q, "solicitation_type", o.SolicitationType)
	setIfNotNilBool(q, "has_documents", o.HasDocuments)
	setPipe(q, "revision_kind", o.RevisionKind)
	setPipe(q, "naics", o.Naics)
	setPipe(q, "nigp", o.Nigp)
	setPipe(q, "unspsc", o.Unspsc)
	setPipe(q, "category", o.Category)
	setPipe(q, "category_code", o.CategoryCode)
	setIfNotEmpty(q, "posted_after", o.PostedAfter)
	setIfNotEmpty(q, "posted_before", o.PostedBefore)
	setIfNotEmpty(q, "response_deadline_after", o.ResponseDeadlineAfter)
	setIfNotEmpty(q, "response_deadline_before", o.ResponseDeadlineBefore)
	setIfNotEmpty(q, "first_seen_after", o.FirstSeenAfter)
	setIfNotEmpty(q, "first_seen_before", o.FirstSeenBefore)
	setIfNotEmpty(q, "change_seen_after", o.ChangeSeenAfter)
	setIfNotEmpty(q, "modified_after", o.ModifiedAfter)
	setIfNotEmpty(q, "modified_before", o.ModifiedBefore)
	setPipe(q, "platform", o.Platform)
	setPipe(q, "native_id", o.NativeID)
	setPipe(q, "external_id", o.ExternalID)
	setPipe(q, "search", o.Search)
	setComma(q, "ordering", o.Ordering)
	if o.Verbose {
		q.Set("verbose", "true")
	}
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, "", err
	}
	return q, preset, nil
}

// ListSledOpportunityRevisionsOptions filters the nested /api/sled/opportunities/{opportunity_id}/revisions/ route.
// The route pages by page number and serves fixed rows, so it reads no cursor or shape.
type ListSledOpportunityRevisionsOptions struct {
	PageOptions

	// Kind is a revision kind plus "enrichment" — which the revisions(*) expand
	// excludes and this route serves. Multi-value: use "|".
	Kind string

	// SourceDeclared filters on whether a portal's own amendment marker moved at
	// this emission. True on about 5% of revisions; everything else is Tango
	// inferring the change from the diff.
	SourceDeclared *bool

	ObservedAfter  string
	ObservedBefore string

	Extra map[string]any
}

func (o *ListSledOpportunityRevisionsOptions) toQuery() (url.Values, error) {
	if o == nil {
		o = &ListSledOpportunityRevisionsOptions{}
	}
	q := o.query(defaultPageSize)
	setIfNotEmpty(q, "kind", o.Kind)
	setIfNotNilBool(q, "source_declared", o.SourceDeclared)
	setIfNotEmpty(q, "observed_after", o.ObservedAfter)
	setIfNotEmpty(q, "observed_before", o.ObservedBefore)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListSledForecastsOptions filters /api/sled/forecasts/.
//
// Forecasts carry no liveness at all — there is no deadline to have passed, so
// there is no Status field, no Active field, and no open-only default. Currency
// is the caller's call from estimated_advertisement_date, which is the START of
// the published quarter rather than a posting date.
type ListSledForecastsOptions struct {
	ListOptions

	// State is a two-letter state code; several match any of them.
	State []string

	// Agency is a substring match on the buyer's published text (min 2
	// characters).
	Agency []string

	// ProcurementCategory and ProcurementMethod are the portal's own words,
	// passed through verbatim.
	ProcurementCategory []string
	ProcurementMethod   []string

	// ContractNumber is the number the state expects to award under, where it
	// publishes one in advance.
	ContractNumber []string

	// IncumbentName is a substring match on the incumbent vendor's name as
	// published. NOT resolved to a Tango entity.
	IncumbentName []string

	// AdvertisementAfter / AdvertisementBefore bound the estimated advertisement
	// date (YYYY-MM-DD). Remember the date is a QUARTER START, not a posting
	// date.
	AdvertisementAfter  string
	AdvertisementBefore string

	FirstSeenAfter  string
	FirstSeenBefore string
	ModifiedAfter   string
	ModifiedBefore  string

	// Search is a ranked full-text query over title, agency and description
	// (min 2 characters).
	Search []string

	// Ordering lists sort fields, each one of rank, estimated_advertisement_date, first_seen_at,
	// last_seen_at, modified. "rank" requires a non-empty Search.
	Ordering []string

	Extra map[string]any
}

func (o *ListSledForecastsOptions) toQuery(r route) (url.Values, string, error) {
	if o == nil {
		o = &ListSledForecastsOptions{}
	}
	q := url.Values{}
	preset, err := o.ListOptions.applyTo(q, r)
	if err != nil {
		return nil, "", err
	}
	setPipe(q, "state", o.State)
	setPipe(q, "agency", o.Agency)
	setPipe(q, "procurement_category", o.ProcurementCategory)
	setPipe(q, "procurement_method", o.ProcurementMethod)
	setPipe(q, "contract_number", o.ContractNumber)
	setPipe(q, "incumbent_name", o.IncumbentName)
	setIfNotEmpty(q, "advertisement_after", o.AdvertisementAfter)
	setIfNotEmpty(q, "advertisement_before", o.AdvertisementBefore)
	setIfNotEmpty(q, "first_seen_after", o.FirstSeenAfter)
	setIfNotEmpty(q, "first_seen_before", o.FirstSeenBefore)
	setIfNotEmpty(q, "modified_after", o.ModifiedAfter)
	setIfNotEmpty(q, "modified_before", o.ModifiedBefore)
	setPipe(q, "search", o.Search)
	setComma(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, "", err
	}
	return q, preset, nil
}

// ListSledOpportunities queries /api/sled/opportunities/ — state, local and
// education solicitations.
//
// Leaving both Status and Active unset returns open solicitations only. That
// default is the API's, and this method deliberately does not synthesize one:
// sending status=open here would make Active=false unreachable.
func (c *Client) ListSledOpportunities(ctx context.Context, opts *ListSledOpportunitiesOptions) (*PaginatedResponse[SledOpportunityRecord], error) {
	q, preset, err := opts.toQuery(pageRoute(ShapeSledOpportunitiesMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[SledOpportunityRecord](ctx, c, "/api/sled/opportunities/", q, preset)
}

// IterateSledOpportunities walks every solicitation matching opts.
func (c *Client) IterateSledOpportunities(ctx context.Context, opts *ListSledOpportunitiesOptions) *Iterator[SledOpportunityRecord] {
	return iterate(ctx, opts, c.ListSledOpportunities)
}

// GetSledOpportunity fetches one solicitation by opportunity_id, whatever its
// status. The open-only default applies to the list endpoint, not here.
//
// A document's body is available as the attachments(extracted_text) leaf on a
// Small plan or above, from API version 4.25.1. It must be NAMED — no suggested
// shape includes it and attachments(*) does not carry it — and its key is ABSENT
// rather than null whenever the text is not being served: below Small (where it
// is withheld and named in meta.upgrade_hints), on a contested document, or
// where it could not be resolved. A contested document never returns text at any
// plan, because its stored bytes disagree with what the record advertised.
//
// Searching document text and reading it are separate. Search matches inside
// attachment text on every plan and returns no fragment of it; the body is a
// per-record read.
//
// Each revision's per-field before/after ("changes") in the revisions(*) expand also needs a Small plan; below it the key is absent rather than null and named in meta.upgrade_hints, and "changed_fields" names what moved at every plan.
func (c *Client) GetSledOpportunity(ctx context.Context, opportunityID string, opts *GetEntityOptions) (*SledOpportunityRecord, error) {
	if opportunityID == "" {
		return nil, &ValidationError{&APIError{Message: "sled opportunity_id is required"}}
	}
	return getShaped[*SledOpportunityRecord](ctx, c, "/api/sled/opportunities/"+pathEscape(opportunityID)+"/", opts, ShapeSledOpportunitiesComprehensive)
}

// ListSledOpportunityRevisions queries one solicitation's observed revision
// history.
//
// observed_at is the scrape that saw the change, not the date the agency made
// it: no state portal emits amendment notices, so kind is Tango's inference from
// the diff on about 95% of revisions, resolution is that state's crawl cadence,
// and history starts when Tango began reading the jurisdiction rather than when
// the solicitation was posted.
//
// Unlike the revisions(*) expand, this route serves "enrichment" rows — Tango's
// own detail fetch filling in coverage rather than an agency amendment. Pass
// Kind: "enrichment" for only those. The per-field before/after ("changes")
// requires a Small plan; "changed_fields" names what moved at every plan.
func (c *Client) ListSledOpportunityRevisions(ctx context.Context, opportunityID string, opts *ListSledOpportunityRevisionsOptions) (*PaginatedResponse[SledOpportunityRevision], error) {
	if opportunityID == "" {
		return nil, &ValidationError{&APIError{Message: "sled opportunity_id is required"}}
	}
	q, err := opts.toQuery()
	if err != nil {
		return nil, err
	}
	return listGeneric[SledOpportunityRevision](ctx, c, "/api/sled/opportunities/"+pathEscape(opportunityID)+"/revisions/", q, "")
}

// IterateSledOpportunityRevisions walks every revision of the opportunity.
func (c *Client) IterateSledOpportunityRevisions(ctx context.Context, opportunityID string, opts *ListSledOpportunityRevisionsOptions) *Iterator[SledOpportunityRevision] {
	return iterate(ctx, opts, func(ctx context.Context, o *ListSledOpportunityRevisionsOptions) (*PaginatedResponse[SledOpportunityRevision], error) {
		return c.ListSledOpportunityRevisions(ctx, opportunityID, o)
	})
}

// SledRevisionChanges is a SledOpportunityRevision's `changes`: the before and after of each field that moved, nil for a field that didn't.
// Keys are the producer's field names, so DueDate is the move behind the API's response_deadline.
type SledRevisionChanges struct {
	Title              *SledRevisionTextChange        `json:"title,omitempty"`
	Description        *SledRevisionDescriptionChange `json:"description,omitempty"`
	SourceStatus       *SledRevisionTextChange        `json:"source_status,omitempty"`
	Agency             *SledRevisionTextChange        `json:"agency,omitempty"`
	SolicitationNumber *SledRevisionTextChange        `json:"solicitation_number,omitempty"`
	ContactName        *SledRevisionTextChange        `json:"contact_name,omitempty"`
	ContactEmail       *SledRevisionTextChange        `json:"contact_email,omitempty"`
	ContactPhone       *SledRevisionTextChange        `json:"contact_phone,omitempty"`
	DueDate            *SledRevisionDateChange        `json:"due_date,omitempty"`
	PostedDate         *SledRevisionDateChange        `json:"posted_date,omitempty"`
	CategoryCodes      *SledRevisionCodesChange       `json:"category_codes,omitempty"`
	Files              *SledRevisionFilesChange       `json:"files,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledRevisionChanges) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledRevisionChanges) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledRevisionTextChange is a short text field's before and after; From is nil when the field was empty before.
type SledRevisionTextChange struct {
	From *string `json:"from,omitempty"`
	To   *string `json:"to,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledRevisionTextChange) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledRevisionTextChange) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledRevisionDescriptionChange is the description's before and after, each of which can arrive cut short; From is nil when the description was empty before.
type SledRevisionDescriptionChange struct {
	From *SledRevisionText `json:"from,omitempty"`
	To   *SledRevisionText `json:"to,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledRevisionDescriptionChange) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, s)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledRevisionDescriptionChange) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledRevisionText is one side of a description change.
// The API sends a value of up to 500 characters whole, as a bare string, and a longer one as its first 500 characters plus its full length.
type SledRevisionText struct {
	// Text is the value, or its first 500 characters when Length is set.
	Text *string `json:"truncated,omitempty"`
	// Length is the full value's length, set only when Text was cut.
	Length *int `json:"length,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON also accepts a bare string, a whole value, into Text.
func (s *SledRevisionText) UnmarshalJSON(data []byte) error {
	if bare, ok := bareString(data); ok {
		s.Text = &bare
		return nil
	}
	return unmarshalShaped(data, s)
}

// MarshalJSON writes a whole value back as the bare string the API sent, and a cut one as its object.
func (s SledRevisionText) MarshalJSON() ([]byte, error) {
	if s.Text != nil && s.Length == nil && len(s.Extra) == 0 {
		return json.Marshal(*s.Text)
	}
	return marshalShaped(s)
}

// SledRevisionDateChange is a date field's before and after; From is nil when the field was empty before.
type SledRevisionDateChange struct {
	From *time.Time `json:"from,omitempty"`
	To   *time.Time `json:"to,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledRevisionDateChange) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledRevisionDateChange) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledRevisionCodesChange is the move of a solicitation's category codes: the sorted codes before and after, without their schemes, so a code re-tagged from one scheme to another is not a revision.
type SledRevisionCodesChange struct {
	From []string `json:"from,omitempty"`
	To   []string `json:"to,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledRevisionCodesChange) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledRevisionCodesChange) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledRevisionFilesChange is the move of a solicitation's documents, each list naming file paths.
type SledRevisionFilesChange struct {
	Added   []string `json:"added,omitempty"`
	Removed []string `json:"removed,omitempty"`
	// Replaced names the documents whose path stayed and whose content changed: an agency swapping a PDF under the same name.
	Replaced []string `json:"replaced,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledRevisionFilesChange) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledRevisionFilesChange) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledCoverage is the per-state coverage rollup GetSledCoverage returns.
type SledCoverage struct {
	GeneratedAt *time.Time          `json:"generated_at,omitempty"`
	Totals      *SledCoverageTotals `json:"totals,omitempty"`
	// States holds one row per state Tango reads, in state order.
	States []SledStateCoverage `json:"states,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledCoverage) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledCoverage) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledCoverageTotals is the corpus-wide count behind SledCoverage.
type SledCoverageTotals struct {
	Opportunities        *int `json:"opportunities,omitempty"`
	Forecasts            *int `json:"forecasts,omitempty"`
	JurisdictionsCovered *int `json:"jurisdictions_covered,omitempty"`
	// ByStatus counts opportunities in each status.
	ByStatus *SledStatusCounts `json:"by_status,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledCoverageTotals) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledCoverageTotals) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledStateCoverage is one state's row of SledCoverage.
type SledStateCoverage struct {
	State      *string `json:"state,omitempty"`
	TotalCount *int    `json:"total_count,omitempty"`
	// ByStatus counts the state's opportunities in each status.
	ByStatus *SledStatusCounts `json:"by_status,omitempty"`
	// Jurisdictions lists the jurisdiction levels the state's opportunities come from.
	Jurisdictions []string `json:"jurisdictions,omitempty"`
	// LastChangeObservedAt is when Tango last saw a solicitation in the state change.
	LastChangeObservedAt *time.Time `json:"last_change_observed_at,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledStateCoverage) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledStateCoverage) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledStatusCounts counts solicitations in each status SledOpportunityRecord.Status takes.
// The API sends all five on every row, a status with no solicitations as 0, so a bucket can be read without checking it was sent.
type SledStatusCounts struct {
	Open      *int `json:"open,omitempty"`
	Closed    *int `json:"closed,omitempty"`
	Awarded   *int `json:"awarded,omitempty"`
	Cancelled *int `json:"cancelled,omitempty"`
	// Unknown counts solicitations with no response deadline and nothing else saying they closed, which Tango won't call open.
	Unknown *int `json:"unknown,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledStatusCounts) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledStatusCounts) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// GetSledCoverage fetches the per-state coverage rollup.
//
// Returns corpus totals plus one row per jurisdiction — the total, the count in
// each of the five statuses, the jurisdiction levels present, and when a
// solicitation there last changed. It answers one question: whether a thin
// result for a state is a thin market or a portal Tango does not read.
//
// Every state row carries all five status buckets whether or not they have rows,
// so a total and two buckets never invite subtraction. Takes no parameters and
// is neither shaped nor paginated.
func (c *Client) GetSledCoverage(ctx context.Context) (*SledCoverage, error) {
	return getGeneric[*SledCoverage](ctx, c, "/api/sled/opportunities/coverage/", url.Values{}, "")
}

// ListSledForecasts queries /api/sled/forecasts/ — planned state procurements.
func (c *Client) ListSledForecasts(ctx context.Context, opts *ListSledForecastsOptions) (*PaginatedResponse[SledForecastRecord], error) {
	q, preset, err := opts.toQuery(pageRoute(ShapeSledForecastsMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[SledForecastRecord](ctx, c, "/api/sled/forecasts/", q, preset)
}

// IterateSledForecasts walks every forecast matching opts.
func (c *Client) IterateSledForecasts(ctx context.Context, opts *ListSledForecastsOptions) *Iterator[SledForecastRecord] {
	return iterate(ctx, opts, c.ListSledForecasts)
}

// GetSledForecast fetches one forecast by forecast_id.
func (c *Client) GetSledForecast(ctx context.Context, forecastID string, opts *GetEntityOptions) (*SledForecastRecord, error) {
	if forecastID == "" {
		return nil, &ValidationError{&APIError{Message: "sled forecast_id is required"}}
	}
	return getShaped[*SledForecastRecord](ctx, c, "/api/sled/forecasts/"+pathEscape(forecastID)+"/", opts, ShapeSledForecastsComprehensive)
}
