package main

// record is one top-level model: the contract resource it types, its Go name, and the family file it goes in.
type record struct {
	key    string
	name   string
	family string
	doc    string
}

// records lists every shaped model in the order the generated files emit them.
var records = []record{
	{"contracts", "ContractRecord", "awards", "one contract, as ListContracts, GetContract, ListIDVAwards, ListVehicleOrders, and the agency and entity contract lists return it."},
	{"idvs", "IDVRecord", "awards", "one indefinite delivery vehicle, as ListIDVs, GetIDV, ListIDVChildIDVs, and ListEntityIDVs return it."},
	{"otas", "OTARecord", "awards", "one other transaction agreement, as ListOTAs, GetOTA, ListOTIDVAwards, and ListEntityOTAs return it."},
	{"otidvs", "OTIDVRecord", "awards", "one other transaction IDV, as ListOTIDVs, GetOTIDV, and ListEntityOTIDVs return it."},
	{"vehicles", "VehicleRecord", "awards", "one contract vehicle, as ListVehicles and GetVehicle return it."},
	{"vehicle_awardees", "VehicleAwardeeRecord", "awards", "one IDV awarded under a vehicle, as ListVehicleAwardees and a vehicle's `awardees` expand return it."},
	{"subawards", "SubawardRecord", "awards", "one subaward report, as ListSubawards, GetSubaward, ListContractSubawards, and ListEntitySubawards return it."},
	{"assistance/subgrants", "SubgrantRecord", "awards", "one subgrant report from the /api/assistance/subgrants/ routes and the subgrant lists under assistance awards and entities."},
	{"gsa_elibrary_contracts", "GsaElibraryContractRecord", "awards", "one GSA eLibrary contract, as ListGsaElibraryContracts and GetGsaElibraryContract return it."},
	{"entities_lcats", "LcatRecord", "awards", "one labor category rate, as ListLcats, ListEntityLcats, and ListIDVLcats return it."},
	{"assistance/grants", "AssistanceAwardRecord", "assistance", ""},
	{"opportunities", "OpportunityRecord", "opportunities", "one SAM.gov opportunity, as ListOpportunities and GetOpportunity return it; read an eBuy row with AsEbuyOpportunity."},
	{"notices", "NoticeRecord", "opportunities", "one SAM.gov notice, as ListNotices and GetNotice return it."},
	{"forecasts", "ForecastRecord", "opportunities", "one procurement forecast, as ListForecasts and GetForecast return it."},
	{"grants", "GrantRecord", "opportunities", "one Grants.gov opportunity, as ListGrants and GetGrant return it."},
	{"sled/opportunities", "SledOpportunityRecord", "opportunities", "one state or local opportunity, as ListSledOpportunities and GetSledOpportunity return it."},
	{"sled/forecasts", "SledForecastRecord", "opportunities", "one state or local forecast, as ListSledForecasts and GetSledForecast return it."},
	{"ebuy/requests", "EbuyRequestRecord", "opportunities", "one GSA eBuy request, as ListEbuyRequests and GetEbuyRequest return it."},
	{"sbir/topics", "SbirTopicRecord", "opportunities", "one SBIR/STTR topic, as ListSbirTopics and GetSbirTopic return it."},
	{"sbir/solicitations", "SbirSolicitationRecord", "opportunities", "one DoD DSIP solicitation, as ListSbirSolicitations and GetSbirSolicitation return it."},
	{"dibbs/rfqs", "DibbsRfqRecord", "opportunities", "one DLA DIBBS request for quotation, as ListDibbsRfqs and GetDibbsRfq return it."},
	{"dibbs/rfps", "DibbsRfpRecord", "opportunities", "one DLA DIBBS request for proposal, as ListDibbsRfps and GetDibbsRfp return it."},
	{"dibbs/awards", "DibbsAwardRecord", "opportunities", "one DLA DIBBS award, as ListDibbsAwards and GetDibbsAward return it."},
	{"entities", "EntityRecord", "entities", "one SAM.gov entity, as ListEntities and GetEntity return it."},
	{"organizations", "OrganizationRecord", "entities", "one federal organization, as ListOrganizations and GetOrganization return it."},
	{"agencies", "AgencyRecord", "entities", ""},
	{"departments", "DepartmentRecord", "entities", ""},
	{"offices", "OfficeRecord", "entities", "one contracting office, as ListOffices and GetOffice return it."},
	{"budget/accounts", "BudgetAccountRecord", "entities", "one budget account-year, as ListBudgetAccounts and GetBudgetAccount return it."},
	{"itdashboard", "ItDashboardInvestmentRecord", "entities", "one federal IT investment, as ListItDashboard and GetItDashboard return it."},
	{"exclusions", "ExclusionRecord", "entities", "one SAM.gov exclusion, as ListExclusions and GetExclusion return it."},
	{"federal_register", "FederalRegisterDocumentRecord", "entities", "one Federal Register document, as ListFederalRegisterDocuments and GetFederalRegisterDocument return it."},
	{"news/award_announcements", "AwardAnnouncementRecord", "entities", "one award announcement, as ListAwardAnnouncements and GetAwardAnnouncement return it."},
	{"protests", "ProtestRecord", "entities", ""},
	{"contract_appeals", "ContractAppealRecord", "entities", ""},
	{"naics", "NAICSRecord", "reference", "one NAICS code, as ListNAICS and GetNAICS return it."},
	{"psc", "PSCRecord", "reference", "one product or service code, as ListPSC and GetPSC return it."},
	{"mas_sins", "MasSinRecord", "reference", "one GSA MAS special item number, as ListMasSins and GetMasSin return it."},
	{"business_types", "BusinessTypeRecord", "reference", "one SAM.gov business type, as ListBusinessTypes and GetBusinessType return it."},
	{"assistance_listings", "AssistanceListingRecord", "reference", "one assistance listing (CFDA program), as ListAssistanceListings and GetAssistanceListing return it."},
}

// familyFiles maps each family to the generated file that holds its types; a type two families share goes in shared.
var familyFiles = map[string]string{
	"awards":        "award_models.go",
	"opportunities": "opportunity_models.go",
	"entities":      "entity_models.go",
	"reference":     "reference_models.go",
	"assistance":    "assistance_models.go",
	"shared":        "shared_models.go",
}

// handwritten records keep their own field-by-field docs in a hand-written file; the generator still types their nested expands.
var handwritten = map[string]bool{
	"AgencyRecord":          true,
	"DepartmentRecord":      true,
	"ContractAppealRecord":  true,
	"ProtestRecord":         true,
	"AssistanceAwardRecord": true,
}

// synthetic builds a record whose route has no contract resource of its own: base's node plus the named type map's fields.
// contractKey and contractPath name the contract subtree the record's keys must cover; routeOnly lists the keys only that route adds.
var synthetic = map[string]struct {
	base         string
	contractKey  string
	contractPath string
	routeOnly    []string
}{
	"vehicle_awardees": {base: "idvs", contractKey: "vehicles", contractPath: "awardees", routeOnly: []string{"idv_contracts_value", "idv_obligations", "order_count"}},
}

// curated names a nested type where the path-derived name would be wrong or ambiguous.
var curated = map[[2]string]string{
	{"contracts", "place_of_performance"}:        "AwardPlaceOfPerformance",
	{"contracts", "recipient"}:                   "AwardRecipient",
	{"contracts", "transactions"}:                "AwardTransaction",
	{"contracts", "officers"}:                    "AwardOfficers",
	{"contracts", "parent_award"}:                "ParentAward",
	{"subawards", "prime_recipient"}:             "RecipientRef",
	{"opportunities", "primary_contact"}:         "OpportunityContact",
	{"contracts", "competition"}:                 "AwardCompetition",
	{"contracts", "legislative_mandates"}:        "AwardLegislativeMandates",
	{"contracts", "naics"}:                       "NAICSRef",
	{"contracts", "period_of_performance"}:       "AwardPeriodOfPerformance",
	{"contracts", "subawards_summary"}:           "SubawardsSummary",
	{"opportunities", "agency"}:                  "AgencyRef",
	{"grants", "grantor_contact"}:                "Contact",
	{"dibbs/awards", "awardee"}:                  "EntityRef",
	{"idvs", "gsa_elibrary"}:                     "IDVGsaElibrary",
	{"idvs", "period_of_performance"}:            "IDVPeriodOfPerformance",
	{"subawards", "fsrs_details"}:                "FSRSDetails",
	{"subawards", "highly_compensated_officers"}: "CompensatedOfficer",
	{"subawards", "place_of_performance"}:        "SubawardPlaceOfPerformance",
	{"subawards", "subaward_details"}:            "SubawardDetails",
	{"subawards", "subaward_recipient"}:          "SubawardRecipient",
	{"opportunities", "attachments"}:             "OpportunityAttachment",
	{"opportunities", "meta.notice_type"}:        "NoticeType",
	{"opportunities", "place_of_performance"}:    "OpportunityPlaceOfPerformance",
	{"sled/opportunities", "organization"}:       "SledOrganization",
	{"entities", "federal_obligations"}:          "FederalObligations",
	{"opportunities", "set_aside"}:               "OpportunitySetAside",
	{"organizations", "children"}:                "OrganizationRef",
	{"entities", "mailing_address"}:              "EntityAddress",
	{"psc", "current"}:                           "PSCDescription",
}

// reuse points an expand at another model instead of generating one; its contract subtree must be covered by that model's.
var reuse = map[[2]string]string{
	{"vehicles", "awardees"}:                       "VehicleAwardeeRecord",
	{"vehicles", "opportunity"}:                    "OpportunityRecord",
	{"vehicle_awardees", "orders"}:                 "ContractRecord",
	{"idvs", "awards"}:                             "ContractRecord",
	{"vehicle_awardees", "awards"}:                 "ContractRecord",
	{"agencies", "department"}:                     "DepartmentRecord",
	{"offices", "department"}:                      "DepartmentRecord",
	{"assistance/grants", "recipient"}:             "AssistanceRecipient",
	{"assistance/grants", "place_of_performance"}:  "AssistancePlaceOfPerformance",
	{"assistance/grants", "period_of_performance"}: "AssistancePeriodOfPerformance",
	{"assistance/grants", "assistance_type"}:       "AssistanceTypeRef",
	{"assistance/grants", "assistance_listing"}:    "AssistanceListingRef",
	{"assistance/grants", "listings"}:              "AssistanceAwardListing",
	{"assistance/grants", "transactions"}:          "AssistanceTransaction",
}

// reuseRecord names the record whose contract tree a reused model covers, for the models generated here.
var reuseRecord = map[string]string{
	"VehicleAwardeeRecord": "vehicle_awardees",
	"OpportunityRecord":    "opportunities",
	"ContractRecord":       "contracts",
	"DepartmentRecord":     "departments",
}

// reuseAnyKey types every expand of the given name with one hand-written model.
var reuseAnyKey = map[string]string{"obligations_by_fiscal_year": "FiscalYearObligation"}

// fieldOverride types a leaf the type map leaves opaque, or an expand-shaped leaf, with a named Go type.
var fieldOverride = map[[2]string]string{
	{"assistance/grants", "recipient.highest_owner"}:  "*AssistanceRecipientOwner",
	{"assistance/grants", "recipient.business_types"}: "[]AssistanceRecipientBusinessType",
	{"budget/accounts", "source_anomalies"}:           "[]BudgetSourceAnomaly",
	{"vehicles", "agency_details.awarding_office"}:    "*AwardOffice",
	{"vehicles", "agency_details.funding_office"}:     "*AwardOffice",
}

// subsetType is a model a fieldless-expand node reuses when its fields are a subset of the model's, with equal types.
type subsetType struct {
	name   string
	fields map[string]string
}

var subsetTypes = []subsetType{
	{"AwardOffice", map[string]string{"organization_id": "string", "office_code": "string", "office_name": "string", "agency_code": "string", "agency_name": "string", "department_code": "string", "department_name": "string"}},
	{"CodeDescription", map[string]string{"code": "string", "description": "string"}},
}

// leafStruct is a fixed-key JSON object the shape contract treats as one leaf; the keys come from the tango code that writes it.
type leafStruct struct {
	name   string
	doc    string
	fields map[string]string
}

var leafStructs = []leafStruct{}

// initialisms spells these name parts in Go's all-caps (or mixed) form.
var initialisms = map[string]string{
	"id": "ID", "ids": "IDs", "uri": "URI", "url": "URL", "urls": "URLs", "uuid": "UUID", "uuids": "UUIDs", "uei": "UEI", "duns": "DUNS", "piid": "PIID", "piids": "PIIDs",
	"fain": "FAIN", "cfda": "CFDA", "cfr": "CFR", "naics": "NAICS", "psc": "PSC", "idv": "IDV", "ot": "OT", "it": "IT", "html": "HTML", "pdf": "PDF", "cio": "CIO", "sba": "SBA",
	"gsa": "GSA", "sam": "SAM", "cage": "CAGE", "fpds": "FPDS", "cgac": "CGAC", "aac": "AAC", "fh": "FH", "fsrs": "FSRS", "hhi": "HHI", "epa": "EPA", "g2x": "G2X", "sai": "SAI",
	"uii": "UII", "nsn": "NSN", "dba": "DBA", "s3": "S3", "bea": "BEA", "iija": "IIJA", "ai": "AI", "cagr": "CAGR", "sin": "SIN", "sins": "SINs", "api": "API", "json": "JSON",
	"dod": "DoD", "yoy": "YoY", "qa": "QA", "toc": "TOC", "ip": "IP", "ui": "UI", "dodaac": "DoDAAC",
}
