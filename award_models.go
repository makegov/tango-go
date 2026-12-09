package tango

// ContractRecord is one contract, as ListContracts, GetContract, ListIDVAwards, ListVehicleOrders, and the agency and entity contract lists return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type ContractRecord struct {
	AwardDate                                        *string                   `json:"award_date,omitempty"`
	AwardType                                        *CodeDescription          `json:"award_type,omitempty"`
	AwardingOffice                                   *AwardOffice              `json:"awarding_office,omitempty"`
	BaseAndExercisedOptionsValue                     *float64                  `json:"base_and_exercised_options_value,omitempty"`
	CommercialItemAcquisitionProcedures              *CodeDescription          `json:"commercial_item_acquisition_procedures,omitempty"`
	Competition                                      *AwardCompetition         `json:"competition,omitempty"`
	ConsolidatedContract                             *CodeDescription          `json:"consolidated_contract,omitempty"`
	ContingencyHumanitarianOrPeacekeepingOperation   *CodeDescription          `json:"contingency_humanitarian_or_peacekeeping_operation,omitempty"`
	ContractBundling                                 *CodeDescription          `json:"contract_bundling,omitempty"`
	ContractFinancing                                *string                   `json:"contract_financing,omitempty"`
	CostAccountingStandardsClause                    *CodeDescription          `json:"cost_accounting_standards_clause,omitempty"`
	CostOrPricingData                                *CodeDescription          `json:"cost_or_pricing_data,omitempty"`
	Description                                      *string                   `json:"description,omitempty"`
	DoDAcquisitionProgram                            *string                   `json:"dod_acquisition_program,omitempty"`
	DoDTransactionNumber                             *int                      `json:"dod_transaction_number,omitempty"`
	DomesticOrForeignEntity                          *CodeDescription          `json:"domestic_or_foreign_entity,omitempty"`
	EPADesignatedProduct                             *CodeDescription          `json:"epa_designated_product,omitempty"`
	EvaluatedPreference                              *CodeDescription          `json:"evaluated_preference,omitempty"`
	FairOpportunityLimitedSources                    *CodeDescription          `json:"fair_opportunity_limited_sources,omitempty"`
	FedBizOpps                                       *CodeDescription          `json:"fed_biz_opps,omitempty"`
	FiscalYear                                       *int                      `json:"fiscal_year,omitempty"`
	ForeignFunding                                   *CodeDescription          `json:"foreign_funding,omitempty"`
	FundingOffice                                    *AwardOffice              `json:"funding_office,omitempty"`
	GovernmentFurnishedProperty                      *string                   `json:"government_furnished_property,omitempty"`
	InformationTechnologyCommercialItemCategory      *CodeDescription          `json:"information_technology_commercial_item_category,omitempty"`
	InherentlyGovernmentalFunctions                  *CodeDescription          `json:"inherently_governmental_functions,omitempty"`
	Key                                              *string                   `json:"key,omitempty"`
	LegislativeMandates                              *AwardLegislativeMandates `json:"legislative_mandates,omitempty"`
	LocalAreaSetAside                                *string                   `json:"local_area_set_aside,omitempty"`
	MajorProgram                                     *string                   `json:"major_program,omitempty"`
	NAICS                                            *NAICSRef                 `json:"naics,omitempty"`
	NAICSCode                                        *int                      `json:"naics_code,omitempty"`
	NumberOfActions                                  *int                      `json:"number_of_actions,omitempty"`
	NumberOfOffersSource                             *string                   `json:"number_of_offers_source,omitempty"`
	Obligated                                        *float64                  `json:"obligated,omitempty"`
	ObligationsByFiscalYear                          []FiscalYearObligation    `json:"obligations_by_fiscal_year,omitempty"`
	Officers                                         *AwardOfficers            `json:"officers,omitempty"`
	ParentAward                                      *ParentAward              `json:"parent_award,omitempty"`
	PerformanceBasedServiceAcquisition               *CodeDescription          `json:"performance_based_service_acquisition,omitempty"`
	PeriodOfPerformance                              *AwardPeriodOfPerformance `json:"period_of_performance,omitempty"`
	PIID                                             *string                   `json:"piid,omitempty"`
	PlaceOfManufacture                               *CodeDescription          `json:"place_of_manufacture,omitempty"`
	PlaceOfPerformance                               *AwardPlaceOfPerformance  `json:"place_of_performance,omitempty"`
	PriceEvaluationPercentDifference                 *string                   `json:"price_evaluation_percent_difference,omitempty"`
	PSC                                              *CodeDescription          `json:"psc,omitempty"`
	PSCCode                                          *string                   `json:"psc_code,omitempty"`
	PurchaseCardAsPaymentMethod                      *string                   `json:"purchase_card_as_payment_method,omitempty"`
	Recipient                                        *AwardRecipient           `json:"recipient,omitempty"`
	RecoveredMaterialsSustainability                 *CodeDescription          `json:"recovered_materials_sustainability,omitempty"`
	Research                                         *CodeDescription          `json:"research,omitempty"`
	SAMException                                     *CodeDescription          `json:"sam_exception,omitempty"`
	SetAside                                         *CodeDescription          `json:"set_aside,omitempty"`
	SimplifiedProceduresForCertainCommercialItems    *string                   `json:"simplified_procedures_for_certain_commercial_items,omitempty"`
	SmallBusinessCompetitivenessDemonstrationProgram *string                   `json:"small_business_competitiveness_demonstration_program,omitempty"`
	SolicitationIdentifier                           *string                   `json:"solicitation_identifier,omitempty"`
	SubawardsSummary                                 *SubawardsSummary         `json:"subawards_summary,omitempty"`
	SubcontractingPlan                               *CodeDescription          `json:"subcontracting_plan,omitempty"`
	TotalContractValue                               *float64                  `json:"total_contract_value,omitempty"`
	TradeoffProcess                                  *CodeDescription          `json:"tradeoff_process,omitempty"`
	Transactions                                     []AwardTransaction        `json:"transactions,omitempty"`
	TypeOfSetAsideSource                             *string                   `json:"type_of_set_aside_source,omitempty"`
	UndefinitizedAction                              *CodeDescription          `json:"undefinitized_action,omitempty"`
	Vehicle                                          *ContractVehicle          `json:"vehicle,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (c *ContractRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, c) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (c ContractRecord) MarshalJSON() ([]byte, error) { return marshalShaped(c) }

// IDVRecord is one indefinite delivery vehicle, as ListIDVs, GetIDV, ListIDVChildIDVs, and ListEntityIDVs return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type IDVRecord struct {
	AwardDate                                        *string                   `json:"award_date,omitempty"`
	AwardingOffice                                   *AwardOffice              `json:"awarding_office,omitempty"`
	Awards                                           []ContractRecord          `json:"awards,omitempty"`
	CommercialItemAcquisitionProcedures              *string                   `json:"commercial_item_acquisition_procedures,omitempty"`
	Competition                                      *AwardCompetition         `json:"competition,omitempty"`
	ConsolidatedContract                             *string                   `json:"consolidated_contract,omitempty"`
	ContingencyHumanitarianOrPeacekeepingOperation   *string                   `json:"contingency_humanitarian_or_peacekeeping_operation,omitempty"`
	ContractBundling                                 *string                   `json:"contract_bundling,omitempty"`
	ContractFinancing                                *string                   `json:"contract_financing,omitempty"`
	CostAccountingStandardsClause                    *string                   `json:"cost_accounting_standards_clause,omitempty"`
	CostOrPricingData                                *string                   `json:"cost_or_pricing_data,omitempty"`
	Description                                      *string                   `json:"description,omitempty"`
	DoDAcquisitionProgram                            *string                   `json:"dod_acquisition_program,omitempty"`
	DoDTransactionNumber                             *int                      `json:"dod_transaction_number,omitempty"`
	DomesticOrForeignEntity                          *string                   `json:"domestic_or_foreign_entity,omitempty"`
	EmailAddress                                     *string                   `json:"email_address,omitempty"`
	EPADesignatedProduct                             *string                   `json:"epa_designated_product,omitempty"`
	EvaluatedPreference                              *string                   `json:"evaluated_preference,omitempty"`
	FairOpportunityLimitedSources                    *string                   `json:"fair_opportunity_limited_sources,omitempty"`
	FedBizOpps                                       *string                   `json:"fed_biz_opps,omitempty"`
	FeeRangeLowerValue                               *int                      `json:"fee_range_lower_value,omitempty"`
	FeeRangeUpperValue                               *int                      `json:"fee_range_upper_value,omitempty"`
	FiscalYear                                       *int                      `json:"fiscal_year,omitempty"`
	FixedFeeValue                                    *float64                  `json:"fixed_fee_value,omitempty"`
	ForeignFunding                                   *string                   `json:"foreign_funding,omitempty"`
	FundingOffice                                    *AwardOffice              `json:"funding_office,omitempty"`
	GovernmentFurnishedProperty                      *string                   `json:"government_furnished_property,omitempty"`
	GSAElibrary                                      *IDVGsaElibrary           `json:"gsa_elibrary,omitempty"`
	IDVType                                          *CodeDescription          `json:"idv_type,omitempty"`
	IDVWebsite                                       *string                   `json:"idv_website,omitempty"`
	InherentlyGovernmentalFunctions                  *string                   `json:"inherently_governmental_functions,omitempty"`
	Key                                              *string                   `json:"key,omitempty"`
	LegislativeMandates                              *AwardLegislativeMandates `json:"legislative_mandates,omitempty"`
	LocalAreaSetAside                                *string                   `json:"local_area_set_aside,omitempty"`
	MajorProgram                                     *string                   `json:"major_program,omitempty"`
	MultipleOrSingleAwardIDV                         *CodeDescription          `json:"multiple_or_single_award_idv,omitempty"`
	NAICS                                            *NAICSRef                 `json:"naics,omitempty"`
	NAICSCode                                        *int                      `json:"naics_code,omitempty"`
	NumberOfActions                                  *int                      `json:"number_of_actions,omitempty"`
	NumberOfOffersSource                             *string                   `json:"number_of_offers_source,omitempty"`
	Obligated                                        *float64                  `json:"obligated,omitempty"`
	ObligationsByFiscalYear                          []FiscalYearObligation    `json:"obligations_by_fiscal_year,omitempty"`
	Officers                                         *AwardOfficers            `json:"officers,omitempty"`
	OrderingProcedure                                *string                   `json:"ordering_procedure,omitempty"`
	ParentAward                                      *ParentAward              `json:"parent_award,omitempty"`
	PerformanceBasedServiceAcquisition               *string                   `json:"performance_based_service_acquisition,omitempty"`
	PeriodOfPerformance                              *IDVPeriodOfPerformance   `json:"period_of_performance,omitempty"`
	PIID                                             *string                   `json:"piid,omitempty"`
	PlaceOfPerformance                               *AwardPlaceOfPerformance  `json:"place_of_performance,omitempty"`
	ProgramAcronym                                   *string                   `json:"program_acronym,omitempty"`
	PSC                                              *CodeDescription          `json:"psc,omitempty"`
	PSCCode                                          *string                   `json:"psc_code,omitempty"`
	Recipient                                        *AwardRecipient           `json:"recipient,omitempty"`
	RecoveredMaterialsSustainability                 *string                   `json:"recovered_materials_sustainability,omitempty"`
	Research                                         *string                   `json:"research,omitempty"`
	SAMException                                     *string                   `json:"sam_exception,omitempty"`
	SetAside                                         *CodeDescription          `json:"set_aside,omitempty"`
	SimplifiedProceduresForCertainCommercialItems    *string                   `json:"simplified_procedures_for_certain_commercial_items,omitempty"`
	SmallBusinessCompetitivenessDemonstrationProgram *string                   `json:"small_business_competitiveness_demonstration_program,omitempty"`
	SolicitationIdentifier                           *string                   `json:"solicitation_identifier,omitempty"`
	SubawardsSummary                                 *SubawardsSummary         `json:"subawards_summary,omitempty"`
	SubcontractingPlan                               *string                   `json:"subcontracting_plan,omitempty"`
	TotalContractValue                               *float64                  `json:"total_contract_value,omitempty"`
	TotalEstimatedOrderValue                         *float64                  `json:"total_estimated_order_value,omitempty"`
	TradeoffProcess                                  *string                   `json:"tradeoff_process,omitempty"`
	Transactions                                     []AwardTransaction        `json:"transactions,omitempty"`
	TypeOfFeeForUseOfService                         *string                   `json:"type_of_fee_for_use_of_service,omitempty"`
	TypeOfIdc                                        *CodeDescription          `json:"type_of_idc,omitempty"`
	UndefinitizedAction                              *string                   `json:"undefinitized_action,omitempty"`
	VehicleUUID                                      *string                   `json:"vehicle_uuid,omitempty"`
	WhoCanUse                                        *string                   `json:"who_can_use,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (i *IDVRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, i) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (i IDVRecord) MarshalJSON() ([]byte, error) { return marshalShaped(i) }

// OTARecord is one other transaction agreement, as ListOTAs, GetOTA, ListOTIDVAwards, and ListEntityOTAs return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type OTARecord struct {
	AwardDate                                       *string                   `json:"award_date,omitempty"`
	AwardType                                       *CodeDescription          `json:"award_type,omitempty"`
	AwardingOffice                                  *AwardOffice              `json:"awarding_office,omitempty"`
	BaseAndExercisedOptionsValue                    *float64                  `json:"base_and_exercised_options_value,omitempty"`
	Consortia                                       *string                   `json:"consortia,omitempty"`
	ConsortiaUEI                                    *string                   `json:"consortia_uei,omitempty"`
	Description                                     *string                   `json:"description,omitempty"`
	DoDAcquisitionProgram                           *string                   `json:"dod_acquisition_program,omitempty"`
	ExtentCompeted                                  *CodeDescription          `json:"extent_competed,omitempty"`
	FiscalYear                                      *int                      `json:"fiscal_year,omitempty"`
	FundingOffice                                   *AwardOffice              `json:"funding_office,omitempty"`
	Key                                             *string                   `json:"key,omitempty"`
	NonGovernmentalDollars                          *float64                  `json:"non_governmental_dollars,omitempty"`
	NonTraditionalGovernmentContractorParticipation *string                   `json:"non_traditional_government_contractor_participation,omitempty"`
	Obligated                                       *float64                  `json:"obligated,omitempty"`
	ObligationsByFiscalYear                         []FiscalYearObligation    `json:"obligations_by_fiscal_year,omitempty"`
	ParentAward                                     *ParentAward              `json:"parent_award,omitempty"`
	ParentAwardModificationNumber                   *string                   `json:"parent_award_modification_number,omitempty"`
	PeriodOfPerformance                             *AwardPeriodOfPerformance `json:"period_of_performance,omitempty"`
	PIID                                            *string                   `json:"piid,omitempty"`
	PlaceOfPerformance                              *AwardPlaceOfPerformance  `json:"place_of_performance,omitempty"`
	PSC                                             *CodeDescription          `json:"psc,omitempty"`
	PSCCode                                         *string                   `json:"psc_code,omitempty"`
	Recipient                                       *AwardRecipient           `json:"recipient,omitempty"`
	TotalContractValue                              *float64                  `json:"total_contract_value,omitempty"`
	Transactions                                    []AwardTransaction        `json:"transactions,omitempty"`
	TypeOfOTAgreement                               *CodeDescription          `json:"type_of_ot_agreement,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OTARecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OTARecord) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// OTIDVRecord is one other transaction IDV, as ListOTIDVs, GetOTIDV, and ListEntityOTIDVs return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type OTIDVRecord struct {
	AwardDate                                       *string                   `json:"award_date,omitempty"`
	AwardingOffice                                  *AwardOffice              `json:"awarding_office,omitempty"`
	BaseAndExercisedOptionsValue                    *float64                  `json:"base_and_exercised_options_value,omitempty"`
	Consortia                                       *string                   `json:"consortia,omitempty"`
	ConsortiaUEI                                    *string                   `json:"consortia_uei,omitempty"`
	Description                                     *string                   `json:"description,omitempty"`
	DoDAcquisitionProgram                           *string                   `json:"dod_acquisition_program,omitempty"`
	ExtentCompeted                                  *CodeDescription          `json:"extent_competed,omitempty"`
	FiscalYear                                      *int                      `json:"fiscal_year,omitempty"`
	FundingOffice                                   *AwardOffice              `json:"funding_office,omitempty"`
	IDVType                                         *string                   `json:"idv_type,omitempty"`
	Key                                             *string                   `json:"key,omitempty"`
	NonGovernmentalDollars                          *float64                  `json:"non_governmental_dollars,omitempty"`
	NonTraditionalGovernmentContractorParticipation *string                   `json:"non_traditional_government_contractor_participation,omitempty"`
	Obligated                                       *float64                  `json:"obligated,omitempty"`
	ObligationsByFiscalYear                         []FiscalYearObligation    `json:"obligations_by_fiscal_year,omitempty"`
	PeriodOfPerformance                             *AwardPeriodOfPerformance `json:"period_of_performance,omitempty"`
	PIID                                            *string                   `json:"piid,omitempty"`
	PlaceOfPerformance                              *AwardPlaceOfPerformance  `json:"place_of_performance,omitempty"`
	PSC                                             *CodeDescription          `json:"psc,omitempty"`
	PSCCode                                         *string                   `json:"psc_code,omitempty"`
	Recipient                                       *AwardRecipient           `json:"recipient,omitempty"`
	TotalContractValue                              *float64                  `json:"total_contract_value,omitempty"`
	Transactions                                    []AwardTransaction        `json:"transactions,omitempty"`
	TypeOfOTAgreement                               *CodeDescription          `json:"type_of_ot_agreement,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (o *OTIDVRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, o) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (o OTIDVRecord) MarshalJSON() ([]byte, error) { return marshalShaped(o) }

// VehicleRecord is one contract vehicle, as ListVehicles and GetVehicle return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type VehicleRecord struct {
	AgencyDetails           *VehicleAgencyDetails      `json:"agency_details,omitempty"`
	AgencyID                *string                    `json:"agency_id,omitempty"`
	AwardDate               *string                    `json:"award_date,omitempty"`
	AwardeeCount            *int                       `json:"awardee_count,omitempty"`
	Awardees                []VehicleAwardeeRecord     `json:"awardees,omitempty"`
	CompetitionDetails      *VehicleCompetitionDetails `json:"competition_details,omitempty"`
	ContractType            *CodeDescription           `json:"contract_type,omitempty"`
	Description             []string                   `json:"description,omitempty"`
	Descriptions            []string                   `json:"descriptions,omitempty"`
	FiscalYear              *int                       `json:"fiscal_year,omitempty"`
	HolderCount             *int                       `json:"holder_count,omitempty"`
	IDVCount                *int                       `json:"idv_count,omitempty"`
	IsSyntheticSolicitation *bool                      `json:"is_synthetic_solicitation,omitempty"`
	LastDateToOrder         *string                    `json:"last_date_to_order,omitempty"`
	LatestAwardDate         *string                    `json:"latest_award_date,omitempty"`
	Metrics                 *VehicleMetrics            `json:"metrics,omitempty"`
	NAICSCode               *int                       `json:"naics_code,omitempty"`
	Name                    *string                    `json:"name,omitempty"`
	Opportunity             *OpportunityRecord         `json:"opportunity,omitempty"`
	OpportunityID           *string                    `json:"opportunity_id,omitempty"`
	OrderCount              *int                       `json:"order_count,omitempty"`
	OrderWinnerCount        *int                       `json:"order_winner_count,omitempty"`
	Organization            *AwardOffice               `json:"organization,omitempty"`
	OrganizationID          *string                    `json:"organization_id,omitempty"`
	ProgramAcronym          *string                    `json:"program_acronym,omitempty"`
	PSCCode                 *string                    `json:"psc_code,omitempty"`
	SetAside                *string                    `json:"set_aside,omitempty"`
	SolicitationDate        *string                    `json:"solicitation_date,omitempty"`
	SolicitationDescription *string                    `json:"solicitation_description,omitempty"`
	SolicitationIdentifier  *string                    `json:"solicitation_identifier,omitempty"`
	SolicitationTitle       *string                    `json:"solicitation_title,omitempty"`
	TotalObligated          *float64                   `json:"total_obligated,omitempty"`
	TypeOfIdc               *CodeDescription           `json:"type_of_idc,omitempty"`
	UUID                    *string                    `json:"uuid,omitempty"`
	VehicleContractsValue   *float64                   `json:"vehicle_contracts_value,omitempty"`
	VehicleObligations      *float64                   `json:"vehicle_obligations,omitempty"`
	VehicleType             *CodeDescription           `json:"vehicle_type,omitempty"`
	WhoCanUse               *CodeDescription           `json:"who_can_use,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (v *VehicleRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, v) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (v VehicleRecord) MarshalJSON() ([]byte, error) { return marshalShaped(v) }

// VehicleAwardeeRecord is one IDV awarded under a vehicle, as ListVehicleAwardees and a vehicle's `awardees` expand return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type VehicleAwardeeRecord struct {
	AwardDate                                        *string                   `json:"award_date,omitempty"`
	AwardingOffice                                   *AwardOffice              `json:"awarding_office,omitempty"`
	Awards                                           []ContractRecord          `json:"awards,omitempty"`
	CommercialItemAcquisitionProcedures              *string                   `json:"commercial_item_acquisition_procedures,omitempty"`
	Competition                                      *AwardCompetition         `json:"competition,omitempty"`
	ConsolidatedContract                             *string                   `json:"consolidated_contract,omitempty"`
	ContingencyHumanitarianOrPeacekeepingOperation   *string                   `json:"contingency_humanitarian_or_peacekeeping_operation,omitempty"`
	ContractBundling                                 *string                   `json:"contract_bundling,omitempty"`
	ContractFinancing                                *string                   `json:"contract_financing,omitempty"`
	CostAccountingStandardsClause                    *string                   `json:"cost_accounting_standards_clause,omitempty"`
	CostOrPricingData                                *string                   `json:"cost_or_pricing_data,omitempty"`
	Description                                      *string                   `json:"description,omitempty"`
	DoDAcquisitionProgram                            *string                   `json:"dod_acquisition_program,omitempty"`
	DoDTransactionNumber                             *int                      `json:"dod_transaction_number,omitempty"`
	DomesticOrForeignEntity                          *string                   `json:"domestic_or_foreign_entity,omitempty"`
	EmailAddress                                     *string                   `json:"email_address,omitempty"`
	EPADesignatedProduct                             *string                   `json:"epa_designated_product,omitempty"`
	EvaluatedPreference                              *string                   `json:"evaluated_preference,omitempty"`
	FairOpportunityLimitedSources                    *string                   `json:"fair_opportunity_limited_sources,omitempty"`
	FedBizOpps                                       *string                   `json:"fed_biz_opps,omitempty"`
	FeeRangeLowerValue                               *int                      `json:"fee_range_lower_value,omitempty"`
	FeeRangeUpperValue                               *int                      `json:"fee_range_upper_value,omitempty"`
	FiscalYear                                       *int                      `json:"fiscal_year,omitempty"`
	FixedFeeValue                                    *float64                  `json:"fixed_fee_value,omitempty"`
	ForeignFunding                                   *string                   `json:"foreign_funding,omitempty"`
	FundingOffice                                    *AwardOffice              `json:"funding_office,omitempty"`
	GovernmentFurnishedProperty                      *string                   `json:"government_furnished_property,omitempty"`
	GSAElibrary                                      *IDVGsaElibrary           `json:"gsa_elibrary,omitempty"`
	IDVContractsValue                                *float64                  `json:"idv_contracts_value,omitempty"`
	IDVObligations                                   *float64                  `json:"idv_obligations,omitempty"`
	IDVType                                          *CodeDescription          `json:"idv_type,omitempty"`
	IDVWebsite                                       *string                   `json:"idv_website,omitempty"`
	InherentlyGovernmentalFunctions                  *string                   `json:"inherently_governmental_functions,omitempty"`
	Key                                              *string                   `json:"key,omitempty"`
	LegislativeMandates                              *AwardLegislativeMandates `json:"legislative_mandates,omitempty"`
	LocalAreaSetAside                                *string                   `json:"local_area_set_aside,omitempty"`
	MajorProgram                                     *string                   `json:"major_program,omitempty"`
	MultipleOrSingleAwardIDV                         *CodeDescription          `json:"multiple_or_single_award_idv,omitempty"`
	NAICS                                            *NAICSRef                 `json:"naics,omitempty"`
	NAICSCode                                        *int                      `json:"naics_code,omitempty"`
	NumberOfActions                                  *int                      `json:"number_of_actions,omitempty"`
	NumberOfOffersSource                             *string                   `json:"number_of_offers_source,omitempty"`
	Obligated                                        *float64                  `json:"obligated,omitempty"`
	ObligationsByFiscalYear                          []FiscalYearObligation    `json:"obligations_by_fiscal_year,omitempty"`
	Officers                                         *AwardOfficers            `json:"officers,omitempty"`
	OrderCount                                       *int                      `json:"order_count,omitempty"`
	OrderingProcedure                                *string                   `json:"ordering_procedure,omitempty"`
	Orders                                           []ContractRecord          `json:"orders,omitempty"`
	ParentAward                                      *ParentAward              `json:"parent_award,omitempty"`
	PerformanceBasedServiceAcquisition               *string                   `json:"performance_based_service_acquisition,omitempty"`
	PeriodOfPerformance                              *IDVPeriodOfPerformance   `json:"period_of_performance,omitempty"`
	PIID                                             *string                   `json:"piid,omitempty"`
	PlaceOfPerformance                               *AwardPlaceOfPerformance  `json:"place_of_performance,omitempty"`
	ProgramAcronym                                   *string                   `json:"program_acronym,omitempty"`
	PSC                                              *CodeDescription          `json:"psc,omitempty"`
	PSCCode                                          *string                   `json:"psc_code,omitempty"`
	Recipient                                        *AwardRecipient           `json:"recipient,omitempty"`
	RecoveredMaterialsSustainability                 *string                   `json:"recovered_materials_sustainability,omitempty"`
	Research                                         *string                   `json:"research,omitempty"`
	SAMException                                     *string                   `json:"sam_exception,omitempty"`
	SetAside                                         *CodeDescription          `json:"set_aside,omitempty"`
	SimplifiedProceduresForCertainCommercialItems    *string                   `json:"simplified_procedures_for_certain_commercial_items,omitempty"`
	SmallBusinessCompetitivenessDemonstrationProgram *string                   `json:"small_business_competitiveness_demonstration_program,omitempty"`
	SolicitationIdentifier                           *string                   `json:"solicitation_identifier,omitempty"`
	SubawardsSummary                                 *SubawardsSummary         `json:"subawards_summary,omitempty"`
	SubcontractingPlan                               *string                   `json:"subcontracting_plan,omitempty"`
	Title                                            *string                   `json:"title,omitempty"`
	TotalContractValue                               *float64                  `json:"total_contract_value,omitempty"`
	TotalEstimatedOrderValue                         *float64                  `json:"total_estimated_order_value,omitempty"`
	TradeoffProcess                                  *string                   `json:"tradeoff_process,omitempty"`
	Transactions                                     []AwardTransaction        `json:"transactions,omitempty"`
	TypeOfFeeForUseOfService                         *string                   `json:"type_of_fee_for_use_of_service,omitempty"`
	TypeOfIdc                                        *CodeDescription          `json:"type_of_idc,omitempty"`
	UndefinitizedAction                              *string                   `json:"undefinitized_action,omitempty"`
	UUID                                             *string                   `json:"uuid,omitempty"`
	VehicleUUID                                      *string                   `json:"vehicle_uuid,omitempty"`
	WhoCanUse                                        *string                   `json:"who_can_use,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (v *VehicleAwardeeRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, v) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (v VehicleAwardeeRecord) MarshalJSON() ([]byte, error) { return marshalShaped(v) }

// SubawardRecord is one subaward report, as ListSubawards, GetSubaward, ListContractSubawards, and ListEntitySubawards return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type SubawardRecord struct {
	AmountSuspect             *bool                       `json:"amount_suspect,omitempty"`
	AwardKey                  *string                     `json:"award_key,omitempty"`
	AwardingOffice            *AwardOffice                `json:"awarding_office,omitempty"`
	FSRSDetails               *FSRSDetails                `json:"fsrs_details,omitempty"`
	FSRSReportID              *string                     `json:"fsrs_report_id,omitempty"`
	FundingOffice             *AwardOffice                `json:"funding_office,omitempty"`
	HighlyCompensatedOfficers []CompensatedOfficer        `json:"highly_compensated_officers,omitempty"`
	Key                       *string                     `json:"key,omitempty"`
	PIID                      *string                     `json:"piid,omitempty"`
	PlaceOfPerformance        *SubawardPlaceOfPerformance `json:"place_of_performance,omitempty"`
	PlaceOfPerformanceID      *string                     `json:"place_of_performance_id,omitempty"`
	PopCdCurrent              *string                     `json:"pop_cd_current,omitempty"`
	PopCdOriginal             *string                     `json:"pop_cd_original,omitempty"`
	PrimeAwardeeUEI           *string                     `json:"prime_awardee_uei,omitempty"`
	PrimeRecipient            *RecipientRef               `json:"prime_recipient,omitempty"`
	PrimeRecipientID          *string                     `json:"prime_recipient_id,omitempty"`
	RecipientID               *string                     `json:"recipient_id,omitempty"`
	RecipientParentID         *string                     `json:"recipient_parent_id,omitempty"`
	RecipientParentUEI        *string                     `json:"recipient_parent_uei,omitempty"`
	RecipientUEI              *string                     `json:"recipient_uei,omitempty"`
	RetiredAt                 *string                     `json:"retired_at,omitempty"`
	SubawardDetails           *SubawardDetails            `json:"subaward_details,omitempty"`
	SubawardRecipient         *SubawardRecipient          `json:"subaward_recipient,omitempty"`
	UsaspendingPermalink      *string                     `json:"usaspending_permalink,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SubawardRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SubawardRecord) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SubgrantRecord is one subgrant report from the /api/assistance/subgrants/ routes and the subgrant lists under assistance awards and entities.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type SubgrantRecord struct {
	AmountSuspect             *bool                       `json:"amount_suspect,omitempty"`
	AssistanceListings        *string                     `json:"assistance_listings,omitempty"`
	AwardKey                  *string                     `json:"award_key,omitempty"`
	AwardingOffice            *AwardOffice                `json:"awarding_office,omitempty"`
	FAIN                      *string                     `json:"fain,omitempty"`
	FSRSDetails               *FSRSDetails                `json:"fsrs_details,omitempty"`
	FundingOffice             *AwardOffice                `json:"funding_office,omitempty"`
	HighlyCompensatedOfficers []CompensatedOfficer        `json:"highly_compensated_officers,omitempty"`
	Key                       *string                     `json:"key,omitempty"`
	PlaceOfPerformance        *SubawardPlaceOfPerformance `json:"place_of_performance,omitempty"`
	PlaceOfPerformanceID      *string                     `json:"place_of_performance_id,omitempty"`
	PopCdCurrent              *string                     `json:"pop_cd_current,omitempty"`
	PopCdOriginal             *string                     `json:"pop_cd_original,omitempty"`
	PrimeAssistanceGroup      *string                     `json:"prime_assistance_group,omitempty"`
	PrimeAwardeeUEI           *string                     `json:"prime_awardee_uei,omitempty"`
	PrimeRecipient            *RecipientRef               `json:"prime_recipient,omitempty"`
	PrimeRecipientID          *string                     `json:"prime_recipient_id,omitempty"`
	RecipientID               *string                     `json:"recipient_id,omitempty"`
	RecipientParentID         *string                     `json:"recipient_parent_id,omitempty"`
	RecipientParentUEI        *string                     `json:"recipient_parent_uei,omitempty"`
	RecipientUEI              *string                     `json:"recipient_uei,omitempty"`
	RetiredAt                 *string                     `json:"retired_at,omitempty"`
	SubgrantDetails           *SubawardDetails            `json:"subgrant_details,omitempty"`
	SubgrantRecipient         *SubawardRecipient          `json:"subgrant_recipient,omitempty"`
	UsaspendingPermalink      *string                     `json:"usaspending_permalink,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SubgrantRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SubgrantRecord) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// GsaElibraryContractRecord is one GSA eLibrary contract, as ListGsaElibraryContracts and GetGsaElibraryContract return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type GsaElibraryContractRecord struct {
	ContractNumber             *string                 `json:"contract_number,omitempty"`
	CooperativePurchasing      *bool                   `json:"cooperative_purchasing,omitempty"`
	DisasterRecoveryPurchasing *bool                   `json:"disaster_recovery_purchasing,omitempty"`
	FileURLs                   []string                `json:"file_urls,omitempty"`
	IDV                        *GsaElibraryContractIDV `json:"idv,omitempty"`
	Recipient                  *RecipientRef           `json:"recipient,omitempty"`
	Schedule                   *string                 `json:"schedule,omitempty"`
	SINs                       []string                `json:"sins,omitempty"`
	UEI                        *string                 `json:"uei,omitempty"`
	UUID                       *string                 `json:"uuid,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (g *GsaElibraryContractRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, g) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (g GsaElibraryContractRecord) MarshalJSON() ([]byte, error) { return marshalShaped(g) }

// LcatRecord is one labor category rate, as ListLcats, ListEntityLcats, and ListIDVLcats return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type LcatRecord struct {
	BusinessSize       *CodeDescription `json:"business_size,omitempty"`
	Category           *string          `json:"category,omitempty"`
	ContractEnd        *string          `json:"contract_end,omitempty"`
	ContractStart      *string          `json:"contract_start,omitempty"`
	CurrentPrice       *float64         `json:"current_price,omitempty"`
	EducationLevel     *string          `json:"education_level,omitempty"`
	ExperienceRange    *string          `json:"experience_range,omitempty"`
	IDV                *LcatIDV         `json:"idv,omitempty"`
	LaborCategory      *string          `json:"labor_category,omitempty"`
	MinYearsExperience *int             `json:"min_years_experience,omitempty"`
	Recipient          *RecipientRef    `json:"recipient,omitempty"`
	Schedule           *string          `json:"schedule,omitempty"`
	SecurityClearance  *string          `json:"security_clearance,omitempty"`
	SIN                *string          `json:"sin,omitempty"`
	Subcategory        *string          `json:"subcategory,omitempty"`
	UUID               *string          `json:"uuid,omitempty"`
	Worksite           *string          `json:"worksite,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (l *LcatRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, l) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (l LcatRecord) MarshalJSON() ([]byte, error) { return marshalShaped(l) }

// AwardCompetition is the `competition` expand of ContractRecord, IDVRecord, and VehicleAwardeeRecord.
type AwardCompetition struct {
	ContractType                    *CodeDescription `json:"contract_type,omitempty"`
	ExtentCompeted                  *CodeDescription `json:"extent_competed,omitempty"`
	NumberOfOffersReceived          *int             `json:"number_of_offers_received,omitempty"`
	OtherThanFullAndOpenCompetition *CodeDescription `json:"other_than_full_and_open_competition,omitempty"`
	SolicitationDate                *string          `json:"solicitation_date,omitempty"`
	SolicitationIdentifier          *string          `json:"solicitation_identifier,omitempty"`
	SolicitationProcedures          *CodeDescription `json:"solicitation_procedures,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AwardCompetition) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AwardCompetition) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AwardLegislativeMandates is the `legislative_mandates` expand of ContractRecord, IDVRecord, and VehicleAwardeeRecord.
type AwardLegislativeMandates struct {
	ClingerCohenActPlanning            *CodeDescription `json:"clinger_cohen_act_planning,omitempty"`
	ConstructionWageRateRequirements   *CodeDescription `json:"construction_wage_rate_requirements,omitempty"`
	EmploymentEligibilityVerification  *bool            `json:"employment_eligibility_verification,omitempty"`
	InteragencyContractingAuthority    *CodeDescription `json:"interagency_contracting_authority,omitempty"`
	LaborStandards                     *CodeDescription `json:"labor_standards,omitempty"`
	MaterialsSuppliesArticlesEquipment *CodeDescription `json:"materials_supplies_articles_equipment,omitempty"`
	OtherStatutoryAuthority            *CodeDescription `json:"other_statutory_authority,omitempty"`
	ServiceContractInventory           *bool            `json:"service_contract_inventory,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AwardLegislativeMandates) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AwardLegislativeMandates) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AwardPeriodOfPerformance is the `period_of_performance` expand of ContractRecord, OTARecord, and OTIDVRecord.
type AwardPeriodOfPerformance struct {
	CurrentEndDate         *string `json:"current_end_date,omitempty"`
	StartDate              *string `json:"start_date,omitempty"`
	UltimateCompletionDate *string `json:"ultimate_completion_date,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AwardPeriodOfPerformance) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AwardPeriodOfPerformance) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AwardPlaceOfPerformance is the `place_of_performance` expand of ContractRecord, IDVRecord, OTARecord, OTIDVRecord, and VehicleAwardeeRecord.
type AwardPlaceOfPerformance struct {
	CityName    *string `json:"city_name,omitempty"`
	CountryCode *string `json:"country_code,omitempty"`
	CountryName *string `json:"country_name,omitempty"`
	StateCode   *string `json:"state_code,omitempty"`
	StateName   *string `json:"state_name,omitempty"`
	ZipCode     *string `json:"zip_code,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AwardPlaceOfPerformance) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AwardPlaceOfPerformance) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AwardRecipient is the `recipient` expand of ContractRecord, IDVRecord, OTARecord, OTIDVRecord, and VehicleAwardeeRecord.
type AwardRecipient struct {
	CAGE              *string `json:"cage,omitempty"`
	CAGECode          *string `json:"cage_code,omitempty"`
	DisplayName       *string `json:"display_name,omitempty"`
	LegalBusinessName *string `json:"legal_business_name,omitempty"`
	UEI               *string `json:"uei,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AwardRecipient) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AwardRecipient) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// AwardTransaction is the `transactions` expand of ContractRecord, IDVRecord, OTARecord, OTIDVRecord, and VehicleAwardeeRecord.
type AwardTransaction struct {
	ActionType         *string  `json:"action_type,omitempty"`
	Description        *string  `json:"description,omitempty"`
	ModificationNumber *string  `json:"modification_number,omitempty"`
	Obligated          *float64 `json:"obligated,omitempty"`
	TransactionDate    *string  `json:"transaction_date,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AwardTransaction) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AwardTransaction) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// CompensatedOfficer is the `highly_compensated_officers` expand of SubawardRecord and SubgrantRecord.
type CompensatedOfficer struct {
	Amount *float64 `json:"amount,omitempty"`
	Name   *string  `json:"name,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (c *CompensatedOfficer) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, c) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (c CompensatedOfficer) MarshalJSON() ([]byte, error) { return marshalShaped(c) }

// ContractVehicle is the `vehicle` expand of ContractRecord.
type ContractVehicle struct {
	AgencyID                *string  `json:"agency_id,omitempty"`
	AwardDate               *string  `json:"award_date,omitempty"`
	ContractType            *string  `json:"contract_type,omitempty"`
	Description             []string `json:"description,omitempty"`
	FiscalYear              *int     `json:"fiscal_year,omitempty"`
	LastDateToOrder         *string  `json:"last_date_to_order,omitempty"`
	NAICSCode               *int     `json:"naics_code,omitempty"`
	PSCCode                 *string  `json:"psc_code,omitempty"`
	SetAside                *string  `json:"set_aside,omitempty"`
	SolicitationDate        *string  `json:"solicitation_date,omitempty"`
	SolicitationDescription *string  `json:"solicitation_description,omitempty"`
	SolicitationIdentifier  *string  `json:"solicitation_identifier,omitempty"`
	SolicitationTitle       *string  `json:"solicitation_title,omitempty"`
	TypeOfIdc               *string  `json:"type_of_idc,omitempty"`
	UUID                    *string  `json:"uuid,omitempty"`
	VehicleType             *string  `json:"vehicle_type,omitempty"`
	WhoCanUse               *string  `json:"who_can_use,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (c *ContractVehicle) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, c) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (c ContractVehicle) MarshalJSON() ([]byte, error) { return marshalShaped(c) }

// FSRSDetails is the `fsrs_details` expand of SubawardRecord and SubgrantRecord.
type FSRSDetails struct {
	ID               *string `json:"id,omitempty"`
	LastModifiedDate *string `json:"last_modified_date,omitempty"`
	Month            *int    `json:"month,omitempty"`
	Year             *int    `json:"year,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (f *FSRSDetails) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, f) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (f FSRSDetails) MarshalJSON() ([]byte, error) { return marshalShaped(f) }

// GsaElibraryContractIDV is the `idv` expand of GsaElibraryContractRecord.
type GsaElibraryContractIDV struct {
	AwardDate *string `json:"award_date,omitempty"`
	Key       *string `json:"key,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (g *GsaElibraryContractIDV) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, g) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (g GsaElibraryContractIDV) MarshalJSON() ([]byte, error) { return marshalShaped(g) }

// IDVGsaElibrary is the `gsa_elibrary` expand of IDVRecord and VehicleAwardeeRecord.
type IDVGsaElibrary struct {
	ContractNumber             *string        `json:"contract_number,omitempty"`
	CooperativePurchasing      *bool          `json:"cooperative_purchasing,omitempty"`
	DisasterRecoveryPurchasing *bool          `json:"disaster_recovery_purchasing,omitempty"`
	ExternalID                 *string        `json:"external_id,omitempty"`
	ExtractedText              *string        `json:"extracted_text,omitempty"`
	FileURLs                   []string       `json:"file_urls,omitempty"`
	Schedule                   *string        `json:"schedule,omitempty"`
	SINs                       []string       `json:"sins,omitempty"`
	SourceData                 map[string]any `json:"source_data,omitempty"`
	UEI                        *string        `json:"uei,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (i *IDVGsaElibrary) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, i) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (i IDVGsaElibrary) MarshalJSON() ([]byte, error) { return marshalShaped(i) }

// IDVPeriodOfPerformance is the `period_of_performance` expand of IDVRecord and VehicleAwardeeRecord.
type IDVPeriodOfPerformance struct {
	LastDateToOrder *string `json:"last_date_to_order,omitempty"`
	StartDate       *string `json:"start_date,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (i *IDVPeriodOfPerformance) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, i) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (i IDVPeriodOfPerformance) MarshalJSON() ([]byte, error) { return marshalShaped(i) }

// LcatIDV is the `idv` expand of LcatRecord.
type LcatIDV struct {
	AwardDate *string `json:"award_date,omitempty"`
	Key       *string `json:"key,omitempty"`
	PIID      *string `json:"piid,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (l *LcatIDV) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, l) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (l LcatIDV) MarshalJSON() ([]byte, error) { return marshalShaped(l) }

// NAICSRef is the `naics` expand of ContractRecord, IDVRecord, and VehicleAwardeeRecord.
type NAICSRef struct {
	Code        *int    `json:"code,omitempty"`
	Description *string `json:"description,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (n *NAICSRef) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, n) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (n NAICSRef) MarshalJSON() ([]byte, error) { return marshalShaped(n) }

// ParentAward is the `parent_award` expand of ContractRecord, IDVRecord, OTARecord, and VehicleAwardeeRecord.
type ParentAward struct {
	Key  *string `json:"key,omitempty"`
	PIID *string `json:"piid,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (p *ParentAward) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, p) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (p ParentAward) MarshalJSON() ([]byte, error) { return marshalShaped(p) }

// RecipientRef is the `prime_recipient` and `recipient` expands of SubawardRecord, SubgrantRecord, GsaElibraryContractRecord, and LcatRecord.
type RecipientRef struct {
	DisplayName *string `json:"display_name,omitempty"`
	UEI         *string `json:"uei,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (r *RecipientRef) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, r) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (r RecipientRef) MarshalJSON() ([]byte, error) { return marshalShaped(r) }

// SubawardDetails is the `subaward_details` and `subgrant_details` expands of SubawardRecord and SubgrantRecord.
type SubawardDetails struct {
	ActionDate  *string  `json:"action_date,omitempty"`
	Amount      *float64 `json:"amount,omitempty"`
	Description *string  `json:"description,omitempty"`
	FiscalYear  *int     `json:"fiscal_year,omitempty"`
	Number      *string  `json:"number,omitempty"`
	Type        *string  `json:"type,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SubawardDetails) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SubawardDetails) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SubawardPlaceOfPerformance is the `place_of_performance` expand of SubawardRecord and SubgrantRecord.
type SubawardPlaceOfPerformance struct {
	City        *string `json:"city,omitempty"`
	CountryCode *string `json:"country_code,omitempty"`
	State       *string `json:"state,omitempty"`
	Zip         *string `json:"zip,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SubawardPlaceOfPerformance) UnmarshalJSON(data []byte) error {
	return unmarshalShaped(data, s)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SubawardPlaceOfPerformance) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SubawardRecipient is the `subaward_recipient` and `subgrant_recipient` expands of SubawardRecord and SubgrantRecord.
type SubawardRecipient struct {
	DisplayName *string `json:"display_name,omitempty"`
	DUNS        *string `json:"duns,omitempty"`
	UEI         *string `json:"uei,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SubawardRecipient) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SubawardRecipient) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// SubawardsSummary is the `subawards_summary` expand of ContractRecord, IDVRecord, and VehicleAwardeeRecord.
type SubawardsSummary struct {
	Count       *int     `json:"count,omitempty"`
	TotalAmount *float64 `json:"total_amount,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (s *SubawardsSummary) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, s) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (s SubawardsSummary) MarshalJSON() ([]byte, error) { return marshalShaped(s) }

// VehicleAgencyDetails is the `agency_details` expand of VehicleRecord.
type VehicleAgencyDetails struct {
	AwardingOffice *AwardOffice `json:"awarding_office,omitempty"`
	FundingOffice  *AwardOffice `json:"funding_office,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (v *VehicleAgencyDetails) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, v) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (v VehicleAgencyDetails) MarshalJSON() ([]byte, error) { return marshalShaped(v) }

// VehicleCompetitionDetails is the `competition_details` expand of VehicleRecord.
type VehicleCompetitionDetails struct {
	CommercialItemAcquisitionProcedures              *string `json:"commercial_item_acquisition_procedures,omitempty"`
	EvaluatedPreference                              *string `json:"evaluated_preference,omitempty"`
	ExtentCompeted                                   *string `json:"extent_competed,omitempty"`
	MostRecentSolicitationDate                       *string `json:"most_recent_solicitation_date,omitempty"`
	NumberOfOffersReceived                           *int    `json:"number_of_offers_received,omitempty"`
	OriginalSolicitationDate                         *string `json:"original_solicitation_date,omitempty"`
	OtherThanFullAndOpenCompetition                  *string `json:"other_than_full_and_open_competition,omitempty"`
	SetAside                                         *string `json:"set_aside,omitempty"`
	SimplifiedProceduresForCertainCommercialItems    *string `json:"simplified_procedures_for_certain_commercial_items,omitempty"`
	SmallBusinessCompetitivenessDemonstrationProgram *string `json:"small_business_competitiveness_demonstration_program,omitempty"`
	SolicitationIdentifier                           *string `json:"solicitation_identifier,omitempty"`
	SolicitationProcedures                           *string `json:"solicitation_procedures,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (v *VehicleCompetitionDetails) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, v) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (v VehicleCompetitionDetails) MarshalJSON() ([]byte, error) { return marshalShaped(v) }

// VehicleMetrics is the `metrics` expand of VehicleRecord.
type VehicleMetrics struct {
	AvgOffersReceived        *float64 `json:"avg_offers_received,omitempty"`
	AvgOrderValue            *float64 `json:"avg_order_value,omitempty"`
	AwardConcentrationHHI    *float64 `json:"award_concentration_hhi,omitempty"`
	CompetedRate             *float64 `json:"competed_rate,omitempty"`
	DaysSinceLastOrder       *int     `json:"days_since_last_order,omitempty"`
	MaxOrderValue            *float64 `json:"max_order_value,omitempty"`
	ObligationToCeilingRatio *float64 `json:"obligation_to_ceiling_ratio,omitempty"`
	OrderConcentrationHHI    *float64 `json:"order_concentration_hhi,omitempty"`
	RecentObligations24mo    *float64 `json:"recent_obligations_24mo,omitempty"`
	RecentOrders24mo         *int     `json:"recent_orders_24mo,omitempty"`
	TopRecipientShare        *float64 `json:"top_recipient_share,omitempty"`
	UsingAgencyCount         *int     `json:"using_agency_count,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (v *VehicleMetrics) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, v) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (v VehicleMetrics) MarshalJSON() ([]byte, error) { return marshalShaped(v) }
