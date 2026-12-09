package tango

import "encoding/json"

// OpportunityRecord is one SAM.gov opportunity, as ListOpportunities and GetOpportunity return it; read an eBuy row with AsEbuyOpportunity.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type OpportunityRecord struct {
	Active                    *bool                          `json:"active,omitempty"`
	Agency                    *AgencyRef                     `json:"agency,omitempty"`
	AgencyID                  *string                        `json:"agency_id,omitempty"`
	ArchiveDate               *string                        `json:"archive_date,omitempty"`
	Attachments               []OpportunityAttachment        `json:"attachments,omitempty"`
	AwardAmount               *string                        `json:"award_amount,omitempty"`
	AwardCount                *int                           `json:"award_count,omitempty"`
	AwardDate                 *string                        `json:"award_date,omitempty"`
	AwardNumber               *string                        `json:"award_number,omitempty"`
	Awarded                   *bool                          `json:"awarded,omitempty"`
	Awardee                   *string                        `json:"awardee,omitempty"`
	AwardeeUEI                *string                        `json:"awardee_uei,omitempty"`
	Awards                    []OpportunityAward             `json:"awards,omitempty"`
	Department                *OpportunityDepartment         `json:"department,omitempty"`
	DepartmentID              *int                           `json:"department_id,omitempty"`
	Description               *string                        `json:"description,omitempty"`
	FirstNoticeDate           *string                        `json:"first_notice_date,omitempty"`
	LastNoticeDate            *string                        `json:"last_notice_date,omitempty"`
	LatestNotice              *OpportunityLatestNotice       `json:"latest_notice,omitempty"`
	LatestNoticeID            *string                        `json:"latest_notice_id,omitempty"`
	Meta                      *OpportunityMeta               `json:"meta,omitempty"`
	NAICSCode                 *int                           `json:"naics_code,omitempty"`
	NoticeHistory             []OpportunityNoticeHistory     `json:"notice_history,omitempty"`
	Office                    *AwardOffice                   `json:"office,omitempty"`
	OfficeID                  *string                        `json:"office_id,omitempty"`
	OpportunityID             *string                        `json:"opportunity_id,omitempty"`
	PlaceOfPerformance        *OpportunityPlaceOfPerformance `json:"place_of_performance,omitempty"`
	PrimaryContact            *OpportunityContact            `json:"primary_contact,omitempty"`
	PSCCode                   *string                        `json:"psc_code,omitempty"`
	ResponseDeadline          *string                        `json:"response_deadline,omitempty"`
	SAMURL                    *string                        `json:"sam_url,omitempty"`
	SecondaryContact          *OpportunityContact            `json:"secondary_contact,omitempty"`
	SetAside                  *OpportunitySetAside           `json:"set_aside,omitempty"`
	Snippet                   *string                        `json:"snippet,omitempty"`
	SolicitationNumber        *string                        `json:"solicitation_number,omitempty"`
	SolicitationOpportunityID *string                        `json:"solicitation_opportunity_id,omitempty"`
	Title                     *string                        `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OpportunityRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OpportunityRecord) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// AsEbuyOpportunity reads a ListOpportunities or IterateOpportunities row from the eBuy listing, whose domain is "ebuy"; ok is false for a SAM row.
// The API doesn't shape eBuy rows, so most of their keys sit in Extra until this regroups them.
func (o OpportunityRecord) AsEbuyOpportunity() (opp EbuyOpportunity, ok bool) {
	row := Record{}
	if raw, err := json.Marshal(o); err == nil {
		_ = json.Unmarshal(raw, &row)
	}
	for k, v := range o.Extra {
		row[k] = v
	}
	return EbuyOpportunityFromRecord(row)
}

// NoticeRecord is one SAM.gov notice, as ListNotices and GetNotice return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type NoticeRecord struct {
	Active             *bool                          `json:"active,omitempty"`
	Address            *NoticeAddress                 `json:"address,omitempty"`
	Archive            *NoticeArchive                 `json:"archive,omitempty"`
	AttachmentCount    *int                           `json:"attachment_count,omitempty"`
	Attachments        []OpportunityAttachment        `json:"attachments,omitempty"`
	AwardAmount        *string                        `json:"award_amount,omitempty"`
	AwardDate          *string                        `json:"award_date,omitempty"`
	AwardNumber        *string                        `json:"award_number,omitempty"`
	Awardee            *string                        `json:"awardee,omitempty"`
	AwardeeUEI         *string                        `json:"awardee_uei,omitempty"`
	Description        *string                        `json:"description,omitempty"`
	FileCount          *int                           `json:"file_count,omitempty"`
	LastUpdated        *string                        `json:"last_updated,omitempty"`
	LinkCount          *int                           `json:"link_count,omitempty"`
	Meta               *NoticeMeta                    `json:"meta,omitempty"`
	NAICSCode          *string                        `json:"naics_code,omitempty"`
	NoticeID           *string                        `json:"notice_id,omitempty"`
	Office             *AwardOffice                   `json:"office,omitempty"`
	Opportunity        *NoticeOpportunity             `json:"opportunity,omitempty"`
	OpportunityID      *string                        `json:"opportunity_id,omitempty"`
	PlaceOfPerformance *OpportunityPlaceOfPerformance `json:"place_of_performance,omitempty"`
	PostedDate         *string                        `json:"posted_date,omitempty"`
	PrimaryContact     *OpportunityContact            `json:"primary_contact,omitempty"`
	PSCCode            *string                        `json:"psc_code,omitempty"`
	ResponseDeadline   *string                        `json:"response_deadline,omitempty"`
	SAMURL             *string                        `json:"sam_url,omitempty"`
	SecondaryContact   *OpportunityContact            `json:"secondary_contact,omitempty"`
	SetAside           *OpportunitySetAside           `json:"set_aside,omitempty"`
	SolicitationNumber *string                        `json:"solicitation_number,omitempty"`
	Title              *string                        `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (n *NoticeRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, n) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (n NoticeRecord) MarshalJSON() ([]byte, error) { return marshalShaped(n) }

// ForecastRecord is one procurement forecast, as ListForecasts and GetForecast return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type ForecastRecord struct {
	Agency               *string          `json:"agency,omitempty"`
	AnticipatedAwardDate *string          `json:"anticipated_award_date,omitempty"`
	ContractVehicle      *string          `json:"contract_vehicle,omitempty"`
	Created              *string          `json:"created,omitempty"`
	Description          *string          `json:"description,omitempty"`
	Display              *ForecastDisplay `json:"display,omitempty"`
	EstimatedPeriod      *string          `json:"estimated_period,omitempty"`
	ExternalID           *string          `json:"external_id,omitempty"`
	FiscalYear           *int             `json:"fiscal_year,omitempty"`
	ID                   *int             `json:"id,omitempty"`
	IsActive             *bool            `json:"is_active,omitempty"`
	Modified             *string          `json:"modified,omitempty"`
	NAICSCode            *string          `json:"naics_code,omitempty"`
	Organization         *AwardOffice     `json:"organization,omitempty"`
	OrganizationID       *string          `json:"organization_id,omitempty"`
	PlaceOfPerformance   *string          `json:"place_of_performance,omitempty"`
	PrimaryContact       map[string]any   `json:"primary_contact,omitempty"`
	RawData              map[string]any   `json:"raw_data,omitempty"`
	SetAside             *string          `json:"set_aside,omitempty"`
	SourceSystem         *string          `json:"source_system,omitempty"`
	Status               *string          `json:"status,omitempty"`
	Title                *string          `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (f *ForecastRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, f) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (f ForecastRecord) MarshalJSON() ([]byte, error) { return marshalShaped(f) }

// GrantRecord is one Grants.gov opportunity, as ListGrants and GetGrant return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type GrantRecord struct {
	AdditionalInfo                     *GrantAdditionalInfo `json:"additional_info,omitempty"`
	AgencyCode                         *string              `json:"agency_code,omitempty"`
	ApplicantEligibilityDescription    *string              `json:"applicant_eligibility_description,omitempty"`
	ApplicantTypes                     []CodeDescription    `json:"applicant_types,omitempty"`
	Attachments                        []GrantAttachment    `json:"attachments,omitempty"`
	Category                           *CodeDescription     `json:"category,omitempty"`
	CFDANumbers                        []GrantCFDANumber    `json:"cfda_numbers,omitempty"`
	Description                        *string              `json:"description,omitempty"`
	Forecast                           map[string]any       `json:"forecast,omitempty"`
	FundingActivityCategoryDescription *string              `json:"funding_activity_category_description,omitempty"`
	FundingCategories                  []CodeDescription    `json:"funding_categories,omitempty"`
	FundingDetails                     *GrantFundingDetails `json:"funding_details,omitempty"`
	FundingInstruments                 []CodeDescription    `json:"funding_instruments,omitempty"`
	GrantID                            *int                 `json:"grant_id,omitempty"`
	GrantorContact                     *Contact             `json:"grantor_contact,omitempty"`
	ImportantDates                     *GrantImportantDates `json:"important_dates,omitempty"`
	LastUpdated                        *string              `json:"last_updated,omitempty"`
	OpportunityHistory                 []map[string]any     `json:"opportunity_history,omitempty"`
	OpportunityNumber                  *string              `json:"opportunity_number,omitempty"`
	Organization                       *AwardOffice         `json:"organization,omitempty"`
	OrganizationID                     *string              `json:"organization_id,omitempty"`
	Status                             *CodeDescription     `json:"status,omitempty"`
	Synopsis                           map[string]any       `json:"synopsis,omitempty"`
	Title                              *string              `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (g *GrantRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, g) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (g GrantRecord) MarshalJSON() ([]byte, error) { return marshalShaped(g) }

// SledOpportunityRecord is one state or local opportunity, as ListSledOpportunities and GetSledOpportunity return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type SledOpportunityRecord struct {
	Agency                   *string                     `json:"agency,omitempty"`
	Attachments              []SledOpportunityAttachment `json:"attachments,omitempty"`
	BidOpeningDate           *string                     `json:"bid_opening_date,omitempty"`
	BidOpeningRaw            *string                     `json:"bid_opening_raw,omitempty"`
	CategoryCodes            []any                       `json:"category_codes,omitempty"`
	Contact                  *Contact                    `json:"contact,omitempty"`
	DelistedAt               *string                     `json:"delisted_at,omitempty"`
	Description              *string                     `json:"description,omitempty"`
	FirstSeenAt              *string                     `json:"first_seen_at,omitempty"`
	HasDocuments             *bool                       `json:"has_documents,omitempty"`
	Jurisdiction             *string                     `json:"jurisdiction,omitempty"`
	LastChangeSeenAt         *string                     `json:"last_change_seen_at,omitempty"`
	LastSeenAt               *string                     `json:"last_seen_at,omitempty"`
	Meta                     *SledOpportunityMeta        `json:"meta,omitempty"`
	Modified                 *string                     `json:"modified,omitempty"`
	OpportunityID            *string                     `json:"opportunity_id,omitempty"`
	Organization             *SledOrganization           `json:"organization,omitempty"`
	PostedDate               *string                     `json:"posted_date,omitempty"`
	Raw                      map[string]any              `json:"raw,omitempty"`
	ResponseDeadline         *string                     `json:"response_deadline,omitempty"`
	ResponseDeadlineOriginal *string                     `json:"response_deadline_original,omitempty"`
	Revisions                []SledOpportunityRevision   `json:"revisions,omitempty"`
	Snippet                  *string                     `json:"snippet,omitempty"`
	SolicitationNumber       *string                     `json:"solicitation_number,omitempty"`
	SolicitationType         *string                     `json:"solicitation_type,omitempty"`
	SolicitationTypeSource   *string                     `json:"solicitation_type_source,omitempty"`
	SourceStatus             *string                     `json:"source_status,omitempty"`
	SourceURL                *string                     `json:"source_url,omitempty"`
	State                    *string                     `json:"state,omitempty"`
	Status                   *string                     `json:"status,omitempty"`
	StatusComputedAt         *string                     `json:"status_computed_at,omitempty"`
	StatusReason             *string                     `json:"status_reason,omitempty"`
	Title                    *string                     `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledOpportunityRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledOpportunityRecord) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledForecastRecord is one state or local forecast, as ListSledForecasts and GetSledForecast return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type SledForecastRecord struct {
	Agency                     *string                     `json:"agency,omitempty"`
	Contact                    *Contact                    `json:"contact,omitempty"`
	ContractNumber             *string                     `json:"contract_number,omitempty"`
	ContractTerm               *string                     `json:"contract_term,omitempty"`
	DeliveryLocation           *string                     `json:"delivery_location,omitempty"`
	Description                *string                     `json:"description,omitempty"`
	EstimatedAdvertisementDate *string                     `json:"estimated_advertisement_date,omitempty"`
	EstimatedAdvertisementRaw  *string                     `json:"estimated_advertisement_raw,omitempty"`
	EstimatedValue             *SledForecastEstimatedValue `json:"estimated_value,omitempty"`
	FirstSeenAt                *string                     `json:"first_seen_at,omitempty"`
	ForecastID                 *string                     `json:"forecast_id,omitempty"`
	HasDocuments               *bool                       `json:"has_documents,omitempty"`
	IncumbentName              *string                     `json:"incumbent_name,omitempty"`
	LastSeenAt                 *string                     `json:"last_seen_at,omitempty"`
	MbeDbeGoal                 *string                     `json:"mbe_dbe_goal,omitempty"`
	Modified                   *string                     `json:"modified,omitempty"`
	Organization               *SledOrganization           `json:"organization,omitempty"`
	ProcurementCategory        *string                     `json:"procurement_category,omitempty"`
	ProcurementMethod          *string                     `json:"procurement_method,omitempty"`
	Raw                        map[string]any              `json:"raw,omitempty"`
	SourceStatus               *string                     `json:"source_status,omitempty"`
	SourceURL                  *string                     `json:"source_url,omitempty"`
	State                      *string                     `json:"state,omitempty"`
	Title                      *string                     `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledForecastRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledForecastRecord) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// EbuyRequestRecord is one GSA eBuy request, as ListEbuyRequests and GetEbuyRequest return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type EbuyRequestRecord struct {
	Addresses       []map[string]any        `json:"addresses,omitempty"`
	AmendmentCount  *int                    `json:"amendment_count,omitempty"`
	Amendments      []map[string]any        `json:"amendments,omitempty"`
	AttachmentCount *int                    `json:"attachment_count,omitempty"`
	Attachments     []EbuyRequestAttachment `json:"attachments,omitempty"`
	AwardMethod     *string                 `json:"award_method,omitempty"`
	BuyerAgency     *string                 `json:"buyer_agency,omitempty"`
	BuyerAgencyCode *string                 `json:"buyer_agency_code,omitempty"`
	BuyerEmail      *string                 `json:"buyer_email,omitempty"`
	BuyerName       *string                 `json:"buyer_name,omitempty"`
	BuyerUserID     *string                 `json:"buyer_user_id,omitempty"`
	CancelDate      *string                 `json:"cancel_date,omitempty"`
	CloseDate       *string                 `json:"close_date,omitempty"`
	CommercialType  *string                 `json:"commercial_type,omitempty"`
	ContractType    *string                 `json:"contract_type,omitempty"`
	Description     *string                 `json:"description,omitempty"`
	DetailFetched   *bool                   `json:"detail_fetched,omitempty"`
	FirstSeen       *string                 `json:"first_seen,omitempty"`
	FollowOn        *bool                   `json:"follow_on,omitempty"`
	IssueDate       *string                 `json:"issue_date,omitempty"`
	LastModDate     *string                 `json:"last_mod_date,omitempty"`
	LastSeen        *string                 `json:"last_seen,omitempty"`
	LineItems       []map[string]any        `json:"line_items,omitempty"`
	LinkCount       *int                    `json:"link_count,omitempty"`
	ModVersion      *int                    `json:"mod_version,omitempty"`
	OcoAAC          *string                 `json:"oco_aac,omitempty"`
	OcoAgency       *string                 `json:"oco_agency,omitempty"`
	OcoName         *string                 `json:"oco_name,omitempty"`
	OcoPhone        *string                 `json:"oco_phone,omitempty"`
	OcoTitle        *string                 `json:"oco_title,omitempty"`
	OcsAAC          *string                 `json:"ocs_aac,omitempty"`
	OcsAgency       *string                 `json:"ocs_agency,omitempty"`
	OcsName         *string                 `json:"ocs_name,omitempty"`
	OcsPhone        *string                 `json:"ocs_phone,omitempty"`
	OcsTitle        *string                 `json:"ocs_title,omitempty"`
	Organization    *AwardOffice            `json:"organization,omitempty"`
	PopEndDate      *string                 `json:"pop_end_date,omitempty"`
	PopStartDate    *string                 `json:"pop_start_date,omitempty"`
	QADocumentCount *int                    `json:"qa_document_count,omitempty"`
	ReferenceNumber *string                 `json:"reference_number,omitempty"`
	RequestType     *string                 `json:"request_type,omitempty"`
	RfqID           *string                 `json:"rfq_id,omitempty"`
	Schedule        *string                 `json:"schedule,omitempty"`
	SIN             *string                 `json:"sin,omitempty"`
	SourceSought    *bool                   `json:"source_sought,omitempty"`
	Status          *string                 `json:"status,omitempty"`
	Title           *string                 `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *EbuyRequestRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (e EbuyRequestRecord) MarshalJSON() ([]byte, error) { return marshalShaped(e) }

// SbirTopicRecord is one SBIR/STTR topic, as ListSbirTopics and GetSbirTopic return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type SbirTopicRecord struct {
	Activity                *string                `json:"activity,omitempty"`
	Agency                  *string                `json:"agency,omitempty"`
	CloseDate               *string                `json:"close_date,omitempty"`
	CycleName               *string                `json:"cycle_name,omitempty"`
	Description             *string                `json:"description,omitempty"`
	DocSource               *string                `json:"doc_source,omitempty"`
	DueDatesText            *string                `json:"due_dates_text,omitempty"`
	Grant                   *SbirTopicGrant        `json:"grant,omitempty"`
	ListedOpen              *bool                  `json:"listed_open,omitempty"`
	OfficialSolicitationURL *string                `json:"official_solicitation_url,omitempty"`
	OpenDate                *string                `json:"open_date,omitempty"`
	Opportunity             *SbirTopicOpportunity  `json:"opportunity,omitempty"`
	Organization            *AwardOffice           `json:"organization,omitempty"`
	ReleaseDate             *string                `json:"release_date,omitempty"`
	Solicitation            *SbirTopicSolicitation `json:"solicitation,omitempty"`
	SolicitationNumber      *string                `json:"solicitation_number,omitempty"`
	SolicitationStatus      *string                `json:"solicitation_status,omitempty"`
	SourceLastUpdated       *string                `json:"source_last_updated,omitempty"`
	Title                   *string                `json:"title,omitempty"`
	TopicID                 *string                `json:"topic_id,omitempty"`
	TopicNodeID             *string                `json:"topic_node_id,omitempty"`
	TopicNumber             *string                `json:"topic_number,omitempty"`
	TopicURL                *string                `json:"topic_url,omitempty"`
	Year                    *int                   `json:"year,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SbirTopicRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SbirTopicRecord) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SbirSolicitationRecord is one DoD DSIP solicitation, as ListSbirSolicitations and GetSbirSolicitation return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type SbirSolicitationRecord struct {
	Activity            *string                    `json:"activity,omitempty"`
	Cycle               *string                    `json:"cycle,omitempty"`
	CycleName           *string                    `json:"cycle_name,omitempty"`
	Documents           []SbirSolicitationDocument `json:"documents,omitempty"`
	EndDate             *string                    `json:"end_date,omitempty"`
	Organization        *AwardOffice               `json:"organization,omitempty"`
	OutOfCycle          *bool                      `json:"out_of_cycle,omitempty"`
	Program             *string                    `json:"program,omitempty"`
	SolDownloadURL      *string                    `json:"sol_download_url,omitempty"`
	SolicitationCycleID *int                       `json:"solicitation_cycle_id,omitempty"`
	SolicitationID      *string                    `json:"solicitation_id,omitempty"`
	SolicitationNumber  *string                    `json:"solicitation_number,omitempty"`
	SolicitationStatus  *string                    `json:"solicitation_status,omitempty"`
	SourceLastUpdated   *string                    `json:"source_last_updated,omitempty"`
	StartDate           *string                    `json:"start_date,omitempty"`
	Title               *string                    `json:"title,omitempty"`
	Topics              []SbirSolicitationTopic    `json:"topics,omitempty"`
	Year                *int                       `json:"year,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SbirSolicitationRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SbirSolicitationRecord) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// DibbsRfqRecord is one DLA DIBBS request for quotation, as ListDibbsRfqs and GetDibbsRfq return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type DibbsRfqRecord struct {
	DocumentURL           *string      `json:"document_url,omitempty"`
	IsOpen                *bool        `json:"is_open,omitempty"`
	IssueDate             *string      `json:"issue_date,omitempty"`
	Nomenclature          *string      `json:"nomenclature,omitempty"`
	NSN                   *string      `json:"nsn,omitempty"`
	Organization          *AwardOffice `json:"organization,omitempty"`
	PartNumber            *string      `json:"part_number,omitempty"`
	PurchaseRequest       *string      `json:"purchase_request,omitempty"`
	Quantity              *int         `json:"quantity,omitempty"`
	ReturnByDate          *string      `json:"return_by_date,omitempty"`
	SetAside              *string      `json:"set_aside,omitempty"`
	Solicitation          *string      `json:"solicitation,omitempty"`
	SolicitationFormatted *string      `json:"solicitation_formatted,omitempty"`
	StatusCode            *string      `json:"status_code,omitempty"`
	UnitOfIssue           *string      `json:"unit_of_issue,omitempty"`
	UUID                  *string      `json:"uuid,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (d *DibbsRfqRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, d) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (d DibbsRfqRecord) MarshalJSON() ([]byte, error) { return marshalShaped(d) }

// DibbsRfpRecord is one DLA DIBBS request for proposal, as ListDibbsRfps and GetDibbsRfp return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type DibbsRfpRecord struct {
	BuyerCode    *string      `json:"buyer_code,omitempty"`
	ClosesDate   *string      `json:"closes_date,omitempty"`
	DocumentURL  *string      `json:"document_url,omitempty"`
	IsOpen       *bool        `json:"is_open,omitempty"`
	IssuedDate   *string      `json:"issued_date,omitempty"`
	Nomenclature *string      `json:"nomenclature,omitempty"`
	NSN          *string      `json:"nsn,omitempty"`
	Organization *AwardOffice `json:"organization,omitempty"`
	PartNumber   *string      `json:"part_number,omitempty"`
	Solicitation *string      `json:"solicitation,omitempty"`
	TechDocsURL  *string      `json:"tech_docs_url,omitempty"`
	UUID         *string      `json:"uuid,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (d *DibbsRfpRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, d) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (d DibbsRfpRecord) MarshalJSON() ([]byte, error) { return marshalShaped(d) }

// DibbsAwardRecord is one DLA DIBBS award, as ListDibbsAwards and GetDibbsAward return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type DibbsAwardRecord struct {
	AwardDate              *string      `json:"award_date,omitempty"`
	AwardNumber            *string      `json:"award_number,omitempty"`
	Awardee                *EntityRef   `json:"awardee,omitempty"`
	AwardeeCAGE            *string      `json:"awardee_cage,omitempty"`
	DeliveryOrderCounter   *string      `json:"delivery_order_counter,omitempty"`
	DeliveryOrderNumber    *string      `json:"delivery_order_number,omitempty"`
	LastModPostingDate     *string      `json:"last_mod_posting_date,omitempty"`
	Nomenclature           *string      `json:"nomenclature,omitempty"`
	NSN                    *string      `json:"nsn,omitempty"`
	Organization           *AwardOffice `json:"organization,omitempty"`
	PartNumber             *string      `json:"part_number,omitempty"`
	PostedDate             *string      `json:"posted_date,omitempty"`
	PurchaseRequest        *string      `json:"purchase_request,omitempty"`
	Solicitation           *string      `json:"solicitation,omitempty"`
	TotalContractPrice     *float64     `json:"total_contract_price,omitempty"`
	TotalContractPriceText *string      `json:"total_contract_price_text,omitempty"`
	UUID                   *string      `json:"uuid,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (d *DibbsAwardRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, d) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (d DibbsAwardRecord) MarshalJSON() ([]byte, error) { return marshalShaped(d) }

// Contact is the `contact` and `grantor_contact` expands of GrantRecord, SledOpportunityRecord, and SledForecastRecord.
type Contact struct {
	Email *string `json:"email,omitempty"`
	Name  *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (c *Contact) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, c) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (c Contact) MarshalJSON() ([]byte, error) { return marshalShaped(c) }

// EbuyRequestAttachment is the `attachments` expand of EbuyRequestRecord.
type EbuyRequestAttachment struct {
	DocName        *string `json:"doc_name,omitempty"`
	DocPath        *string `json:"doc_path,omitempty"`
	DocSeqNum      *int    `json:"doc_seq_num,omitempty"`
	DocSessionDate *string `json:"doc_session_date,omitempty"`
	DocType        *int    `json:"doc_type,omitempty"`
	ExtractedText  *string `json:"extracted_text,omitempty"`
	IsLink         *bool   `json:"is_link,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *EbuyRequestAttachment) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (e EbuyRequestAttachment) MarshalJSON() ([]byte, error) { return marshalShaped(e) }

// ForecastDisplay is the `display` expand of ForecastRecord.
type ForecastDisplay struct {
	Agency               *string        `json:"agency,omitempty"`
	AnticipatedAwardDate *string        `json:"anticipated_award_date,omitempty"`
	ContractVehicle      *string        `json:"contract_vehicle,omitempty"`
	Description          *string        `json:"description,omitempty"`
	EstimatedPeriod      *string        `json:"estimated_period,omitempty"`
	FiscalYear           *int           `json:"fiscal_year,omitempty"`
	NAICSCode            *string        `json:"naics_code,omitempty"`
	PlaceOfPerformance   *string        `json:"place_of_performance,omitempty"`
	PrimaryContact       map[string]any `json:"primary_contact,omitempty"`
	SetAside             *string        `json:"set_aside,omitempty"`
	Status               *string        `json:"status,omitempty"`
	Title                *string        `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (f *ForecastDisplay) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, f) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (f ForecastDisplay) MarshalJSON() ([]byte, error) { return marshalShaped(f) }

// GrantAdditionalInfo is the `additional_info` expand of GrantRecord.
type GrantAdditionalInfo struct {
	Description *string `json:"description,omitempty"`
	Link        *string `json:"link,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (g *GrantAdditionalInfo) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, g) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (g GrantAdditionalInfo) MarshalJSON() ([]byte, error) { return marshalShaped(g) }

// GrantAttachment is the `attachments` expand of GrantRecord.
type GrantAttachment struct {
	MimeType   *string `json:"mime_type,omitempty"`
	Name       *string `json:"name,omitempty"`
	PostedDate *string `json:"posted_date,omitempty"`
	ResourceID *string `json:"resource_id,omitempty"`
	Type       *string `json:"type,omitempty"`
	URL        *string `json:"url,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (g *GrantAttachment) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, g) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (g GrantAttachment) MarshalJSON() ([]byte, error) { return marshalShaped(g) }

// GrantCFDANumber is the `cfda_numbers` expand of GrantRecord.
type GrantCFDANumber struct {
	Number *string `json:"number,omitempty"`
	Title  *string `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (g *GrantCFDANumber) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, g) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (g GrantCFDANumber) MarshalJSON() ([]byte, error) { return marshalShaped(g) }

// GrantFundingDetails is the `funding_details` expand of GrantRecord.
type GrantFundingDetails struct {
	AwardCeiling           *int `json:"award_ceiling,omitempty"`
	AwardFloor             *int `json:"award_floor,omitempty"`
	EstimatedTotalFunding  *int `json:"estimated_total_funding,omitempty"`
	ExpectedNumberOfAwards *int `json:"expected_number_of_awards,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (g *GrantFundingDetails) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, g) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (g GrantFundingDetails) MarshalJSON() ([]byte, error) { return marshalShaped(g) }

// GrantImportantDates is the `important_dates` expand of GrantRecord.
type GrantImportantDates struct {
	EstimatedApplicationResponseDate            *string `json:"estimated_application_response_date,omitempty"`
	EstimatedApplicationResponseDateDescription *string `json:"estimated_application_response_date_description,omitempty"`
	EstimatedProjectStartDate                   *string `json:"estimated_project_start_date,omitempty"`
	EstimatedSynopsisPostDate                   *string `json:"estimated_synopsis_post_date,omitempty"`
	PostedDate                                  *string `json:"posted_date,omitempty"`
	ResponseDate                                *string `json:"response_date,omitempty"`
	ResponseDateDescription                     *string `json:"response_date_description,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (g *GrantImportantDates) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, g) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (g GrantImportantDates) MarshalJSON() ([]byte, error) { return marshalShaped(g) }

// NoticeAddress is the `address` expand of NoticeRecord.
type NoticeAddress struct {
	City    *string `json:"city,omitempty"`
	Country *string `json:"country,omitempty"`
	State   *string `json:"state,omitempty"`
	Zip     *string `json:"zip,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (n *NoticeAddress) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, n) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (n NoticeAddress) MarshalJSON() ([]byte, error) { return marshalShaped(n) }

// NoticeArchive is the `archive` expand of NoticeRecord.
type NoticeArchive struct {
	Date *string `json:"date,omitempty"`
	Type *string `json:"type,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (n *NoticeArchive) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, n) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (n NoticeArchive) MarshalJSON() ([]byte, error) { return marshalShaped(n) }

// NoticeMeta is the `meta` expand of NoticeRecord.
type NoticeMeta struct {
	Link            *string     `json:"link,omitempty"`
	NoticeType      *NoticeType `json:"notice_type,omitempty"`
	ParentNoticeID  *string     `json:"parent_notice_id,omitempty"`
	RelatedNoticeID *string     `json:"related_notice_id,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (n *NoticeMeta) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, n) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (n NoticeMeta) MarshalJSON() ([]byte, error) { return marshalShaped(n) }

// NoticeOpportunity is the `opportunity` expand of NoticeRecord.
type NoticeOpportunity struct {
	Link          *string `json:"link,omitempty"`
	OpportunityID *string `json:"opportunity_id,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (n *NoticeOpportunity) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, n) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (n NoticeOpportunity) MarshalJSON() ([]byte, error) { return marshalShaped(n) }

// NoticeType is the `notice_type` expand of OpportunityRecord and NoticeRecord.
type NoticeType struct {
	Code *string `json:"code,omitempty"`
	Type *string `json:"type,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (n *NoticeType) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, n) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (n NoticeType) MarshalJSON() ([]byte, error) { return marshalShaped(n) }

// OpportunityAttachment is the `attachments` expand of OpportunityRecord and NoticeRecord.
type OpportunityAttachment struct {
	AttachmentID     *string `json:"attachment_id,omitempty"`
	DocRole          *string `json:"doc_role,omitempty"`
	DocRoleAlt       *string `json:"doc_role_alt,omitempty"`
	ExtractedText    *string `json:"extracted_text,omitempty"`
	ExtractionStatus *string `json:"extraction_status,omitempty"`
	FileSize         *int    `json:"file_size,omitempty"`
	MimeType         *string `json:"mime_type,omitempty"`
	Name             *string `json:"name,omitempty"`
	PostedDate       *string `json:"posted_date,omitempty"`
	ResourceID       *string `json:"resource_id,omitempty"`
	Type             *string `json:"type,omitempty"`
	URL              *string `json:"url,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OpportunityAttachment) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OpportunityAttachment) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OpportunityAward is the `awards` expand of OpportunityRecord.
type OpportunityAward struct {
	AwardAmount   *string `json:"award_amount,omitempty"`
	AwardDate     *string `json:"award_date,omitempty"`
	AwardNumber   *string `json:"award_number,omitempty"`
	Awardee       *string `json:"awardee,omitempty"`
	AwardeeUEI    *string `json:"awardee_uei,omitempty"`
	NoticeID      *string `json:"notice_id,omitempty"`
	OpportunityID *string `json:"opportunity_id,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OpportunityAward) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OpportunityAward) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OpportunityContact is the `primary_contact` and `secondary_contact` expands of OpportunityRecord and NoticeRecord.
type OpportunityContact struct {
	Email    *string `json:"email,omitempty"`
	Fax      *string `json:"fax,omitempty"`
	FullName *string `json:"full_name,omitempty"`
	Phone    *string `json:"phone,omitempty"`
	Title    *string `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OpportunityContact) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OpportunityContact) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OpportunityDepartment is the `department` expand of OpportunityRecord.
type OpportunityDepartment struct {
	Abbreviation               *string `json:"abbreviation,omitempty"`
	CGAC                       *string `json:"cgac,omitempty"`
	Code                       *int    `json:"code,omitempty"`
	CongressionalJustification *string `json:"congressional_justification,omitempty"`
	Description                *string `json:"description,omitempty"`
	Name                       *string `json:"name,omitempty"`
	Website                    *string `json:"website,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OpportunityDepartment) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OpportunityDepartment) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OpportunityLatestNotice is the `latest_notice` expand of OpportunityRecord.
type OpportunityLatestNotice struct {
	Link     *string `json:"link,omitempty"`
	NoticeID *string `json:"notice_id,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OpportunityLatestNotice) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OpportunityLatestNotice) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OpportunityMeta is the `meta` expand of OpportunityRecord.
type OpportunityMeta struct {
	AttachmentsCount *int        `json:"attachments_count,omitempty"`
	FilesCount       *int        `json:"files_count,omitempty"`
	LinksCount       *int        `json:"links_count,omitempty"`
	NoticeType       *NoticeType `json:"notice_type,omitempty"`
	NoticesCount     *int        `json:"notices_count,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OpportunityMeta) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OpportunityMeta) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OpportunityNoticeHistory is the `notice_history` expand of OpportunityRecord.
type OpportunityNoticeHistory struct {
	Deleted            *bool   `json:"deleted,omitempty"`
	Index              *string `json:"index,omitempty"`
	Latest             *bool   `json:"latest,omitempty"`
	NoticeID           *string `json:"notice_id,omitempty"`
	NoticeTypeCode     *string `json:"notice_type_code,omitempty"`
	ParentNoticeID     *string `json:"parent_notice_id,omitempty"`
	PostedDate         *string `json:"posted_date,omitempty"`
	RelatedNoticeID    *string `json:"related_notice_id,omitempty"`
	SolicitationNumber *string `json:"solicitation_number,omitempty"`
	Title              *string `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OpportunityNoticeHistory) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OpportunityNoticeHistory) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OpportunityPlaceOfPerformance is the `place_of_performance` expand of OpportunityRecord and NoticeRecord.
type OpportunityPlaceOfPerformance struct {
	City          *string `json:"city,omitempty"`
	Country       *string `json:"country,omitempty"`
	State         *string `json:"state,omitempty"`
	StreetAddress *string `json:"street_address,omitempty"`
	Zip           *string `json:"zip,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OpportunityPlaceOfPerformance) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, o)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OpportunityPlaceOfPerformance) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OpportunitySetAside is the `set_aside` expand of OpportunityRecord and NoticeRecord.
type OpportunitySetAside struct {
	Code        *string `json:"code,omitempty"`
	Description *string `json:"description,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON also accepts the bare string a shape naming the field without parentheses returns, into Description.
func (o *OpportunitySetAside) UnmarshalJSON(data []byte) error {
	if s, ok := bareString(data); ok {
		o.Description = &s
		return nil
	}
	return unmarshalShaped(data, o)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OpportunitySetAside) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// SbirSolicitationDocument is the `documents` expand of SbirSolicitationRecord.
type SbirSolicitationDocument struct {
	CycleName        *string `json:"cycle_name,omitempty"`
	DocumentID       *string `json:"document_id,omitempty"`
	ExtractionStatus *string `json:"extraction_status,omitempty"`
	FileSize         *int    `json:"file_size,omitempty"`
	Filename         *string `json:"filename,omitempty"`
	NChars           *int    `json:"n_chars,omitempty"`
	NPages           *int    `json:"n_pages,omitempty"`
	S3Key            *string `json:"s3_key,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SbirSolicitationDocument) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SbirSolicitationDocument) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SbirSolicitationTopic is the `topics` expand of SbirSolicitationRecord.
type SbirSolicitationTopic struct {
	Agency      *string `json:"agency,omitempty"`
	CloseDate   *string `json:"close_date,omitempty"`
	Title       *string `json:"title,omitempty"`
	TopicID     *string `json:"topic_id,omitempty"`
	TopicNumber *string `json:"topic_number,omitempty"`
	TopicURL    *string `json:"topic_url,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SbirSolicitationTopic) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SbirSolicitationTopic) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SbirTopicGrant is the `grant` expand of SbirTopicRecord.
type SbirTopicGrant struct {
	GrantID           *int    `json:"grant_id,omitempty"`
	OpportunityNumber *string `json:"opportunity_number,omitempty"`
	ResponseDate      *string `json:"response_date,omitempty"`
	Title             *string `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SbirTopicGrant) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SbirTopicGrant) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SbirTopicOpportunity is the `opportunity` expand of SbirTopicRecord.
type SbirTopicOpportunity struct {
	OpportunityID      *string `json:"opportunity_id,omitempty"`
	ResponseDeadline   *string `json:"response_deadline,omitempty"`
	SolicitationNumber *string `json:"solicitation_number,omitempty"`
	Title              *string `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SbirTopicOpportunity) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SbirTopicOpportunity) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SbirTopicSolicitation is the `solicitation` expand of SbirTopicRecord.
type SbirTopicSolicitation struct {
	CycleName          *string `json:"cycle_name,omitempty"`
	EndDate            *string `json:"end_date,omitempty"`
	OutOfCycle         *bool   `json:"out_of_cycle,omitempty"`
	Program            *string `json:"program,omitempty"`
	SolicitationID     *string `json:"solicitation_id,omitempty"`
	SolicitationNumber *string `json:"solicitation_number,omitempty"`
	SolicitationStatus *string `json:"solicitation_status,omitempty"`
	StartDate          *string `json:"start_date,omitempty"`
	Title              *string `json:"title,omitempty"`
	Year               *int    `json:"year,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SbirTopicSolicitation) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SbirTopicSolicitation) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledForecastEstimatedValue is the `estimated_value` expand of SledForecastRecord.
type SledForecastEstimatedValue struct {
	Max *float64 `json:"max,omitempty"`
	Min *float64 `json:"min,omitempty"`
	Raw *string  `json:"raw,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledForecastEstimatedValue) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, s)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledForecastEstimatedValue) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledOpportunityAttachment is the `attachments` expand of SledOpportunityRecord.
type SledOpportunityAttachment struct {
	CharCount          *int    `json:"char_count,omitempty"`
	Checksum           *string `json:"checksum,omitempty"`
	DownloadStatus     *string `json:"download_status,omitempty"`
	Extension          *string `json:"extension,omitempty"`
	ExtractedText      *string `json:"extracted_text,omitempty"`
	ExtractionStatus   *string `json:"extraction_status,omitempty"`
	FirstSeenAt        *string `json:"first_seen_at,omitempty"`
	IsContested        *bool   `json:"is_contested,omitempty"`
	IsGeneratedSummary *bool   `json:"is_generated_summary,omitempty"`
	MimeType           *string `json:"mime_type,omitempty"`
	Name               *string `json:"name,omitempty"`
	Pages              *int    `json:"pages,omitempty"`
	SizeBytes          *int    `json:"size_bytes,omitempty"`
	WordCount          *int    `json:"word_count,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledOpportunityAttachment) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledOpportunityAttachment) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledOpportunityMeta is the `meta` expand of SledOpportunityRecord.
type SledOpportunityMeta struct {
	AttachmentCount          *int    `json:"attachment_count,omitempty"`
	JurisdictionDeclared     *bool   `json:"jurisdiction_declared,omitempty"`
	LastChangeSourceDeclared *bool   `json:"last_change_source_declared,omitempty"`
	LastRevisionKind         *string `json:"last_revision_kind,omitempty"`
	RevisionCount            *int    `json:"revision_count,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledOpportunityMeta) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledOpportunityMeta) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledOpportunityRevision is the `revisions` expand of SledOpportunityRecord.
type SledOpportunityRevision struct {
	ChangedFields  []string       `json:"changed_fields,omitempty"`
	Changes        map[string]any `json:"changes,omitempty"`
	Kind           *string        `json:"kind,omitempty"`
	ObservedAt     *string        `json:"observed_at,omitempty"`
	Sequence       *int           `json:"sequence,omitempty"`
	SourceDeclared *bool          `json:"source_declared,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledOpportunityRevision) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledOpportunityRevision) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SledOrganization is the `organization` expand of SledOpportunityRecord and SledForecastRecord.
type SledOrganization struct {
	Agency *string `json:"agency,omitempty"`
	Level  *string `json:"level,omitempty"`
	State  *string `json:"state,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SledOrganization) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SledOrganization) MarshalJSON() ([]byte, error) { return marshalShaped(s) }
