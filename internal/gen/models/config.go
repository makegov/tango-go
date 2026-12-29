package main

import (
	"slices"
	"strings"
)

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

// prodOnly lists keys prod sends inside a contract object that the contract's field list leaves out, keyed by record and path.
var prodOnly = map[[2]string][]string{
	{"protests", "dockets"}: {"base_case_number"},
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
	{"assistance/grants", "recipient.highest_owner"}:       "*AssistanceRecipientOwner",
	{"assistance/grants", "recipient.business_types"}:      "[]AssistanceRecipientBusinessType",
	{"budget/accounts", "source_anomalies"}:                "[]BudgetSourceAnomaly",
	{"vehicles", "agency_details.awarding_office"}:         "*AwardOffice",
	{"vehicles", "agency_details.funding_office"}:          "*AwardOffice",
	{"forecasts", "primary_contact"}:                       "*ForecastContact",
	{"forecasts", "display.primary_contact"}:               "*ForecastContact",
	{"entities", "federal_obligations.active"}:             "*FederalObligationTotals",
	{"entities", "federal_obligations.total"}:              "*FederalObligationTotals",
	{"naics", "federal_obligations.active"}:                "*FederalObligationTotals",
	{"naics", "federal_obligations.total"}:                 "*FederalObligationTotals",
	{"entities", "past_performance.summary"}:               "*EntityPastPerformanceSummary",
	{"entities", "past_performance.top_agencies"}:          "[]EntityPastPerformanceAgency",
	{"organizations", "budget_appropriation.summary"}:      "*OrganizationAppropriationSummary",
	{"organizations", "budget_appropriation.top_accounts"}: "[]OrganizationAppropriationAccount",
	{"organizations", "budget_spending.summary"}:           "*OrganizationSpendingSummary",
	{"organizations", "budget_spending.top_accounts"}:      "[]OrganizationSpendingAccount",
	{"budget/accounts", "appendix.request"}:                "*BudgetAppendixRequest",
	{"exclusions", "primary_address"}:                      "*ExclusionAddress",
	{"exclusions", "secondary_address"}:                    "*ExclusionAddress",
	{"exclusions", "more_locations"}:                       "*ExclusionLocation",
	{"exclusions", "references"}:                           "*ExclusionReference",
	{"ebuy/requests", "amendments"}:                        "[]EbuyRequestAmendment",
	{"news/award_announcements", "corrections"}:            "[]AwardAnnouncementCorrection",
	{"federal_register", "agencies"}:                       "[]FederalRegisterAgency",
	{"sled/opportunities", "category_codes"}:               "[]SledCategoryCode",
	{"sled/opportunities", "revisions.changes"}:            "*SledRevisionChanges",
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

// leafStruct is a fixed-key JSON object the shape contract treats as one leaf; the keys come from the tango code that writes it and prod's responses.
// leafInto names the field a bare string decodes into, for a leaf whose items can also arrive as a plain value.
type leafStruct struct {
	name     string
	doc      string
	fields   map[string]string
	leafInto string
}

var leafStructs = []leafStruct{
	{"ForecastContact", "a forecast's `primary_contact`, written by the forecast loader.", map[string]string{"email": "string", "name": "string", "phone": "string", "title": "string"}, ""},
	{"FederalObligationTotals", "an `active` or `total` block of federal obligations; the subaward and IDV counts come only on an entity.", map[string]string{"awards_count": "int", "awards_obligated": "float", "idv_count": "int", "subawards_count": "int", "subawards_obligated": "float"}, ""},
	{"EntityPastPerformanceSummary", "the `summary` of an entity's past performance.", map[string]string{"agency_count": "int", "naics_count": "int", "psc_count": "int", "total_awards": "int", "total_obligated": "float"}, ""},
	{"EntityPastPerformanceAgency", "one of an entity's `top_agencies` by obligations.", map[string]string{"agency_code": "string", "agency_name": "string", "awards_count": "int", "department_code": "string", "department_name": "string", "obligations": "float", "top_naics": "[]string", "top_psc": "[]string"}, ""},
	{"OrganizationAppropriationSummary", "the `summary` of an organization's budget appropriation; a ratio is a percentage.", map[string]string{"apportioned": "float", "apportioned_to_enacted_pct": "float", "assistance_obligated": "float", "contract_obligated": "float", "contract_share_of_obligated": "float", "enacted_ba": "float", "enacted_to_requested_pct": "float", "obligated_to_apportioned_pct": "float", "obligated_to_enacted_pct": "float", "obligated_total": "float", "outlayed_to_obligated_pct": "float", "outlayed_total": "float", "requested_ba": "float", "unobligated_balance": "float"}, ""},
	{"OrganizationAppropriationAccount", "one of the `top_accounts` of an organization's budget appropriation.", map[string]string{"account_title": "string", "ba_growth_next_year_pct": "float", "bea_category": "string", "bureau_name": "string", "contract_obligated": "float", "contract_share_of_obligated_capped": "float", "enacted_ba": "float", "federal_account_symbol": "string", "obligated_to_apportioned_pct_capped": "float", "obligated_total": "float", "outlayed_total": "float"}, ""},
	{"OrganizationSpendingSummary", "the `summary` of an organization's contract spending.", map[string]string{"contract_obligated": "float", "contract_outlayed": "float", "n_contracts": "int", "n_distinct_accounts": "int", "n_distinct_funding_offices": "int", "n_distinct_recipients": "int"}, ""},
	{"OrganizationSpendingAccount", "one of the `top_accounts` of an organization's contract spending.", map[string]string{"account_title": "string", "contract_obligated": "float", "contract_outlayed": "float", "federal_account_symbol": "string", "n_distinct_recipients": "int"}, ""},
	{"BudgetAppendixRequest", "the `request` block of a budget account's appendix: the requested amount for each object class.", map[string]string{"requested_contractual_services": "float", "requested_equipment": "float", "requested_grants_subsidies": "float", "requested_insurance_claims": "float", "requested_interest_dividends": "float", "requested_investments_loans": "float", "requested_land_structures": "float", "requested_other_object_class": "float", "requested_personnel_benefits": "float", "requested_personnel_comp": "float", "requested_printing": "float", "requested_rent_communications_utilities": "float", "requested_supplies_materials": "float", "requested_total_from_object_class": "float", "requested_transportation": "float", "requested_travel": "float"}, ""},
	{"ExclusionAddress", "an exclusion's `primary_address` or `secondary_address`, keyed as SAM.gov sends it; an empty part is left out.", map[string]string{"addressLine1": "string", "addressLine2": "string", "city": "string", "countryCode": "string", "stateOrProvinceCode": "string", "zipCode": "string", "zipCodePlus4": "string"}, ""},
	{"ExclusionLocation", "an exclusion's `more_locations` block, keyed as SAM.gov sends it; an empty part is left out.", map[string]string{"addressLine1": "string", "addressLine2": "string", "cageCode": "string", "city": "string", "countryCode": "string", "exclusionName": "string", "npi": "string", "stateOrProvinceCode": "string", "ueiSAM": "string", "zipCode": "string", "zipCodePlus4": "string"}, ""},
	{"ExclusionReference", "an exclusion's `references` block, keyed as SAM.gov sends it.", map[string]string{"exclusionName": "string", "type": "string"}, ""},
	{"EbuyRequestAmendment", "one of an eBuy request's `amendments`.", map[string]string{"identifier": "string", "note": "string", "time": "string", "version": "int"}, ""},
	{"AwardAnnouncementCorrection", "one of an announcement's `corrections`.", map[string]string{"article_id": "string", "changes": "[]AwardAnnouncementCorrectionChange", "position": "int", "publish_date": "date", "text": "string"}, ""},
	{"AwardAnnouncementCorrectionChange", "one field a correction changed; Previous and Corrected keep whatever JSON value the release printed.", map[string]string{"corrected": "any", "field": "string", "previous": "any"}, ""},
	{"FederalRegisterAgency", "one of a document's `agencies`, as the Federal Register lists it; ParentID is nil for a top-level agency.", map[string]string{"id": "int", "json_url": "string", "name": "string", "parent_id": "int", "raw_name": "string", "slug": "string", "url": "string"}, ""},
	{"SledCategoryCode", "one of a SLED opportunity's `category_codes`, a code tagged with its scheme (`nigp`, `unspsc`, `naics`, `text`, or `unknown`); a legacy row's bare code string lands in Code.", map[string]string{"code": "string", "scheme": "string"}, "code"},
}

// initialisms spells these name parts in Go's all-caps (or mixed) form.
var initialisms = map[string]string{
	"id": "ID", "ids": "IDs", "uri": "URI", "url": "URL", "urls": "URLs", "uuid": "UUID", "uuids": "UUIDs", "uei": "UEI", "duns": "DUNS", "piid": "PIID", "piids": "PIIDs",
	"fain": "FAIN", "cfda": "CFDA", "cfr": "CFR", "naics": "NAICS", "psc": "PSC", "idv": "IDV", "ot": "OT", "it": "IT", "html": "HTML", "pdf": "PDF", "cio": "CIO", "sba": "SBA",
	"gsa": "GSA", "sam": "SAM", "cage": "CAGE", "fpds": "FPDS", "cgac": "CGAC", "aac": "AAC", "fh": "FH", "fsrs": "FSRS", "hhi": "HHI", "epa": "EPA", "g2x": "G2X", "sai": "SAI",
	"uii": "UII", "nsn": "NSN", "dba": "DBA", "s3": "S3", "bea": "BEA", "iija": "IIJA", "ai": "AI", "cagr": "CAGR", "sin": "SIN", "sins": "SINs", "api": "API", "json": "JSON",
	"dod": "DoD", "yoy": "YoY", "qa": "QA", "toc": "TOC", "ip": "IP", "ui": "UI", "dodaac": "DoDAAC", "cui": "CUI", "fob": "FOB", "clin": "CLIN", "dpas": "DPAS", "qup": "QUP",
}

// source is one observed-types.json resource that returns a record's payload, at prefix inside each row ("" for the row itself).
type source struct {
	resource string
	prefix   string
}

// observedSources lists, for a record more than one route returns, every observed resource that returns it; a record not listed reads the resource of its own key.
var observedSources = map[string][]source{
	"contracts":            {{"contracts", ""}, {"entities_contracts", ""}, {"idvs_awards", ""}, {"vehicles_orders", ""}},
	"idvs":                 {{"idvs", ""}, {"entities_idvs", ""}, {"idvs_idvs", ""}},
	"otas":                 {{"otas", ""}, {"entities_otas", ""}, {"otidvs_awards", ""}},
	"otidvs":               {{"otidvs", ""}, {"entities_otidvs", ""}},
	"subawards":            {{"subawards", ""}, {"contracts_subawards", ""}, {"entities_subawards", ""}},
	"assistance/subgrants": {{"assistance/subgrants", ""}, {"entities_subgrants", ""}},
	"assistance/grants":    {{"assistance/grants", ""}, {"assistance/direct_payments", ""}, {"assistance/loans", ""}, {"assistance/other", ""}},
	"entities_lcats":       {{"entities_lcats", ""}, {"idvs_lcats", ""}},
	"vehicle_awardees":     {{"vehicles", "awardees[]"}},
}

func observedSourcesOf(key string) []source {
	if s, ok := observedSources[key]; ok {
		return s
	}
	return []source{{key, ""}}
}

// payloads groups the list expands and routes that return one payload, so the derivation merges every place prod sent it and the payload gets one type.
// Each expand is a (record, path) pair; each route is an observed resource whose rows are the payload.
// leafKeys are the keys the payload's bare leaf sends beyond the contract's field list; unobserved.json types them under any one of the expands, and flagFields' entries likewise cover the group.
var payloads = []struct {
	expands  [][2]string
	routes   []string
	leafKeys []string
}{
	// An award's transactions expand and the contract and IDV transaction routes all serialize the award's stored transactions; the expand sends action_type as its bare code, the routes as {code, description}.
	// The bare transactions leaf sends each stored transaction whole: the five fields the expand names and these.
	{[][2]string{{"contracts", "transactions"}, {"idvs", "transactions"}, {"otas", "transactions"}, {"otidvs", "transactions"}}, []string{"contracts_transactions", "idvs_transactions"}, []string{
		"transaction_number", "last_modified_date", "created_by", "created_date", "last_modified_by", "current_completion_date", "ultimate_completion_date",
		"last_date_to_order", "base_and_all_options_value", "base_and_exercised_options_value", "total_estimated_order_value", "non_governmental_dollars",
		"undefinitized_action", "contingency_humanitarian_or_peacekeeping_operation", "purchase_card_as_payment_method", "domestic_or_foreign_entity",
		"approved_by", "approval_date", "status", "closed_status", "closed_by", "closed_date",
	}},
	// A SLED opportunity's revisions expand and its revisions route.
	{[][2]string{{"sled/opportunities", "revisions"}}, []string{"sled-opportunities_revisions"}, nil},
}

// extraKeys lists the keys prod sends inside a contract object that its field list leaves out: prodOnly's, and a payload's leaf keys, which a synthetic record shares with its base.
func extraKeys(key, path string) []string {
	out := slices.Clone(prodOnly[[2]string{key, path}])
	if syn, ok := synthetic[key]; ok {
		key = syn.base
	}
	for _, p := range payloads {
		if slices.Contains(p.expands, [2]string{key, path}) {
			out = append(out, p.leafKeys...)
		}
	}
	return out
}

// payloadSiblings lists the same field in every expand of key's payload group, cpath first, for a lookup any of them may answer.
func payloadSiblings(key, cpath string) [][2]string {
	out := [][2]string{{key, cpath}}
	for _, p := range payloads {
		for _, at := range p.expands {
			rest, ok := strings.CutPrefix(cpath, at[1]+".")
			if at[0] != key || !ok {
				continue
			}
			for _, other := range p.expands {
				if other != at {
					out = append(out, [2]string{other[0], other[1] + "." + rest})
				}
			}
		}
	}
	return out
}

// typeNotes adds a sentence to a nested type's doc comment.
var typeNotes = map[string]string{
	"AwardTransaction":           "A shape naming transactions without parentheses, on an award or inside an IDV's awards, returns each stored transaction whole and fills every field; the expand and the transaction routes fill only ActionType, Description, ModificationNumber, Obligated, and TransactionDate.",
	"ProtestDocket":              "DecisionText needs an Enterprise plan, like the case's; below that plan the key is absent rather than null.",
	"DibbsRfqDetails":            "What the RFQ's solicitation document says about the line; nil until the document is parsed. Needs a Small plan or above; below it the API leaves the expand out and names it in `meta.upgrade_hints.fields`.",
	"DibbsRfqApprovedSource":     "One approved source the solicitation document names for the part; the list is empty until the document is parsed. Needs a Small plan or above; below it the API leaves the expand out and names it in `meta.upgrade_hints.fields`.",
	"DibbsRfqReferenceDrawing":   "One drawing the solicitation document cites; the list is empty until the document is parsed. Needs a Small plan or above; below it the API leaves the expand out and names it in `meta.upgrade_hints.fields`.",
	"DibbsRfqProcurementHistory": "One prior award of the RFQ's NSN, newest first. Needs a Small plan or above; below it the API leaves the expand out and names it in `meta.upgrade_hints.fields`.",
	"DibbsRfqText":               "The RFQ's solicitation PDF text; nil until it is extracted. ExtractedText comes only from GetDibbsRfq: ListDibbsRfqs returns 400 for `text(extracted_text)`, and `text(*)` there fills every field but ExtractedText. Needs a Small plan or above; below it the API leaves the expand out and names it in `meta.upgrade_hints.fields`.",
}

// alsoReturnedBy names the client methods that return a nested type as their own rows, for its doc comment.
var alsoReturnedBy = map[string][]string{
	"AwardTransaction":        {"ListContractTransactions", "ListIDVTransactions"},
	"SledOpportunityRevision": {"ListSledOpportunityRevisions"},
}

// isCode reports whether a field holds a code or identifier, which the SDK types as a string whatever JSON type a source sends: a code, a NAICS, PSC, UEI, CAGE, or DUNS, or a *_number or *_identifier.
func isCode(key, cpath, name string) bool {
	if codeFields[[2]string{key, cpath}] {
		return true
	}
	switch {
	case name == "code", name == "number", strings.HasSuffix(name, "_code"), strings.HasSuffix(name, "_codes"), strings.HasSuffix(name, "_identifier"),
		strings.HasSuffix(name, "_number") && !strings.HasPrefix(name, "number_of"):
		return true
	}
	parts := strings.Split(name, "_")
	return slices.Contains([]string{"naics", "psc", "uei", "cage", "duns"}, parts[len(parts)-1])
}

// codeFields are codes whose names don't say so.
var codeFields = map[[2]string]bool{
	// IT Dashboard's investment detail codes, which ITDashboard.gov publishes as integers.
	{"itdashboard", "details.it_infrastructure_and_management_type"}:        true,
	{"itdashboard", "details.mission_delivery_and_management_support_area"}: true,
	// The department's CGAC code (97 for Defense), beside the agency_id code an opportunity sends as a string.
	{"opportunities", "department_id"}: true,
}

// moneyNames are amounts, ratios, and fee ranges a source sends as an integer or a decimal string; every other one arrives as a JSON number and is typed a float without being listed.
var moneyNames = map[string]bool{
	"award_amount": true, "price_evaluation_percent_difference": true, "fee_range_lower_value": true, "fee_range_upper_value": true,
	"award_ceiling": true, "award_floor": true, "estimated_total_funding": true, "revenue_limit": true,
}

// countFields are counts and indexes a source sends as a digit string.
var countFields = map[[2]string]bool{
	{"opportunities", "notice_history.index"}: true,
}

// flagFields are Y/N indicators the API sends as strings; each is typed a bool, which the shared decode reads from "Y", "N", "true", or "false".
// Every value the sampled responses held for these was Y or N; an indicator that also sends anything else, such as an entity NAICS entry's sba_small_business ("E", "null"), stays a string.
var flagFields = map[[2]string]bool{
	{"contracts", "government_furnished_property"}:                                         true,
	{"contracts", "local_area_set_aside"}:                                                  true,
	{"contracts", "simplified_procedures_for_certain_commercial_items"}:                    true,
	{"contracts", "purchase_card_as_payment_method"}:                                       true,
	{"idvs", "government_furnished_property"}:                                              true,
	{"idvs", "local_area_set_aside"}:                                                       true,
	{"idvs", "simplified_procedures_for_certain_commercial_items"}:                         true,
	{"vehicles", "competition_details.simplified_procedures_for_certain_commercial_items"}: true,
	{"otas", "consortia"}:                                                                  true,
	{"otidvs", "consortia"}:                                                                true,
	{"dibbs/rfqs", "set_aside"}:                                                            true,
	{"contracts", "transactions.purchase_card_as_payment_method"}:                          true,
	{"contracts", "transactions.closed_status"}:                                            true,
}

// choiceCodeRecords are the FPDS award records whose choice fields share one type: a field any of them sends as a {code, description} object, such as a contract's undefinitized_action, is a CodeDescription wherever it appears in them, and the bare code another sends (an IDV's, a stored transaction's) reads into its Code.
var choiceCodeRecords = []string{"contracts", "idvs", "otas", "otidvs", "vehicles", "vehicle_awardees"}

// bareLeaf names the field a bare leaf's string decodes into, for an expand whose leaf, named without parentheses, returns a string instead of the object.
// An expand prod sent both ways decodes the bare string into code without being listed here; the entries are the expands whose leaf sends the label, and the ones the API's shaping lists as both a leaf and an expand that no recorded response sent bare.
var bareLeaf = map[[2]string]string{
	{"opportunities", "set_aside"}:           "description",
	{"notices", "set_aside"}:                 "description",
	{"contracts", "award_type"}:              "code",
	{"idvs", "idv_type"}:                     "code",
	{"idvs", "multiple_or_single_award_idv"}: "code",
	{"idvs", "type_of_idc"}:                  "code",
	{"grants", "status"}:                     "code",
	{"assistance/grants", "assistance_type"}: "code",
}
