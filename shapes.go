package tango

// DefaultBaseURL is the public Tango SaaS endpoint.
const DefaultBaseURL = "https://tango.makegov.com"

// ShapeServerDefault is a Shape value that sends no shape at all, so the API applies its own default for the route instead of the SDK's preset.
// It does so in either DefaultShapeMode.
const ShapeServerDefault = "(server-default)"

// DefaultShapeMode picks what a shaped list, get, or iterator sends when the caller leaves Shape empty; set it with WithDefaultShapeMode.
type DefaultShapeMode string

const (
	// DefaultShapeModeMinimal sends the route's Shape* preset, so a call with no shape gets the same fields in every Tango SDK. It is the client's default.
	DefaultShapeModeMinimal DefaultShapeMode = "minimal"

	// DefaultShapeModeAPIDefault sends no shape, so the API applies its own default for the route, as if every call with no Shape passed ShapeServerDefault.
	DefaultShapeModeAPIDefault DefaultShapeMode = "api_default"
)

// Shape presets mirror the canonical defaults in tango-node and tango-python.
// Under DefaultShapeModeMinimal a call with no Shape sends the preset whose doc names it as the default; pass another preset, your own field list, or ShapeServerDefault instead.
const (
	// ShapeContractsMinimal — default for ListContracts, GetContract, ListIDVAwards, ListOTIDVAwards, ListEntityContracts, and the agency contract lists.
	ShapeContractsMinimal = "key,piid,award_date,recipient(display_name),description,total_contract_value"

	// ShapeBudgetAccountsMinimal — default for ListBudgetAccounts and GetBudgetAccount; equal to the API's own default shape.
	// It names source_anomalies, which explains a capped contract_obligated, and attribution_status, which tells "$0 contracts" from "no File C data".
	ShapeBudgetAccountsMinimal = "id,federal_account_symbol,fiscal_year,data_through_period,agency_code,agency_name," +
		"bureau_name,account_title,bea_category,on_off_budget,subfunction_code,account_category," +
		"requested_ba,enacted_ba,apportioned,obligated_total,outlayed_total,unobligated_balance," +
		"contract_obligated,attribution_status,attribution_confidence,contract_obligated_estimated," +
		"contract_share_of_obligated_capped,assistance_obligated,obligated_to_apportioned_pct_capped," +
		"obligated_to_enacted_pct_capped,outlayed_to_obligated_pct_capped,ba_growth_next_year_pct,source_anomalies"

	// ShapeEntitiesMinimal — default for ListEntities.
	ShapeEntitiesMinimal = "uei,legal_business_name,cage_code,business_types"

	// ShapeEntitiesComprehensive — default for GetEntity.
	ShapeEntitiesComprehensive = "uei,legal_business_name,dba_name,cage_code," +
		"business_types,primary_naics,naics_codes,psc_codes," +
		"email_address,entity_url,description,capabilities,keywords," +
		"physical_address,mailing_address," +
		"federal_obligations(*),congressional_district"

	// ShapeForecastsMinimal — default for ListForecasts and GetForecast.
	ShapeForecastsMinimal = "id,title,anticipated_award_date,fiscal_year,naics_code,status"

	// ShapeOpportunitiesMinimal — default for ListOpportunities and GetOpportunity.
	ShapeOpportunitiesMinimal = "opportunity_id,title,solicitation_number,response_deadline,active"

	// ShapeNoticesMinimal — default for ListNotices and GetNotice.
	ShapeNoticesMinimal = "notice_id,title,solicitation_number,posted_date"

	// ShapeProtestsMinimal — default for ListProtests and GetProtest.
	ShapeProtestsMinimal = "case_id,case_number,title,source_system,outcome,filed_date"

	// ShapeContractAppealsMinimal — default for ListContractAppeals; equal to the API's default list shape.
	ShapeContractAppealsMinimal = "uuid,board,docket_numbers,decision_date,appellant,judge,decision_type,url"

	// ShapeContractAppealsComprehensive — default for GetContractAppeal; equal to the API's default detail shape.
	//
	// Deliberately does not name decision_text.
	// The full decision body is served on the Enterprise plan only, so a default shape carrying it would make every detail fetch ask for something most callers cannot read.
	// Name it explicitly when you have the plan:
	//
	//	opts := &GetEntityOptions{Shape: "uuid,board,decision_date,decision_text"}
	ShapeContractAppealsComprehensive = "uuid,board,docket_numbers,decision_date,appellant,judge,decision_type,url," +
		"docket_raw,docket_source,decision_date_repaired,decision_type_raw," +
		"listing_year,first_listed_at,listed,text_status,text_char_count"

	// ShapeAwardAnnouncementsMinimal — default for ListAwardAnnouncements; equal to the API's default list shape.
	//
	// Deliberately does not name text, which can run past 16,000 characters.
	ShapeAwardAnnouncementsMinimal = "uuid,source,source_name,source_url,published_date,award_date,title,amount," +
		"value_kind,action_type,announcement_type,awardee_count,piids,is_modification," +
		"is_multiple_award,is_withdrawn,awardees(*)"

	// ShapeAwardAnnouncementsComprehensive — default for GetAwardAnnouncement; equal to the API's default detail shape.
	ShapeAwardAnnouncementsComprehensive = ShapeAwardAnnouncementsMinimal +
		",source_record_id,text,obligated_at_award,award_kind,award_uuids,civilian," +
		"component,contracting_activity,corrections,organization(*)"

	// ShapeEbuyRequestsMinimal — default for ListEbuyRequests; equal to the API's default shape.
	ShapeEbuyRequestsMinimal = "rfq_id,request_type,title,schedule,sin,status,buyer_name,buyer_agency," +
		"buyer_agency_code,reference_number,issue_date,close_date,attachment_count,link_count,last_seen"

	// ShapeEbuyRequestsComprehensive — default for GetEbuyRequest.
	//
	// Deliberately does not name attachments(extracted_text); name it explicitly when you want the documents' text.
	ShapeEbuyRequestsComprehensive = "rfq_id,request_type,title,description,schedule,sin,status,buyer_name," +
		"buyer_agency,buyer_agency_code,buyer_email,buyer_user_id,reference_number," +
		"award_method,contract_type,commercial_type,follow_on,source_sought,issue_date," +
		"close_date,cancel_date,last_mod_date,pop_start_date,pop_end_date,oco_name," +
		"oco_title,oco_agency,oco_phone,oco_aac,ocs_name,ocs_title,ocs_agency,ocs_phone," +
		"ocs_aac,amendment_count,mod_version,qa_document_count,attachment_count," +
		"link_count,amendments,line_items,addresses,detail_fetched,first_seen,last_seen," +
		"organization(*)," +
		"attachments(doc_seq_num,doc_name,doc_type,doc_path,is_link,doc_session_date)"

	// ShapeAssistanceAwardsMinimal — default for the four assistance award lists and their Get methods.
	ShapeAssistanceAwardsMinimal = "key,fain,uri,award_date,fiscal_year,assistance_type(code,description)," +
		"record_type,cfda_number,assistance_listing(number,title),title," +
		"obligated,pragmatic_obligations,face_value_of_loan,loan_subsidy_cost," +
		"awarding_office(*),funding_office(*),recipient(*),place_of_performance(*)," +
		"period_of_performance(start_date,current_end_date)"

	// ShapeDibbsRfqsMinimal — default for ListDibbsRfqs and GetDibbsRfq.
	ShapeDibbsRfqsMinimal = "uuid,solicitation,nsn,part_number,nomenclature,quantity,issue_date,return_by_date,is_open"

	// ShapeDibbsRfpsMinimal — default for ListDibbsRfps and GetDibbsRfp.
	ShapeDibbsRfpsMinimal = "uuid,solicitation,nsn,part_number,nomenclature,issued_date,closes_date,is_open"

	// ShapeDibbsAwardsMinimal — default for ListDibbsAwards and GetDibbsAward.
	ShapeDibbsAwardsMinimal = "uuid,award_number,solicitation,nsn,part_number,nomenclature," +
		"awardee_cage,award_date,total_contract_price"

	// ShapeExclusionsMinimal — default for ListExclusions and GetExclusion.
	ShapeExclusionsMinimal = "exclusion_key,display_name,entity_name,uei,classification_type,exclusion_type," +
		"excluding_agency_name,activate_date,termination_date,is_currently_excluded"

	// ShapeSbirTopicsMinimal — default for ListSbirTopics and GetSbirTopic.
	ShapeSbirTopicsMinimal = "topic_id,topic_number,title,agency,activity,year," +
		"solicitation_number,open_date,close_date,listed_open"

	// ShapeSbirSolicitationsMinimal — default for ListSbirSolicitations and GetSbirSolicitation.
	ShapeSbirSolicitationsMinimal = "solicitation_id,solicitation_number,title,program,activity," +
		"cycle_name,solicitation_status,year,start_date,end_date"

	// ShapeFederalRegisterMinimal — default for ListFederalRegisterDocuments; equal to the API's default list shape.
	ShapeFederalRegisterMinimal = "uuid,document_number,publication_date,type,subtype,title,abstract,action," +
		"agencies,cfr_references,citation,significant,comments_close_on,effective_on," +
		"html_url,pdf_url"

	// ShapeFederalRegisterComprehensive — default for GetFederalRegisterDocument; equal to the API's default detail shape.
	//
	// Deliberately does not name full_text, which can run to several MB; name it explicitly when you want the document's text.
	ShapeFederalRegisterComprehensive = "uuid,document_number,publication_date,type,subtype,title,abstract,action," +
		"agencies,cfr_references,citation,significant,comments_close_on,effective_on," +
		"html_url,pdf_url,dates,signing_date,start_page,end_page,volume,docket_ids," +
		"dockets,regulation_id_numbers,topics,correction_of,corrections," +
		"executive_order_number,presidential_document_number,proclamation_number," +
		"comment_url,regulations_dot_gov_url,raw_text_url,body_html_url"

	// ShapeGrantsMinimal — default for ListGrants and GetGrant.
	ShapeGrantsMinimal = "grant_id,opportunity_number,title,status(*),agency_code"

	// ShapeIDVsMinimal — default for ListIDVs, ListIDVChildIDVs, and ListEntityIDVs.
	ShapeIDVsMinimal = "key,piid,award_date,recipient(display_name,uei),description,total_contract_value,obligated,idv_type"

	// ShapeIDVsComprehensive — default for GetIDV.
	ShapeIDVsComprehensive = "key,piid,award_date,description,fiscal_year,total_contract_value,obligated," +
		"idv_type,multiple_or_single_award_idv,type_of_idc,period_of_performance(start_date,last_date_to_order)," +
		"recipient(display_name,legal_business_name,uei,cage)," +
		"awarding_office(*),funding_office(*),place_of_performance(*),parent_award(key,piid)," +
		"competition(*),legislative_mandates(*),transactions(*),subawards_summary(*)"

	// ShapeVehiclesMinimal — default for ListVehicles.
	ShapeVehiclesMinimal = "uuid,solicitation_identifier,is_synthetic_solicitation,program_acronym," +
		"organization_id,organization,vehicle_type,description," +
		"idv_count,awardee_count,holder_count,order_winner_count,order_count,total_obligated," +
		"vehicle_obligations,vehicle_contracts_value,latest_award_date," +
		"solicitation_title,solicitation_date"

	// ShapeVehiclesComprehensive — default for GetVehicle.
	ShapeVehiclesComprehensive = "uuid,solicitation_identifier,is_synthetic_solicitation,agency_id,program_acronym," +
		"organization_id,organization(*),vehicle_type,who_can_use," +
		"solicitation_title,solicitation_description,solicitation_date,opportunity_id," +
		"naics_code,psc_code,set_aside," +
		"fiscal_year,award_date,latest_award_date,last_date_to_order," +
		"description,idv_count,awardee_count,holder_count,order_winner_count,order_count,total_obligated," +
		"vehicle_obligations,vehicle_contracts_value," +
		"type_of_idc,contract_type,metrics(*)"

	// ShapeVehicleAwardeesMinimal — default for ListVehicleAwardees.
	ShapeVehicleAwardeesMinimal = "uuid,key,piid,award_date,title,order_count,idv_obligations,idv_contracts_value,recipient(display_name,uei)"

	// ShapeVehicleOrdersMinimal — default for ListVehicleOrders.
	ShapeVehicleOrdersMinimal = "key,piid,award_date,obligated,total_contract_value,description,recipient(display_name,uei)"

	// ShapeOrganizationsMinimal — default for ListOrganizations and GetOrganization.
	ShapeOrganizationsMinimal = "key,fh_key,name,level,type,short_name"

	// ShapeOTAsMinimal — default for ListOTAs, GetOTA, and ListEntityOTAs.
	ShapeOTAsMinimal = "key,piid,award_date,recipient(display_name,uei),description,total_contract_value,obligated"

	// ShapeOTIDVsMinimal — default for ListOTIDVs, GetOTIDV, and ListEntityOTIDVs.
	ShapeOTIDVsMinimal = "key,piid,award_date,recipient(display_name,uei),description,total_contract_value,obligated,idv_type"

	// ShapeSubawardsMinimal — default for ListSubawards, GetSubaward, ListContractSubawards, and ListEntitySubawards.
	// The API rejects "id" and "amount" in subaward shapes; stick to the canonical fields.
	ShapeSubawardsMinimal = "award_key,prime_recipient(uei,display_name),subaward_recipient(uei,display_name)"

	// ShapeSubgrantsMinimal — default for the subgrant lists and GetSubgrant; the subgrant twin of ShapeSubawardsMinimal.
	ShapeSubgrantsMinimal = "award_key,prime_recipient(uei,display_name),subgrant_recipient(uei,display_name)"

	// ShapeGsaElibraryContractsMinimal — default for ListGsaElibraryContracts and GetGsaElibraryContract.
	ShapeGsaElibraryContractsMinimal = "uuid,contract_number,schedule,recipient(display_name,uei),idv(key,award_date)"

	// ShapeItdashboardInvestmentsMinimal — default for ListItDashboard; equal to the API's default list shape.
	ShapeItdashboardInvestmentsMinimal = "uii,agency_name,bureau_name,investment_title," +
		"type_of_investment,part_of_it_portfolio,updated_time,url"

	// ShapeItdashboardInvestmentsComprehensive — default for GetItDashboard; equal to the API's default detail shape.
	ShapeItdashboardInvestmentsComprehensive = "uii,agency_code,agency_name,bureau_code,bureau_name," +
		"investment_title,type_of_investment,part_of_it_portfolio," +
		"updated_time,url"

	// ShapeSledOpportunitiesMinimal — default for ListSledOpportunities.
	// It leaves out description, which is detail-only on the API because its longest values run past 120,000 characters.
	ShapeSledOpportunitiesMinimal = "opportunity_id,solicitation_number,solicitation_type,title,state," +
		"jurisdiction,agency,status,status_reason,delisted_at,posted_date,response_deadline," +
		"source_url,has_documents,first_seen_at,last_change_seen_at"

	// ShapeSledOpportunitiesComprehensive — default for GetSledOpportunity.
	//
	// Deliberately does not name attachments(extracted_text). The document body
	// needs a Small plan and the API resolves it only for a caller who names the
	// leaf, so a default shape carrying it would make every detail fetch pay for
	// a document nobody asked to read. Ask for it explicitly:
	//
	//	opts := &GetEntityOptions{Shape: "opportunity_id,attachments(name,size_bytes,extracted_text)"}
	ShapeSledOpportunitiesComprehensive = "opportunity_id,solicitation_number,solicitation_type," +
		"solicitation_type_source,title,description,state,jurisdiction,agency," +
		"status,status_reason,delisted_at,status_computed_at,source_status,source_url," +
		"posted_date,response_deadline,response_deadline_original," +
		"bid_opening_date,bid_opening_raw,category_codes,has_documents," +
		"first_seen_at,last_seen_at,last_change_seen_at," +
		"organization(*),contact(*),meta(*),attachments(*),revisions(*)"

	// ShapeSledRevisionsMinimal names the fields of a SLED opportunity revision row.
	//
	// Deprecated: ListSledOpportunityRevisions is unshaped and sends no shape; every row carries these fields. Removed in the next major version.
	ShapeSledRevisionsMinimal = "observed_at,sequence,kind,changed_fields,source_declared"

	// ShapeSledForecastsMinimal — default for ListSledForecasts.
	ShapeSledForecastsMinimal = "forecast_id,state,agency,title,estimated_advertisement_date," +
		"estimated_advertisement_raw,procurement_category,procurement_method," +
		"contract_number,incumbent_name,source_url,estimated_value(*)"

	// ShapeSledForecastsComprehensive — default for GetSledForecast.
	ShapeSledForecastsComprehensive = "forecast_id,state,agency,title,description," +
		"estimated_advertisement_date,estimated_advertisement_raw," +
		"procurement_category,procurement_method,contract_term,contract_number," +
		"incumbent_name,mbe_dbe_goal,delivery_location,source_url,source_status," +
		"has_documents,first_seen_at,last_seen_at," +
		"organization(*),contact(*),estimated_value(*)"
)
