package tango

import "encoding/json"

// AssistanceAwardRecord is one financial-assistance award, as the grant, loan, direct-payment, and other assistance lists and gets return it.
//
// Its fields cover every field and expand the endpoints' shapes allow; the default shape fills the first block.
// Every field is a pointer (or a slice) so nil means "absent": a shape that leaves a field out, or a null the server sent, never reads as "" or 0.
// Extra keeps every key the struct doesn't name, such as the dotted keys of a flat response.
type AssistanceAwardRecord struct {
	// Key is the canonical award identifier every detail and sub-route URL takes.
	Key *string `json:"key,omitempty"`
	// FAIN is set on non-aggregate records and URI on aggregate ones.
	FAIN *string `json:"fain,omitempty"`
	URI  *string `json:"uri,omitempty"`

	// AwardDate is YYYY-MM-DD.
	AwardDate  *string `json:"award_date,omitempty"`
	FiscalYear *int    `json:"fiscal_year,omitempty"`

	AssistanceType *AssistanceTypeRef `json:"assistance_type,omitempty"`
	// RecordType is "1" (aggregate), "2" (non-aggregate) or "3" (non-aggregate to an individual, PII-redacted).
	RecordType *string `json:"record_type,omitempty"`

	// CFDANumber is the primary assistance listing number; AssistanceListing adds its catalog title and is nil when the catalog does not list the number.
	CFDANumber        *string               `json:"cfda_number,omitempty"`
	AssistanceListing *AssistanceListingRef `json:"assistance_listing,omitempty"`

	Title *string `json:"title,omitempty"`

	// PragmaticObligations is the money column comparable across the four endpoints: the obligation on grants and payments, the subsidy cost on loans.
	Obligated            *float64 `json:"obligated,omitempty"`
	PragmaticObligations *float64 `json:"pragmatic_obligations,omitempty"`
	FaceValueOfLoan      *float64 `json:"face_value_of_loan,omitempty"`
	LoanSubsidyCost      *float64 `json:"loan_subsidy_cost,omitempty"`

	AwardingOffice *AwardOffice `json:"awarding_office,omitempty"`
	FundingOffice  *AwardOffice `json:"funding_office,omitempty"`

	// Recipient is nil on aggregate and PII-redacted records (record types "1" and "3").
	Recipient *AssistanceRecipient `json:"recipient,omitempty"`

	PlaceOfPerformance  *AssistancePlaceOfPerformance  `json:"place_of_performance,omitempty"`
	PeriodOfPerformance *AssistancePeriodOfPerformance `json:"period_of_performance,omitempty"`

	AssistanceTypesCount              *int                             `json:"assistance_types_count,omitempty"`
	AwardAmountBasis                  *string                          `json:"award_amount_basis,omitempty"`
	AwardRecipientBasis               *string                          `json:"award_recipient_basis,omitempty"`
	AwardTotalFaceValueOfLoan         *float64                         `json:"award_total_face_value_of_loan,omitempty"`
	AwardTotalLoanSubsidyCost         *float64                         `json:"award_total_loan_subsidy_cost,omitempty"`
	AwardTotalNonFederalFunding       *float64                         `json:"award_total_non_federal_funding,omitempty"`
	AwardTotalObligated               *float64                         `json:"award_total_obligated,omitempty"`
	AwardTotalOutlayed                *float64                         `json:"award_total_outlayed,omitempty"`
	BusinessFundsIndicator            *string                          `json:"business_funds_indicator,omitempty"`
	Covid19Obligated                  *float64                         `json:"covid19_obligated,omitempty"`
	Covid19Outlayed                   *float64                         `json:"covid19_outlayed,omitempty"`
	DisasterEmergencyFundCodes        *string                          `json:"disaster_emergency_fund_codes,omitempty"`
	FederalAccountsFundingThisAward   *string                          `json:"federal_accounts_funding_this_award,omitempty"`
	FormerAwardKeys                   []string                         `json:"former_award_keys,omitempty"`
	FundingOpportunityGoalsText       *string                          `json:"funding_opportunity_goals_text,omitempty"`
	FundingOpportunityNumber          *string                          `json:"funding_opportunity_number,omitempty"`
	IIJAObligated                     *float64                         `json:"iija_obligated,omitempty"`
	IIJAOutlayed                      *float64                         `json:"iija_outlayed,omitempty"`
	IndirectCostFederalShareAmount    *float64                         `json:"indirect_cost_federal_share_amount,omitempty"`
	InsuranceCoverageAmount           *float64                         `json:"insurance_coverage_amount,omitempty"`
	LastActionDate                    *string                          `json:"last_action_date,omitempty"`
	LastModifiedDate                  *string                          `json:"last_modified_date,omitempty"`
	Listings                          []AssistanceAwardListing         `json:"listings,omitempty"`
	ListingsCount                     *int                             `json:"listings_count,omitempty"`
	NonFederalFundingAmount           *float64                         `json:"non_federal_funding_amount,omitempty"`
	ObjectClassesFundingThisAward     *string                          `json:"object_classes_funding_this_award,omitempty"`
	ObligationsByFiscalYear           []FiscalYearObligation           `json:"obligations_by_fiscal_year,omitempty"`
	Officers                          *AwardOfficers                   `json:"officers,omitempty"`
	ProgramActivitiesFundingThisAward *string                          `json:"program_activities_funding_this_award,omitempty"`
	PurposesDiffer                    *bool                            `json:"purposes_differ,omitempty"`
	RecipientAddress                  *AssistanceAwardRecipientAddress `json:"recipient_address,omitempty"`
	SAINumber                         *string                          `json:"sai_number,omitempty"`
	Summary                           *string                          `json:"summary,omitempty"`
	// Transactions also decodes the bare `transactions` leaf, whose rows carry action_date_fiscal_year as a string; such a value lands in that row's Extra.
	Transactions                     []AssistanceTransaction `json:"transactions,omitempty"`
	TransactionsCount                *int                    `json:"transactions_count,omitempty"`
	TreasuryAccountsFundingThisAward *string                 `json:"treasury_accounts_funding_this_award,omitempty"`

	// Extra captures any field outside the typed surface.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistanceAwardRecord) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistanceAwardRecord) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AssistanceTypeRef is an award's GSDM assistance type, such as {"code":"F001","description":"Grant"}.
type AssistanceTypeRef struct {
	Code        *string `json:"code,omitempty"`
	Description *string `json:"description,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON accepts the expand's object and also the bare code string a shape naming the assistance_type leaf returns, so that shape fills only Code.
func (a *AssistanceTypeRef) UnmarshalJSON(data []byte) error {
	var code string
	if err := json.Unmarshal(data, &code); err == nil {
		a.Code = &code
		return nil
	}
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistanceTypeRef) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AssistanceListingRef is an assistance listing (CFDA) number with its title from the catalog ListAssistanceListings serves.
type AssistanceListingRef struct {
	Number *string `json:"number,omitempty"`
	Title  *string `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistanceListingRef) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistanceListingRef) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AwardOffice is an award's awarding or funding office, resolved to Tango's organization tree.
type AwardOffice struct {
	OrganizationID *string `json:"organization_id,omitempty"`
	OfficeCode     *string `json:"office_code,omitempty"`
	OfficeName     *string `json:"office_name,omitempty"`
	AgencyCode     *string `json:"agency_code,omitempty"`
	AgencyName     *string `json:"agency_name,omitempty"`
	DepartmentCode *string `json:"department_code,omitempty"`
	DepartmentName *string `json:"department_name,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AwardOffice) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AwardOffice) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AssistanceRecipient is an assistance award's recipient: one shared record per recipient, shaped like an entity, whether or not it has a UEI.
// Its values all come from the recipient's latest filing.
type AssistanceRecipient struct {
	// UUID is Tango's recipient identifier; for a recipient with a UEI it is the same UUID the entity carries.
	UUID                          *string                           `json:"uuid,omitempty"`
	UEI                           *string                           `json:"uei,omitempty"`
	DUNS                          *string                           `json:"duns,omitempty"`
	LegalBusinessName             *string                           `json:"legal_business_name,omitempty"`
	LegalBusinessNameRaw          *string                           `json:"legal_business_name_raw,omitempty"`
	County                        *string                           `json:"county,omitempty"`
	CongressionalDistrict         *string                           `json:"congressional_district,omitempty"`
	CongressionalDistrictOriginal *string                           `json:"congressional_district_original,omitempty"`
	HighestOwner                  *AssistanceRecipientOwner         `json:"highest_owner,omitempty"`
	BusinessTypes                 []AssistanceRecipientBusinessType `json:"business_types,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistanceRecipient) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistanceRecipient) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AssistanceAwardRecipientAddress is the `recipient_address` expand of AssistanceAwardRecord.
type AssistanceAwardRecipientAddress struct {
	AddressLine1                  *string `json:"address_line1,omitempty"`
	AddressLine2                  *string `json:"address_line2,omitempty"`
	City                          *string `json:"city,omitempty"`
	CongressionalDistrictCurrent  *string `json:"congressional_district_current,omitempty"`
	CongressionalDistrictOriginal *string `json:"congressional_district_original,omitempty"`
	CountryCode                   *string `json:"country_code,omitempty"`
	CountyFips                    *string `json:"county_fips,omitempty"`
	ForeignCityName               *string `json:"foreign_city_name,omitempty"`
	ForeignPostalCode             *string `json:"foreign_postal_code,omitempty"`
	ForeignProvinceName           *string `json:"foreign_province_name,omitempty"`
	StateFips                     *string `json:"state_fips,omitempty"`
	StateOrProvinceCode           *string `json:"state_or_province_code,omitempty"`
	ZipCode                       *string `json:"zip_code,omitempty"`
	ZipCodePlus4                  *string `json:"zip_code_plus4,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistanceAwardRecipientAddress) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistanceAwardRecipientAddress) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AssistanceRecipientOwner is a recipient's parent organization.
type AssistanceRecipientOwner struct {
	UEI                  *string `json:"uei,omitempty"`
	DUNS                 *string `json:"duns,omitempty"`
	LegalBusinessName    *string `json:"legal_business_name,omitempty"`
	LegalBusinessNameRaw *string `json:"legal_business_name_raw,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistanceRecipientOwner) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistanceRecipientOwner) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AssistanceRecipientBusinessType is one of a recipient's business types, in USAspending's recipient-type codes rather than SAM.gov's.
type AssistanceRecipientBusinessType struct {
	Code        *string `json:"code,omitempty"`
	Description *string `json:"description,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistanceRecipientBusinessType) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistanceRecipientBusinessType) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AssistancePlaceOfPerformance is where an assistance award is performed.
// Code and Scope tell a county-wide place from a state-wide one.
type AssistancePlaceOfPerformance struct {
	// Country is an ISO 3166 alpha-3 code.
	Country         *string `json:"country,omitempty"`
	StateCode       *string `json:"state_code,omitempty"`
	StateName       *string `json:"state_name,omitempty"`
	StateFIPS       *string `json:"state_fips,omitempty"`
	CountyFIPS      *string `json:"county_fips,omitempty"`
	CountyName      *string `json:"county_name,omitempty"`
	CityName        *string `json:"city_name,omitempty"`
	ZipCode         *string `json:"zip_code,omitempty"`
	ZipPlusFour     *string `json:"zip_plus_four,omitempty"`
	Code            *string `json:"code,omitempty"`
	Scope           *string `json:"scope,omitempty"`
	ForeignLocation *string `json:"foreign_location,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistancePlaceOfPerformance) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistancePlaceOfPerformance) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AssistancePeriodOfPerformance is an assistance award's period of performance (YYYY-MM-DD).
type AssistancePeriodOfPerformance struct {
	StartDate      *string `json:"start_date,omitempty"`
	CurrentEndDate *string `json:"current_end_date,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistancePeriodOfPerformance) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistancePeriodOfPerformance) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AssistanceTransaction is one action on an assistance award, as the transactions sub-routes return it.
type AssistanceTransaction struct {
	Key                *string `json:"key,omitempty"`
	ModificationNumber *string `json:"modification_number,omitempty"`
	// TransactionDate is YYYY-MM-DD.
	TransactionDate *string `json:"transaction_date,omitempty"`
	// ActionType is a GSDM action type code such as "A1" (new award); it says what the action was, not whether money moved.
	ActionType                     *string  `json:"action_type,omitempty"`
	AssistanceTypeCode             *string  `json:"assistance_type_code,omitempty"`
	CorrectionDeleteIndicator      *string  `json:"correction_delete_indicator,omitempty"`
	CFDANumber                     *string  `json:"cfda_number,omitempty"`
	Obligated                      *float64 `json:"obligated,omitempty"`
	PragmaticObligations           *float64 `json:"pragmatic_obligations,omitempty"`
	NonFederalFundingAmount        *float64 `json:"non_federal_funding_amount,omitempty"`
	IndirectCostFederalShareAmount *float64 `json:"indirect_cost_federal_share_amount,omitempty"`
	FaceValueOfLoan                *float64 `json:"face_value_of_loan,omitempty"`
	LoanSubsidyCost                *float64 `json:"loan_subsidy_cost,omitempty"`
	AwardAmountBasis               *string  `json:"award_amount_basis,omitempty"`
	AwardRecipientBasis            *string  `json:"award_recipient_basis,omitempty"`
	ActionDateFiscalYear           *int     `json:"action_date_fiscal_year,omitempty"`
	LastModifiedDate               *string  `json:"last_modified_date,omitempty"`
	InitialReportDate              *string  `json:"initial_report_date,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistanceTransaction) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistanceTransaction) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AssistanceAwardListing is an assistance award's money under one assistance listing, as the listings sub-routes return it.
// An award funded under several programs has one per program; IsPrimary marks the one the award's cfda_number names.
type AssistanceAwardListing struct {
	CFDANumber                     *string  `json:"cfda_number,omitempty"`
	IsPrimary                      *bool    `json:"is_primary,omitempty"`
	Obligated                      *float64 `json:"obligated,omitempty"`
	PragmaticObligations           *float64 `json:"pragmatic_obligations,omitempty"`
	NonFederalFundingAmount        *float64 `json:"non_federal_funding_amount,omitempty"`
	IndirectCostFederalShareAmount *float64 `json:"indirect_cost_federal_share_amount,omitempty"`
	FaceValueOfLoan                *float64 `json:"face_value_of_loan,omitempty"`
	LoanSubsidyCost                *float64 `json:"loan_subsidy_cost,omitempty"`
	TransactionsCount              *int     `json:"transactions_count,omitempty"`
	// FirstActionDate and LastActionDate are YYYY-MM-DD.
	FirstActionDate *string `json:"first_action_date,omitempty"`
	LastActionDate  *string `json:"last_action_date,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistanceAwardListing) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, a)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistanceAwardListing) MarshalJSON() ([]byte, error) { return marshalShaped(a) }
