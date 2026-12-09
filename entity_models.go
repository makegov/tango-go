package tango

// EntityRecord is one SAM.gov entity, as ListEntities and GetEntity return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type EntityRecord struct {
	AdditionalWebsite        *string                 `json:"additional_website,omitempty"`
	BusinessTypes            []CodeDescription       `json:"business_types,omitempty"`
	CAGECode                 *string                 `json:"cage_code,omitempty"`
	Capabilities             *string                 `json:"capabilities,omitempty"`
	CapabilitiesLink         *string                 `json:"capabilities_link,omitempty"`
	CongressionalDistrict    *string                 `json:"congressional_district,omitempty"`
	CountryOfIncorporation   *CodeDescription        `json:"country_of_incorporation,omitempty"`
	County                   *string                 `json:"county,omitempty"`
	CurrentPrincipals        *string                 `json:"current_principals,omitempty"`
	DBAName                  *string                 `json:"dba_name,omitempty"`
	Description              *string                 `json:"description,omitempty"`
	DisplayName              *string                 `json:"display_name,omitempty"`
	DoDAAC                   *string                 `json:"dodaac,omitempty"`
	EmailAddress             *string                 `json:"email_address,omitempty"`
	EntityDivisionName       *string                 `json:"entity_division_name,omitempty"`
	EntityDivisionNumber     *string                 `json:"entity_division_number,omitempty"`
	EntityStartDate          *string                 `json:"entity_start_date,omitempty"`
	EntityStructure          *CodeDescription        `json:"entity_structure,omitempty"`
	EntityType               *CodeDescription        `json:"entity_type,omitempty"`
	EntityURL                *string                 `json:"entity_url,omitempty"`
	EvsSource                *string                 `json:"evs_source,omitempty"`
	ExclusionStatusFlag      *string                 `json:"exclusion_status_flag,omitempty"`
	ExclusionURL             *string                 `json:"exclusion_url,omitempty"`
	FederalObligations       *FederalObligations     `json:"federal_obligations,omitempty"`
	FiscalYearEndCloseDate   *string                 `json:"fiscal_year_end_close_date,omitempty"`
	G2XAbout                 *string                 `json:"g2x_about,omitempty"`
	G2XAISummary             *string                 `json:"g2x_ai_summary,omitempty"`
	G2XEmployeeCount         *string                 `json:"g2x_employee_count,omitempty"`
	HighestOwner             *EntityRef              `json:"highest_owner,omitempty"`
	ImmediateOwner           *EntityRef              `json:"immediate_owner,omitempty"`
	Keywords                 *string                 `json:"keywords,omitempty"`
	LastUpdateDate           *string                 `json:"last_update_date,omitempty"`
	LegalBusinessName        *string                 `json:"legal_business_name,omitempty"`
	MailingAddress           *EntityAddress          `json:"mailing_address,omitempty"`
	NAICSCodes               []EntityNAICSCode       `json:"naics_codes,omitempty"`
	NAICSSmallCodes          []string                `json:"naics_small_codes,omitempty"`
	NonFedGovtCertifications *string                 `json:"non_fed_govt_certifications,omitempty"`
	OrganizationStructure    *CodeDescription        `json:"organization_structure,omitempty"`
	PastPerformance          *EntityPastPerformance  `json:"past_performance,omitempty"`
	PhysicalAddress          *EntityAddress          `json:"physical_address,omitempty"`
	PrimaryNAICS             *string                 `json:"primary_naics,omitempty"`
	ProfitStructure          *CodeDescription        `json:"profit_structure,omitempty"`
	PSCCodes                 []string                `json:"psc_codes,omitempty"`
	PublicDisplayFlag        *bool                   `json:"public_display_flag,omitempty"`
	PurposeOfRegistration    *CodeDescription        `json:"purpose_of_registration,omitempty"`
	Registered               *bool                   `json:"registered,omitempty"`
	RegistrationStatus       *bool                   `json:"registration_status,omitempty"`
	Relationships            []EntityRelationship    `json:"relationships,omitempty"`
	SAMActivationDate        *string                 `json:"sam_activation_date,omitempty"`
	SAMExpirationDate        *string                 `json:"sam_expiration_date,omitempty"`
	SAMRegistrationDate      *string                 `json:"sam_registration_date,omitempty"`
	SBABusinessTypes         []EntitySBABusinessType `json:"sba_business_types,omitempty"`
	SpecialEquipMaterial     *string                 `json:"special_equip_material,omitempty"`
	StateOfIncorporation     *CodeDescription        `json:"state_of_incorporation,omitempty"`
	SubmissionDate           *string                 `json:"submission_date,omitempty"`
	UEI                      *string                 `json:"uei,omitempty"`
	UEICreationDate          *string                 `json:"uei_creation_date,omitempty"`
	UEIExpirationDate        *string                 `json:"uei_expiration_date,omitempty"`
	UEIStatus                *bool                   `json:"uei_status,omitempty"`
	UUID                     *string                 `json:"uuid,omitempty"`
	Workforce                *EntityWorkforce        `json:"workforce,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *EntityRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (e EntityRecord) MarshalJSON() ([]byte, error) { return marshalShaped(e) }

// OrganizationRecord is one federal organization, as ListOrganizations and GetOrganization return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type OrganizationRecord struct {
	AACCode             *string                          `json:"aac_code,omitempty"`
	Agency              *AgencyRef                       `json:"agency,omitempty"`
	Ancestors           []OrganizationAncestor           `json:"ancestors,omitempty"`
	BudgetAppropriation *OrganizationBudgetAppropriation `json:"budget_appropriation,omitempty"`
	BudgetSpending      *OrganizationBudgetSpending      `json:"budget_spending,omitempty"`
	CanonicalCode       *string                          `json:"canonical_code,omitempty"`
	CGAC                *string                          `json:"cgac,omitempty"`
	Children            []OrganizationRef                `json:"children,omitempty"`
	Code                *string                          `json:"code,omitempty"`
	Department          *AgencyRef                       `json:"department,omitempty"`
	Description         *string                          `json:"description,omitempty"`
	EndDate             *string                          `json:"end_date,omitempty"`
	FHKey               *string                          `json:"fh_key,omitempty"`
	FPDSCode            *string                          `json:"fpds_code,omitempty"`
	FPDSOrgID           *string                          `json:"fpds_org_id,omitempty"`
	FullParentPathName  *string                          `json:"full_parent_path_name,omitempty"`
	IsActive            *bool                            `json:"is_active,omitempty"`
	Key                 *string                          `json:"key,omitempty"`
	L1FHKey             *string                          `json:"l1_fh_key,omitempty"`
	L2FHKey             *string                          `json:"l2_fh_key,omitempty"`
	L3FHKey             *string                          `json:"l3_fh_key,omitempty"`
	L4FHKey             *string                          `json:"l4_fh_key,omitempty"`
	L5FHKey             *string                          `json:"l5_fh_key,omitempty"`
	L6FHKey             *string                          `json:"l6_fh_key,omitempty"`
	L7FHKey             *string                          `json:"l7_fh_key,omitempty"`
	L8FHKey             *string                          `json:"l8_fh_key,omitempty"`
	Level               *int                             `json:"level,omitempty"`
	Logo                *string                          `json:"logo,omitempty"`
	ModStatus           *string                          `json:"mod_status,omitempty"`
	Name                *string                          `json:"name,omitempty"`
	ObligationRank      *int                             `json:"obligation_rank,omitempty"`
	Obligations         *float64                         `json:"obligations,omitempty"`
	Parent              *OrganizationRef                 `json:"parent,omitempty"`
	ParentFHKey         *string                          `json:"parent_fh_key,omitempty"`
	ShortName           *string                          `json:"short_name,omitempty"`
	StartDate           *string                          `json:"start_date,omitempty"`
	Summary             *string                          `json:"summary,omitempty"`
	TotalObligations    *float64                         `json:"total_obligations,omitempty"`
	TreeObligations     *float64                         `json:"tree_obligations,omitempty"`
	Type                *string                          `json:"type,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OrganizationRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OrganizationRecord) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OfficeRecord is one contracting office, as ListOffices and GetOffice return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type OfficeRecord struct {
	Agency         *AgencyRef        `json:"agency,omitempty"`
	AgencyCode     *string           `json:"agency_code,omitempty"`
	AgencyName     *string           `json:"agency_name,omitempty"`
	Code           *string           `json:"code,omitempty"`
	Department     *DepartmentRecord `json:"department,omitempty"`
	DepartmentCode *int              `json:"department_code,omitempty"`
	DepartmentName *string           `json:"department_name,omitempty"`
	Name           *string           `json:"name,omitempty"`
	OfficeCode     *string           `json:"office_code,omitempty"`
	OfficeName     *string           `json:"office_name,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OfficeRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OfficeRecord) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// BudgetAccountRecord is one budget account-year, as ListBudgetAccounts and GetBudgetAccount return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type BudgetAccountRecord struct {
	AccountCategory                     *string                  `json:"account_category,omitempty"`
	AccountNarrativeExcerpt             *string                  `json:"account_narrative_excerpt,omitempty"`
	AccountTitle                        *string                  `json:"account_title,omitempty"`
	ActualVsRequestedContract           *float64                 `json:"actual_vs_requested_contract,omitempty"`
	ActualVsRequestedContractCapped     *float64                 `json:"actual_vs_requested_contract_capped,omitempty"`
	ActualVsRequestedContractCappedFlag *bool                    `json:"actual_vs_requested_contract_capped_flag,omitempty"`
	AgencyCode                          *string                  `json:"agency_code,omitempty"`
	AgencyName                          *string                  `json:"agency_name,omitempty"`
	Appendix                            *BudgetAccountAppendix   `json:"appendix,omitempty"`
	AppendixPDFURL                      *string                  `json:"appendix_pdf_url,omitempty"`
	Apportioned                         *float64                 `json:"apportioned,omitempty"`
	ApportionedToEnactedPct             *float64                 `json:"apportioned_to_enacted_pct,omitempty"`
	ApportionedToEnactedPctCapped       *float64                 `json:"apportioned_to_enacted_pct_capped,omitempty"`
	ApportionedToEnactedPctCappedFlag   *bool                    `json:"apportioned_to_enacted_pct_capped_flag,omitempty"`
	AssistanceObligated                 *float64                 `json:"assistance_obligated,omitempty"`
	AssistanceOutlayed                  *float64                 `json:"assistance_outlayed,omitempty"`
	AssistanceShareCappedFlag           *bool                    `json:"assistance_share_capped_flag,omitempty"`
	AssistanceShareOfObligated          *float64                 `json:"assistance_share_of_obligated,omitempty"`
	AssistanceShareOfObligatedCapped    *float64                 `json:"assistance_share_of_obligated_capped,omitempty"`
	AttributionConfidence               *string                  `json:"attribution_confidence,omitempty"`
	AttributionStatus                   *string                  `json:"attribution_status,omitempty"`
	BaGrowthNextYear                    *float64                 `json:"ba_growth_next_year,omitempty"`
	BaGrowthNextYearPct                 *float64                 `json:"ba_growth_next_year_pct,omitempty"`
	BEACategory                         *string                  `json:"bea_category,omitempty"`
	BureauName                          *string                  `json:"bureau_name,omitempty"`
	ContractObligated                   *float64                 `json:"contract_obligated,omitempty"`
	ContractObligated5yrCAGR            *float64                 `json:"contract_obligated_5yr_cagr,omitempty"`
	ContractObligatedEstimated          *float64                 `json:"contract_obligated_estimated,omitempty"`
	ContractObligatedYoYPct             *float64                 `json:"contract_obligated_yoy_pct,omitempty"`
	ContractOutlayed                    *float64                 `json:"contract_outlayed,omitempty"`
	ContractShareCappedFlag             *bool                    `json:"contract_share_capped_flag,omitempty"`
	ContractShareOfObligated            *float64                 `json:"contract_share_of_obligated,omitempty"`
	ContractShareOfObligatedCapped      *float64                 `json:"contract_share_of_obligated_capped,omitempty"`
	Created                             *string                  `json:"created,omitempty"`
	DataThroughPeriod                   *int                     `json:"data_through_period,omitempty"`
	EnactedBa                           *float64                 `json:"enacted_ba,omitempty"`
	EnactedBa5yrCAGR                    *float64                 `json:"enacted_ba_5yr_cagr,omitempty"`
	EnactedBaYoYPct                     *float64                 `json:"enacted_ba_yoy_pct,omitempty"`
	EnactedToRequestedPct               *float64                 `json:"enacted_to_requested_pct,omitempty"`
	EnactedToRequestedPctCapped         *float64                 `json:"enacted_to_requested_pct_capped,omitempty"`
	EnactedToRequestedPctCappedFlag     *bool                    `json:"enacted_to_requested_pct_capped_flag,omitempty"`
	FederalAccountSymbol                *string                  `json:"federal_account_symbol,omitempty"`
	FiscalYear                          *int                     `json:"fiscal_year,omitempty"`
	ID                                  *int                     `json:"id,omitempty"`
	Modified                            *string                  `json:"modified,omitempty"`
	NContracts                          *int                     `json:"n_contracts,omitempty"`
	NGrants                             *int                     `json:"n_grants,omitempty"`
	NUniqueContractRecipients           *int                     `json:"n_unique_contract_recipients,omitempty"`
	NUniqueGrantRecipients              *int                     `json:"n_unique_grant_recipients,omitempty"`
	Narratives                          []BudgetAccountNarrative `json:"narratives,omitempty"`
	NextYearRequestedBa                 *float64                 `json:"next_year_requested_ba,omitempty"`
	ObligatedToApportionedPct           *float64                 `json:"obligated_to_apportioned_pct,omitempty"`
	ObligatedToApportionedPctCapped     *float64                 `json:"obligated_to_apportioned_pct_capped,omitempty"`
	ObligatedToApportionedPctCappedFlag *bool                    `json:"obligated_to_apportioned_pct_capped_flag,omitempty"`
	ObligatedToEnactedPct               *float64                 `json:"obligated_to_enacted_pct,omitempty"`
	ObligatedToEnactedPctCapped         *float64                 `json:"obligated_to_enacted_pct_capped,omitempty"`
	ObligatedToEnactedPctCappedFlag     *bool                    `json:"obligated_to_enacted_pct_capped_flag,omitempty"`
	ObligatedTotal                      *float64                 `json:"obligated_total,omitempty"`
	ObligatedYoYPct                     *float64                 `json:"obligated_yoy_pct,omitempty"`
	OnOffBudget                         *string                  `json:"on_off_budget,omitempty"`
	Organization                        *AwardOffice             `json:"organization,omitempty"`
	OrganizationID                      *string                  `json:"organization_id,omitempty"`
	OutlayedToObligatedPct              *float64                 `json:"outlayed_to_obligated_pct,omitempty"`
	OutlayedToObligatedPctCapped        *float64                 `json:"outlayed_to_obligated_pct_capped,omitempty"`
	OutlayedToObligatedPctCappedFlag    *bool                    `json:"outlayed_to_obligated_pct_capped_flag,omitempty"`
	OutlayedTotal                       *float64                 `json:"outlayed_total,omitempty"`
	RequestedBa                         *float64                 `json:"requested_ba,omitempty"`
	RequestedContractualServices        *float64                 `json:"requested_contractual_services,omitempty"`
	RequestedPersonnelShare             *float64                 `json:"requested_personnel_share,omitempty"`
	SourceAnomalies                     []BudgetSourceAnomaly    `json:"source_anomalies,omitempty"`
	SubfunctionCode                     *string                  `json:"subfunction_code,omitempty"`
	TopContractRecipients               []string                 `json:"top_contract_recipients,omitempty"`
	TopGrantRecipients                  []string                 `json:"top_grant_recipients,omitempty"`
	UnlinkedObligated                   *float64                 `json:"unlinked_obligated,omitempty"`
	UnobligatedBalance                  *float64                 `json:"unobligated_balance,omitempty"`
	UnobligatedPct                      *float64                 `json:"unobligated_pct,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (b *BudgetAccountRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, b) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (b BudgetAccountRecord) MarshalJSON() ([]byte, error) { return marshalShaped(b) }

// ItDashboardInvestmentRecord is one federal IT investment, as ListItDashboard and GetItDashboard return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type ItDashboardInvestmentRecord struct {
	AgencyCode          *int                          `json:"agency_code,omitempty"`
	AgencyName          *string                       `json:"agency_name,omitempty"`
	BureauCode          *int                          `json:"bureau_code,omitempty"`
	BureauName          *string                       `json:"bureau_name,omitempty"`
	BusinessCaseHTML    *string                       `json:"business_case_html,omitempty"`
	CIOEvaluation       []map[string]any              `json:"cio_evaluation,omitempty"`
	Contracts           []map[string]any              `json:"contracts,omitempty"`
	CostPoolsTowers     []map[string]any              `json:"cost_pools_towers,omitempty"`
	Details             *ItDashboardInvestmentDetails `json:"details,omitempty"`
	Funding             *ItDashboardInvestmentFunding `json:"funding,omitempty"`
	FundingSources      []map[string]any              `json:"funding_sources,omitempty"`
	InvestmentTitle     *string                       `json:"investment_title,omitempty"`
	OperationalAnalysis []map[string]any              `json:"operational_analysis,omitempty"`
	Organization        *AwardOffice                  `json:"organization,omitempty"`
	OrganizationID      *string                       `json:"organization_id,omitempty"`
	PartOfITPortfolio   *string                       `json:"part_of_it_portfolio,omitempty"`
	PerformanceActual   []map[string]any              `json:"performance_actual,omitempty"`
	PerformanceMetrics  []map[string]any              `json:"performance_metrics,omitempty"`
	Projects            []map[string]any              `json:"projects,omitempty"`
	TypeOfInvestment    *string                       `json:"type_of_investment,omitempty"`
	UII                 *string                       `json:"uii,omitempty"`
	UpdatedTime         *string                       `json:"updated_time,omitempty"`
	URL                 *string                       `json:"url,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (i *ItDashboardInvestmentRecord) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, i)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (i ItDashboardInvestmentRecord) MarshalJSON() ([]byte, error) { return marshalShaped(i) }

// ExclusionRecord is one SAM.gov exclusion, as ListExclusions and GetExclusion return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type ExclusionRecord struct {
	ActivateDate           *string        `json:"activate_date,omitempty"`
	AdditionalComments     *string        `json:"additional_comments,omitempty"`
	CAGECode               *string        `json:"cage_code,omitempty"`
	ClassificationType     *string        `json:"classification_type,omitempty"`
	CreateDate             *string        `json:"create_date,omitempty"`
	CtCode                 *string        `json:"ct_code,omitempty"`
	DelistedAt             *string        `json:"delisted_at,omitempty"`
	DisplayName            *string        `json:"display_name,omitempty"`
	DnbOpenData            *string        `json:"dnb_open_data,omitempty"`
	EntityName             *string        `json:"entity_name,omitempty"`
	EntityUEI              *string        `json:"entity_uei,omitempty"`
	EvsInvestigationStatus *string        `json:"evs_investigation_status,omitempty"`
	ExcludingAgencyCode    *string        `json:"excluding_agency_code,omitempty"`
	ExcludingAgencyName    *string        `json:"excluding_agency_name,omitempty"`
	ExclusionKey           *string        `json:"exclusion_key,omitempty"`
	ExclusionProgram       *string        `json:"exclusion_program,omitempty"`
	ExclusionType          *string        `json:"exclusion_type,omitempty"`
	FirstName              *string        `json:"first_name,omitempty"`
	IsCurrentlyExcluded    *bool          `json:"is_currently_excluded,omitempty"`
	IsFascsaOrder          *bool          `json:"is_fascsa_order,omitempty"`
	LastName               *string        `json:"last_name,omitempty"`
	MiddleName             *string        `json:"middle_name,omitempty"`
	MoreLocations          map[string]any `json:"more_locations,omitempty"`
	Npi                    *string        `json:"npi,omitempty"`
	Organization           *AwardOffice   `json:"organization,omitempty"`
	OrganizationID         *string        `json:"organization_id,omitempty"`
	Prefix                 *string        `json:"prefix,omitempty"`
	PrimaryAddress         map[string]any `json:"primary_address,omitempty"`
	References             map[string]any `json:"references,omitempty"`
	SecondaryAddress       map[string]any `json:"secondary_address,omitempty"`
	Suffix                 *string        `json:"suffix,omitempty"`
	TerminationDate        *string        `json:"termination_date,omitempty"`
	TerminationType        *string        `json:"termination_type,omitempty"`
	UEI                    *string        `json:"uei,omitempty"`
	UpdateDate             *string        `json:"update_date,omitempty"`
	VesselCallSign         *string        `json:"vessel_call_sign,omitempty"`
	VesselFlag             *string        `json:"vessel_flag,omitempty"`
	VesselGrt              *string        `json:"vessel_grt,omitempty"`
	VesselOwner            *string        `json:"vessel_owner,omitempty"`
	VesselTonnage          *string        `json:"vessel_tonnage,omitempty"`
	VesselType             *string        `json:"vessel_type,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *ExclusionRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (e ExclusionRecord) MarshalJSON() ([]byte, error) { return marshalShaped(e) }

// FederalRegisterDocumentRecord is one Federal Register document, as ListFederalRegisterDocuments and GetFederalRegisterDocument return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type FederalRegisterDocumentRecord struct {
	Abstract                   *string          `json:"abstract,omitempty"`
	Action                     *string          `json:"action,omitempty"`
	Agencies                   []map[string]any `json:"agencies,omitempty"`
	BodyHTMLURL                *string          `json:"body_html_url,omitempty"`
	CFRReferences              []map[string]any `json:"cfr_references,omitempty"`
	Citation                   *string          `json:"citation,omitempty"`
	CommentURL                 *string          `json:"comment_url,omitempty"`
	CommentsCloseOn            *string          `json:"comments_close_on,omitempty"`
	CorrectionOf               *string          `json:"correction_of,omitempty"`
	Corrections                []string         `json:"corrections,omitempty"`
	Dates                      *string          `json:"dates,omitempty"`
	DispositionNotes           *string          `json:"disposition_notes,omitempty"`
	DocketIDs                  []string         `json:"docket_ids,omitempty"`
	Dockets                    []map[string]any `json:"dockets,omitempty"`
	DocumentNumber             *string          `json:"document_number,omitempty"`
	EffectiveOn                *string          `json:"effective_on,omitempty"`
	EndPage                    *int             `json:"end_page,omitempty"`
	ExecutiveOrderNotes        *string          `json:"executive_order_notes,omitempty"`
	ExecutiveOrderNumber       *string          `json:"executive_order_number,omitempty"`
	HTMLURL                    *string          `json:"html_url,omitempty"`
	NotReceivedForPublication  *string          `json:"not_received_for_publication,omitempty"`
	PageLength                 *int             `json:"page_length,omitempty"`
	PDFURL                     *string          `json:"pdf_url,omitempty"`
	PresidentialDocumentNumber *string          `json:"presidential_document_number,omitempty"`
	ProclamationNumber         *string          `json:"proclamation_number,omitempty"`
	PublicInspectionPDFURL     *string          `json:"public_inspection_pdf_url,omitempty"`
	PublicationDate            *string          `json:"publication_date,omitempty"`
	RawTextURL                 *string          `json:"raw_text_url,omitempty"`
	RegulationIDNumberInfo     map[string]any   `json:"regulation_id_number_info,omitempty"`
	RegulationIDNumbers        []string         `json:"regulation_id_numbers,omitempty"`
	RegulationsDotGovInfo      map[string]any   `json:"regulations_dot_gov_info,omitempty"`
	RegulationsDotGovURL       *string          `json:"regulations_dot_gov_url,omitempty"`
	Significant                *bool            `json:"significant,omitempty"`
	SigningDate                *string          `json:"signing_date,omitempty"`
	StartPage                  *int             `json:"start_page,omitempty"`
	Subtype                    *string          `json:"subtype,omitempty"`
	Title                      *string          `json:"title,omitempty"`
	TOCDoc                     *string          `json:"toc_doc,omitempty"`
	TOCSubject                 *string          `json:"toc_subject,omitempty"`
	Topics                     []string         `json:"topics,omitempty"`
	Type                       *string          `json:"type,omitempty"`
	UUID                       *string          `json:"uuid,omitempty"`
	Volume                     *int             `json:"volume,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (f *FederalRegisterDocumentRecord) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, f)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (f FederalRegisterDocumentRecord) MarshalJSON() ([]byte, error) { return marshalShaped(f) }

// AwardAnnouncementRecord is one award announcement, as ListAwardAnnouncements and GetAwardAnnouncement return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type AwardAnnouncementRecord struct {
	ActionType          *string                    `json:"action_type,omitempty"`
	Amount              *float64                   `json:"amount,omitempty"`
	AnnouncementType    *string                    `json:"announcement_type,omitempty"`
	AwardDate           *string                    `json:"award_date,omitempty"`
	AwardKind           *string                    `json:"award_kind,omitempty"`
	AwardUUIDs          []string                   `json:"award_uuids,omitempty"`
	AwardeeCount        *int                       `json:"awardee_count,omitempty"`
	Awardees            []AwardAnnouncementAwardee `json:"awardees,omitempty"`
	Civilian            *bool                      `json:"civilian,omitempty"`
	Component           *string                    `json:"component,omitempty"`
	ContractingActivity *string                    `json:"contracting_activity,omitempty"`
	Corrections         []map[string]any           `json:"corrections,omitempty"`
	IsModification      *bool                      `json:"is_modification,omitempty"`
	IsMultipleAward     *bool                      `json:"is_multiple_award,omitempty"`
	IsWithdrawn         *bool                      `json:"is_withdrawn,omitempty"`
	ObligatedAtAward    *float64                   `json:"obligated_at_award,omitempty"`
	Organization        *AwardOffice               `json:"organization,omitempty"`
	PIIDs               []string                   `json:"piids,omitempty"`
	PublishedDate       *string                    `json:"published_date,omitempty"`
	Source              *string                    `json:"source,omitempty"`
	SourceName          *string                    `json:"source_name,omitempty"`
	SourceRecordID      *string                    `json:"source_record_id,omitempty"`
	SourceURL           *string                    `json:"source_url,omitempty"`
	Text                *string                    `json:"text,omitempty"`
	Title               *string                    `json:"title,omitempty"`
	UUID                *string                    `json:"uuid,omitempty"`
	ValueKind           *string                    `json:"value_kind,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AwardAnnouncementRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AwardAnnouncementRecord) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AwardAnnouncementAwardee is the `awardees` expand of AwardAnnouncementRecord.
type AwardAnnouncementAwardee struct {
	Location      *string `json:"location,omitempty"`
	Name          *string `json:"name,omitempty"`
	SmallBusiness *bool   `json:"small_business,omitempty"`
	UEI           *string `json:"uei,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AwardAnnouncementAwardee) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AwardAnnouncementAwardee) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// BudgetAccountAppendix is the `appendix` expand of BudgetAccountRecord.
type BudgetAccountAppendix struct {
	AgencyCode              *string        `json:"agency_code,omitempty"`
	AppendixGranuleID       *string        `json:"appendix_granule_id,omitempty"`
	AppendixPDFURL          *string        `json:"appendix_pdf_url,omitempty"`
	FederalAccountSymbol    *string        `json:"federal_account_symbol,omitempty"`
	FiscalYear              *int           `json:"fiscal_year,omitempty"`
	HasObjectClassification *bool          `json:"has_object_classification,omitempty"`
	HasProgramFinancing     *bool          `json:"has_program_financing,omitempty"`
	NProgramActivities      *int           `json:"n_program_activities,omitempty"`
	NarrativeLength         *int           `json:"narrative_length,omitempty"`
	OnOffBudget             *string        `json:"on_off_budget,omitempty"`
	Request                 map[string]any `json:"request,omitempty"`
	SubfunctionCode         *string        `json:"subfunction_code,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (b *BudgetAccountAppendix) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, b) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (b BudgetAccountAppendix) MarshalJSON() ([]byte, error) { return marshalShaped(b) }

// BudgetAccountNarrative is the `narratives` expand of BudgetAccountRecord.
type BudgetAccountNarrative struct {
	AccountCode          *string  `json:"account_code,omitempty"`
	AccountHeading       *string  `json:"account_heading,omitempty"`
	AgencyCode           *string  `json:"agency_code,omitempty"`
	AgencyTitle          *string  `json:"agency_title,omitempty"`
	AppropriationsLength *int     `json:"appropriations_length,omitempty"`
	AppropriationsText   *string  `json:"appropriations_text,omitempty"`
	BudgetYear           *int     `json:"budget_year,omitempty"`
	BureauTitle          *string  `json:"bureau_title,omitempty"`
	DateIssued           *string  `json:"date_issued,omitempty"`
	FederalAccountSymbol *string  `json:"federal_account_symbol,omitempty"`
	FiscalYear           *int     `json:"fiscal_year,omitempty"`
	FundType             *string  `json:"fund_type,omitempty"`
	GranuleID            *string  `json:"granule_id,omitempty"`
	GranuleTitle         *string  `json:"granule_title,omitempty"`
	NarrativeID          *string  `json:"narrative_id,omitempty"`
	NarrativeLength      *int     `json:"narrative_length,omitempty"`
	NarrativeText        *string  `json:"narrative_text,omitempty"`
	Notes                []string `json:"notes,omitempty"`
	OnOffBudget          *string  `json:"on_off_budget,omitempty"`
	SourceURL            *string  `json:"source_url,omitempty"`
	SubaccountCode       *string  `json:"subaccount_code,omitempty"`
	SubfunctionCode      *string  `json:"subfunction_code,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (b *BudgetAccountNarrative) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, b) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (b BudgetAccountNarrative) MarshalJSON() ([]byte, error) { return marshalShaped(b) }

// EntityAddress is the `mailing_address` and `physical_address` expands of EntityRecord.
type EntityAddress struct {
	AddressLine1        *string `json:"address_line1,omitempty"`
	AddressLine2        *string `json:"address_line2,omitempty"`
	City                *string `json:"city,omitempty"`
	CountryCode         *string `json:"country_code,omitempty"`
	CountryName         *string `json:"country_name,omitempty"`
	County              *string `json:"county,omitempty"`
	CountyCode          *string `json:"county_code,omitempty"`
	FipsCode            *string `json:"fips_code,omitempty"`
	StateOrProvinceCode *string `json:"state_or_province_code,omitempty"`
	ZipCode             *string `json:"zip_code,omitempty"`
	ZipCodePlus4        *string `json:"zip_code_plus4,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *EntityAddress) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (e EntityAddress) MarshalJSON() ([]byte, error) { return marshalShaped(e) }

// EntityNAICSCode is the `naics_codes` expand of EntityRecord.
type EntityNAICSCode struct {
	Code             *string `json:"code,omitempty"`
	SBASmallBusiness *string `json:"sba_small_business,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *EntityNAICSCode) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (e EntityNAICSCode) MarshalJSON() ([]byte, error) { return marshalShaped(e) }

// EntityPastPerformance is the `past_performance` expand of EntityRecord.
type EntityPastPerformance struct {
	Summary     map[string]any   `json:"summary,omitempty"`
	TopAgencies []map[string]any `json:"top_agencies,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *EntityPastPerformance) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (e EntityPastPerformance) MarshalJSON() ([]byte, error) { return marshalShaped(e) }

// EntityRelationship is the `relationships` expand of EntityRecord.
type EntityRelationship struct {
	Confidence         *string `json:"confidence,omitempty"`
	DisplayName        *string `json:"display_name,omitempty"`
	Relation           *string `json:"relation,omitempty"`
	Source             *string `json:"source,omitempty"`
	Type               *string `json:"type,omitempty"`
	UEI                *string `json:"uei,omitempty"`
	VerificationMethod *string `json:"verification_method,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *EntityRelationship) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (e EntityRelationship) MarshalJSON() ([]byte, error) { return marshalShaped(e) }

// EntitySBABusinessType is the `sba_business_types` expand of EntityRecord.
type EntitySBABusinessType struct {
	Code        *string `json:"code,omitempty"`
	Description *string `json:"description,omitempty"`
	EntryDate   *string `json:"entry_date,omitempty"`
	ExitDate    *string `json:"exit_date,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *EntitySBABusinessType) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (e EntitySBABusinessType) MarshalJSON() ([]byte, error) { return marshalShaped(e) }

// EntityWorkforce is the `workforce` expand of EntityRecord.
type EntityWorkforce struct {
	LastVerified      *string  `json:"last_verified,omitempty"`
	LocationCount     *int     `json:"location_count,omitempty"`
	Locations         []string `json:"locations,omitempty"`
	NumberOfEmployees *string  `json:"number_of_employees,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *EntityWorkforce) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (e EntityWorkforce) MarshalJSON() ([]byte, error) { return marshalShaped(e) }

// ItDashboardInvestmentDetails is the `details` expand of ItDashboardInvestmentRecord.
type ItDashboardInvestmentDetails struct {
	BusinessCaseURL                         *string `json:"business_case_url,omitempty"`
	ChangeInStatus                          *string `json:"change_in_status,omitempty"`
	CurrentUII                              *string `json:"current_uii,omitempty"`
	InvestmentDescription                   *string `json:"investment_description,omitempty"`
	ITInfrastructureAndManagementType       *string `json:"it_infrastructure_and_management_type,omitempty"`
	LastUpdated                             *string `json:"last_updated,omitempty"`
	MissionDeliveryAndManagementSupportArea *string `json:"mission_delivery_and_management_support_area,omitempty"`
	MissionSupportInvestmentCategories      *string `json:"mission_support_investment_categories,omitempty"`
	NationalSecuritySystemIdentifier        *string `json:"national_security_system_identifier,omitempty"`
	PreviousUII                             *string `json:"previous_uii,omitempty"`
	PublicURLs                              *string `json:"public_urls,omitempty"`
	SharedServicesCategory                  *string `json:"shared_services_category,omitempty"`
	SharedServicesIdentifier                *string `json:"shared_services_identifier,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (i *ItDashboardInvestmentDetails) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, i)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (i ItDashboardInvestmentDetails) MarshalJSON() ([]byte, error) { return marshalShaped(i) }

// ItDashboardInvestmentFunding is the `funding` expand of ItDashboardInvestmentRecord.
type ItDashboardInvestmentFunding struct {
	Fy2020Contribution    *float64 `json:"fy2020_contribution,omitempty"`
	Fy2020InternalFunding *float64 `json:"fy2020_internal_funding,omitempty"`
	Fy2021Contribution    *float64 `json:"fy2021_contribution,omitempty"`
	Fy2021InternalFunding *float64 `json:"fy2021_internal_funding,omitempty"`
	Fy2022Contribution    *float64 `json:"fy2022_contribution,omitempty"`
	Fy2022InternalFunding *float64 `json:"fy2022_internal_funding,omitempty"`
	Fy2023Contribution    *float64 `json:"fy2023_contribution,omitempty"`
	Fy2023InternalFunding *float64 `json:"fy2023_internal_funding,omitempty"`
	Fy2024Contribution    *float64 `json:"fy2024_contribution,omitempty"`
	Fy2024InternalFunding *float64 `json:"fy2024_internal_funding,omitempty"`
	Fy2025Contribution    *float64 `json:"fy2025_contribution,omitempty"`
	Fy2025InternalFunding *float64 `json:"fy2025_internal_funding,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (i *ItDashboardInvestmentFunding) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, i)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (i ItDashboardInvestmentFunding) MarshalJSON() ([]byte, error) { return marshalShaped(i) }

// OrganizationAncestor is the `ancestors` expand of OrganizationRecord.
type OrganizationAncestor struct {
	FHKey     *string `json:"fh_key,omitempty"`
	Level     *int    `json:"level,omitempty"`
	Name      *string `json:"name,omitempty"`
	ShortName *string `json:"short_name,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OrganizationAncestor) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OrganizationAncestor) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OrganizationBudgetAppropriation is the `budget_appropriation` expand of OrganizationRecord.
type OrganizationBudgetAppropriation struct {
	CGAC        *string          `json:"cgac,omitempty"`
	FiscalYear  *int             `json:"fiscal_year,omitempty"`
	NAccounts   *int             `json:"n_accounts,omitempty"`
	Scope       *string          `json:"scope,omitempty"`
	Summary     map[string]any   `json:"summary,omitempty"`
	TopAccounts []map[string]any `json:"top_accounts,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OrganizationBudgetAppropriation) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, o)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OrganizationBudgetAppropriation) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OrganizationBudgetSpending is the `budget_spending` expand of OrganizationRecord.
type OrganizationBudgetSpending struct {
	FiscalYear     *int             `json:"fiscal_year,omitempty"`
	NOrgsInRollup  *int             `json:"n_orgs_in_rollup,omitempty"`
	OrganizationID *string          `json:"organization_id,omitempty"`
	Summary        map[string]any   `json:"summary,omitempty"`
	TopAccounts    []map[string]any `json:"top_accounts,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OrganizationBudgetSpending) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, o)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OrganizationBudgetSpending) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OrganizationRef is the `children` and `parent` expands of OrganizationRecord.
type OrganizationRef struct {
	CGAC      *string `json:"cgac,omitempty"`
	Code      *string `json:"code,omitempty"`
	FHKey     *string `json:"fh_key,omitempty"`
	IsActive  *bool   `json:"is_active,omitempty"`
	Key       *string `json:"key,omitempty"`
	Level     *int    `json:"level,omitempty"`
	Name      *string `json:"name,omitempty"`
	ShortName *string `json:"short_name,omitempty"`
	Type      *string `json:"type,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OrganizationRef) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OrganizationRef) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// ProtestDecision is the `decisions` expand of ProtestRecord.
type ProtestDecision struct {
	CourtlistenerURL *string `json:"courtlistener_url,omitempty"`
	DecisionDate     *string `json:"decision_date,omitempty"`
	DocumentType     *string `json:"document_type,omitempty"`
	DocumentURL      *string `json:"document_url,omitempty"`
	Judges           *string `json:"judges,omitempty"`
	Outcome          *string `json:"outcome,omitempty"`
	Title            *string `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (p *ProtestDecision) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, p) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (p ProtestDecision) MarshalJSON() ([]byte, error) { return marshalShaped(p) }

// ProtestDocket is the `dockets` expand of ProtestRecord.
type ProtestDocket struct {
	Agency             *string      `json:"agency,omitempty"`
	CaseNumber         *string      `json:"case_number,omitempty"`
	CaseType           *string      `json:"case_type,omitempty"`
	ChallengedParty    *string      `json:"challenged_party,omitempty"`
	DecisionDate       *string      `json:"decision_date,omitempty"`
	DecisionText       *string      `json:"decision_text,omitempty"`
	DecisionURL        *string      `json:"decision_url,omitempty"`
	Digest             *string      `json:"digest,omitempty"`
	DocketNumber       *string      `json:"docket_number,omitempty"`
	DocketURL          *string      `json:"docket_url,omitempty"`
	DueDate            *string      `json:"due_date,omitempty"`
	FiledDate          *string      `json:"filed_date,omitempty"`
	Judge              *string      `json:"judge,omitempty"`
	NAICSCode          *string      `json:"naics_code,omitempty"`
	Organization       *AwardOffice `json:"organization,omitempty"`
	Outcome            *string      `json:"outcome,omitempty"`
	OutcomeReason      *string      `json:"outcome_reason,omitempty"`
	PostedDate         *string      `json:"posted_date,omitempty"`
	Protester          *string      `json:"protester,omitempty"`
	SizeStandard       *string      `json:"size_standard,omitempty"`
	SolicitationNumber *string      `json:"solicitation_number,omitempty"`
	SourceSystem       *string      `json:"source_system,omitempty"`
	Title              *string      `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (p *ProtestDocket) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, p) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (p ProtestDocket) MarshalJSON() ([]byte, error) { return marshalShaped(p) }

// ProtestResolvedAgency is the `resolved_agency` expand of ProtestRecord.
type ProtestResolvedAgency struct {
	Key             *string `json:"key,omitempty"`
	MatchConfidence *string `json:"match_confidence,omitempty"`
	Name            *string `json:"name,omitempty"`
	Rationale       *string `json:"rationale,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (p *ProtestResolvedAgency) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, p) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (p ProtestResolvedAgency) MarshalJSON() ([]byte, error) { return marshalShaped(p) }

// ProtestResolvedProtester is the `resolved_protester` expand of ProtestRecord.
type ProtestResolvedProtester struct {
	MatchConfidence *string `json:"match_confidence,omitempty"`
	Name            *string `json:"name,omitempty"`
	Rationale       *string `json:"rationale,omitempty"`
	UEI             *string `json:"uei,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (p *ProtestResolvedProtester) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, p) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (p ProtestResolvedProtester) MarshalJSON() ([]byte, error) { return marshalShaped(p) }
