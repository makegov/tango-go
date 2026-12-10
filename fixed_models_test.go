package tango

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// observedTypes reads the pinned prod observations the type map derives from: per resource, per path, the JSON types and string kinds prod sent.
func observedTypes(t *testing.T) map[string]map[string]struct {
	Types      []string `json:"types"`
	StringKind any      `json:"string_kind"`
} {
	t.Helper()
	raw, err := os.ReadFile("internal/gen/models/observed-types.json")
	if err != nil {
		t.Fatal(err)
	}
	var obs struct {
		Resources map[string]map[string]struct {
			Types      []string `json:"types"`
			StringKind any      `json:"string_kind"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(raw, &obs); err != nil {
		t.Fatal(err)
	}
	return obs.Resources
}

func stringKinds(k any) []string {
	switch v := k.(type) {
	case string:
		return []string{v}
	case []any:
		var out []string
		for _, x := range v {
			out = append(out, x.(string))
		}
		return out
	}
	return nil
}

// accepts reports whether a field of type typ decodes every JSON type prod sent, in the forms unmarshalShaped reads; a list element's type reads like a pointer field's.
func accepts(typ reflect.Type, types, kinds []string) bool {
	switch typ.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface:
	default:
		typ = reflect.PointerTo(typ)
	}
	for _, jt := range types {
		ok := jt == "null"
		switch typ.Kind() {
		case reflect.Pointer:
			switch typ.Elem().Kind() {
			case reflect.String:
				ok = ok || jt == "string" || jt == "integer" || jt == "number"
			case reflect.Int:
				ok = ok || jt == "integer" || jt == "string" && !slices.ContainsFunc(kinds, func(k string) bool { return k != "digits" })
			case reflect.Float64:
				ok = ok || jt == "integer" || jt == "number" || jt == "string" && !slices.ContainsFunc(kinds, func(k string) bool { return k != "digits" && k != "decimal" })
			case reflect.Bool:
				ok = ok || jt == "boolean"
			case reflect.Struct:
				switch typ.Elem() {
				case reflect.TypeOf(Date{}):
					ok = ok || jt == "string" && !slices.ContainsFunc(kinds, func(k string) bool { return k != "date" && k != "compact_date" })
				case reflect.TypeOf(time.Time{}):
					ok = ok || jt == "string" && !slices.ContainsFunc(kinds, func(k string) bool { return k != "datetime" })
				default:
					ok = ok || jt == "object" || jt == "string" && readsBareString(typ.Elem())
				}
			}
		case reflect.Slice:
			ok = ok || jt == "array"
		case reflect.Map:
			ok = ok || jt == "object"
		case reflect.Interface:
			ok = true
		}
		if !ok {
			return false
		}
	}
	return true
}

// readsBareString reports whether a struct's decoder takes a JSON string as well as an object, as SledCategoryCode and SledRevisionText do.
func readsBareString(typ reflect.Type) bool {
	return json.Unmarshal([]byte(`"x"`), reflect.New(typ).Interface()) == nil
}

// fieldAt walks typ along an observed path ("contracts[].period_of_performance.start_date") by json names; open is true when the path ends inside a map, whose keys are data.
func fieldAt(typ reflect.Type, path string) (field reflect.Type, open, found bool) {
	segs := strings.Split(path, ".")
	for i, seg := range segs {
		name, list := strings.CutSuffix(seg, "[]")
		for typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		if typ.Kind() == reflect.Map || typ.Kind() == reflect.Interface {
			return nil, true, true
		}
		if typ.Kind() != reflect.Struct {
			return nil, false, false
		}
		idx, ok := shapedFields(typ)[name]
		if !ok {
			return nil, false, false
		}
		typ = typ.Field(idx).Type
		if list {
			if typ.Kind() != reflect.Slice {
				return nil, false, false
			}
			if i == len(segs)-1 {
				return typ.Elem(), false, true
			}
			typ = typ.Elem()
		}
	}
	return typ, false, true
}

func TestFixedSchemaModelsTypeEveryObservedPath(t *testing.T) {
	obs := observedTypes(t)
	cases := []struct {
		model    any
		resource string
	}{
		{AwardTransaction{}, "contracts_transactions"},
		{AwardTransaction{}, "idvs_transactions"},
		{BudgetAccountQuarter{}, "budget-accounts_quarters"},
		{BudgetAccountRecipient{}, "budget-accounts_recipients"},
		{EntityBudgetFlow{}, "entities_budget_flows"},
		{MetricsPeriod{}, "naics_metrics"},
		{MetricsPeriod{}, "psc_metrics"},
		{MetricsPeriod{}, "entities_metrics"},
		{SledOpportunityRevision{}, "sled-opportunities_revisions"},
	}
	for _, tc := range cases {
		typ := reflect.TypeOf(tc.model)
		t.Run(typ.Name()+"/"+tc.resource, func(t *testing.T) {
			paths := obs[tc.resource]
			if len(paths) < 4 {
				t.Fatalf("observed-types.json has %d paths for %s", len(paths), tc.resource)
			}
			for path, p := range paths {
				field, open, found := fieldAt(typ, path)
				switch {
				case !found:
					t.Errorf("%s: no typed field", path)
				case open:
				case !accepts(field, p.Types, stringKinds(p.StringKind)):
					t.Errorf("%s: %s doesn't read prod's %v", path, field, p.Types)
				}
			}
		})
	}
}

func decodeOne[T any](t *testing.T, raw string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestAwardTransactionReadsTheRouteAndTheExpand(t *testing.T) {
	route := decodeOne[AwardTransaction](t, `{"modification_number":"P00003","transaction_date":"2025-02-14","obligated":125000.5,"description":"INCREMENTAL FUNDING","action_type":{"code":"C","description":"FUNDING ONLY ACTION"}}`)
	if val(route.ModificationNumber) != "P00003" || route.TransactionDate.String() != "2025-02-14" || val(route.Obligated) != 125000.5 || route.ActionType == nil || val(route.ActionType.Code) != "C" || val(route.ActionType.Description) != "FUNDING ONLY ACTION" || route.Extra != nil {
		t.Errorf("route row = %+v", route)
	}
	expand := decodeOne[AwardTransaction](t, `{"modification_number":"0","transaction_date":"2025-01-10","obligated":2400,"action_type":"C"}`)
	if expand.ActionType == nil || val(expand.ActionType.Code) != "C" || expand.ActionType.Description != nil || expand.Extra != nil {
		t.Errorf("expand row = %+v", expand)
	}
}

func TestListContractAndIDVTransactionsReturnAwardTransactions(t *testing.T) {
	body := `{"count":1,"next":null,"previous":null,"results":[{"modification_number":"0","transaction_date":"2025-01-10","obligated":2400.0,"description":"NEW AWARD","action_type":null}]}`
	c, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	})
	contract, err := c.ListContractTransactions(context.Background(), "CONT_AWD_X", nil)
	if err != nil {
		t.Fatal(err)
	}
	idv, err := c.ListIDVTransactions(context.Background(), "CONT_IDV_X", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []*PaginatedResponse[AwardTransaction]{contract, idv} {
		if len(page.Results) != 1 || val(page.Results[0].Description) != "NEW AWARD" || page.Results[0].ActionType != nil || val(page.Results[0].Obligated) != 2400 {
			t.Errorf("results = %+v", page.Results)
		}
	}
}

func TestBudgetAccountQuarterDecodes(t *testing.T) {
	q := decodeOne[BudgetAccountQuarter](t, `{"tas":"097-2020-2021-0100","quarter":2,"period":"FY2021 Q2","obligated_quarterly":1200.5,"outlayed_quarterly":800,"obligated_cumulative":2400.75,"outlayed_cumulative":1600,"quarterly_source":"derived"}`)
	if val(q.TAS) != "097-2020-2021-0100" || val(q.Quarter) != 2 || val(q.Period) != "FY2021 Q2" || val(q.ObligatedQuarterly) != 1200.5 || val(q.OutlayedCumulative) != 1600 || val(q.QuarterlySource) != "derived" || q.Extra != nil {
		t.Errorf("quarter = %+v", q)
	}
}

const budgetFlowContracts = `"contracts":[{"key":"CONT_AWD_W91CRB25C0012_9700_-NONE-_-NONE-","piid":"W91CRB25C0012","award_date":"2025-03-14","naics_code":541512,"psc_code":"D302","obligated":125000.5,"period_of_performance":{"start_date":"2025-03-14","current_end_date":"2026-03-13","ultimate_completion_date":"2029-03-13"}}],"contracts_truncated":true,"piids":["W91CRB25C0012","W91CRB25C0013"]`

const budgetFlowOffice = `"funding_organization_id":"7c1f9e3a-0f0b-5a54-9a7d-1f2e3d4c5b6a","funding_office":{"organization_id":"7c1f9e3a-0f0b-5a54-9a7d-1f2e3d4c5b6a","office_code":"W91CRB","office_name":"W6QK ACC-APG","agency_code":"2100","agency_name":"Department of the Army","department_code":"097","department_name":"Department of Defense"}`

func checkBudgetFlowContracts(t *testing.T, contracts []BudgetFlowContract, truncated *bool, piids []string) {
	t.Helper()
	if len(contracts) != 1 || len(piids) != 2 || !val(truncated) {
		t.Fatalf("contracts = %+v, truncated = %v, piids = %v", contracts, truncated, piids)
	}
	k := contracts[0]
	if val(k.Key) != "CONT_AWD_W91CRB25C0012_9700_-NONE-_-NONE-" || val(k.NAICSCode) != "541512" || val(k.PIID) != "W91CRB25C0012" || k.AwardDate.String() != "2025-03-14" ||
		val(k.PSCCode) != "D302" || val(k.Obligated) != 125000.5 || k.PeriodOfPerformance == nil || k.PeriodOfPerformance.UltimateCompletionDate.String() != "2029-03-13" || k.Extra != nil {
		t.Errorf("contract = %+v", k)
	}
}

func TestBudgetFlowContractTypesOnlyWhatTheRoutesSend(t *testing.T) {
	obs := observedTypes(t)
	typ := reflect.TypeOf(BudgetFlowContract{})
	fields := shapedFields(typ)
	if len(fields) < 7 {
		t.Fatalf("BudgetFlowContract has %d typed fields", len(fields))
	}
	for _, resource := range []string{"budget-accounts_recipients", "entities_budget_flows"} {
		for name := range fields {
			if _, ok := obs[resource]["contracts[]."+name]; !ok {
				t.Errorf("%s: BudgetFlowContract types %s, which the route doesn't send", resource, name)
			}
		}
	}
}

func TestBudgetAccountRecipientDecodes(t *testing.T) {
	r := decodeOne[BudgetAccountRecipient](t, `{"recipient_id":"ZQGGHJH74DW7","recipient":{"uei":"ZQGGHJH74DW7","legal_business_name":"EXAMPLE SYSTEMS LLC","dba_name":null},`+budgetFlowOffice+`,"contract_obligated":125000.5,"contract_outlayed":90000,"n_contracts":2,`+budgetFlowContracts+`}`)
	if val(r.RecipientID) != "ZQGGHJH74DW7" || r.Recipient == nil || val(r.Recipient.LegalBusinessName) != "EXAMPLE SYSTEMS LLC" || r.FundingOffice == nil || val(r.FundingOffice.DepartmentCode) != "097" || val(r.NContracts) != 2 || r.Extra != nil {
		t.Errorf("recipient row = %+v", r)
	}
	checkBudgetFlowContracts(t, r.Contracts, r.ContractsTruncated, r.PIIDs)
}

func TestEntityBudgetFlowDecodes(t *testing.T) {
	f := decodeOne[EntityBudgetFlow](t, `{"federal_account_symbol":"097-0100","fiscal_year":2025,"account":{"account_title":"Operation and Maintenance, Army","agency_code":"021","agency_name":"Department of the Army","bureau_name":"Department of the Army","bea_category":"Discretionary","enacted_ba":1500000000,"obligated_total":1250000000.5,"contract_share_of_obligated_capped":0.42},`+budgetFlowOffice+`,"contract_obligated":125000.5,"contract_outlayed":90000,"n_contracts":2,`+budgetFlowContracts+`}`)
	if val(f.FederalAccountSymbol) != "097-0100" || val(f.FiscalYear) != 2025 || f.Account == nil || val(f.Account.AgencyCode) != "021" || val(f.Account.ContractShareOfObligatedCapped) != 0.42 || f.Extra != nil || f.Account.Extra != nil {
		t.Errorf("flow = %+v", f)
	}
	checkBudgetFlowContracts(t, f.Contracts, f.ContractsTruncated, f.PIIDs)
}

func TestMetricsResponseDecodesEachOwner(t *testing.T) {
	naics := decodeOne[MetricsResponse](t, `{"count":1,"naics_code":{"code":541512,"description":"Computer Systems Design Services"},"description":"Aggregated award totals for NAICS code 541512 over the past 12 months, grouped by agency with quarter granularity","warning":"Rolling averages are not supported when grouping by fields. Skipping rolling averages.","results":[{"year":2025,"quarter":2,"agency":"ARMY","awards_obligated":1250000.5,"awards_count":12}]}`)
	if naics.NAICSCode == nil || val(naics.NAICSCode.Code) != "541512" || val(naics.Count) != 1 || naics.Warning == nil || len(naics.Results) != 1 || naics.Extra != nil {
		t.Fatalf("naics metrics = %+v", naics)
	}
	if p := naics.Results[0]; val(p.Quarter) != 2 || val(p.Agency) != "ARMY" || p.Month != nil || val(p.AwardsCount) != 12 || p.Extra != nil {
		t.Errorf("naics period = %+v", p)
	}
	entity := decodeOne[MetricsResponse](t, `{"count":1,"recipient":{"uei":"ZQGGHJH74DW7","display_name":"EXAMPLE SYSTEMS LLC","legal_business_name":"EXAMPLE SYSTEMS LLC","cage_code":"1ZWK7","cage":"1ZWK7"},"description":"Aggregated award totals","results":[{"year":2025,"month":11,"department":97,"awards_obligated":40000000.0,"subawards_obligated":0.0,"awards_count":2,"subawards_count":0,"rolling_avg":20000000.0}]}`)
	if entity.Recipient == nil || val(entity.Recipient.CAGECode) != "1ZWK7" || len(entity.Results) != 1 || entity.Extra != nil {
		t.Fatalf("entity metrics = %+v", entity)
	}
	if p := entity.Results[0]; val(p.Department) != "97" || val(p.SubawardsCount) != 0 || val(p.RollingAvg) != 20000000 || p.Extra != nil {
		t.Errorf("entity period = %+v", p)
	}
}

func TestGetVersionDecodes(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"version":"5.20.0","date":"Fri, 27 Nov 2026 16:02:34 GMT"}`))
	})
	v, err := c.GetVersion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if val(v.Version) != "5.20.0" || val(v.Date) != "Fri, 27 Nov 2026 16:02:34 GMT" || v.Extra != nil {
		t.Errorf("version = %+v", v)
	}
}

func TestSledOpportunityRevisionReadsANaiveObservedAtAsUTC(t *testing.T) {
	r := decodeOne[SledOpportunityRevision](t, `{"observed_at":"2026-10-16T14:11:17","sequence":3,"kind":"title_change","changed_fields":["title"],"changes":{"title":{"from":"Roof Repair","to":"Roof Replacement"}},"source_declared":false}`)
	if !val(r.ObservedAt).Equal(time.Date(2026, 10, 16, 14, 11, 17, 0, time.UTC)) || val(r.Sequence) != 3 || len(r.ChangedFields) != 1 || r.Changes == nil || r.Changes.Title == nil || val(r.SourceDeclared) || r.Extra != nil {
		t.Errorf("revision = %+v", r)
	}
}

func TestSledRevisionChangesReadEachFieldsForm(t *testing.T) {
	r := decodeOne[SledOpportunityRevision](t, `{"changes":{
		"title":{"from":"Roof Repair","to":"Roof Replacement"},
		"description":{"from":"Replace the roof.","to":{"truncated":"Furnish and install","length":1089}},
		"contact_name":{"from":null,"to":"Pat Lee"},
		"agency":{"from":"Parks","to":"Parks and Recreation"},
		"due_date":{"from":"2026-09-16T22:00:00+00:00","to":"2026-09-23T22:00:00Z"},
		"posted_date":{"from":"2026-09-01T00:00:00+00:00","to":"2026-09-02T00:00:00+00:00"},
		"category_codes":{"from":["91536"],"to":["91536","92045"]},
		"files":{"added":["addendum-1.pdf"],"removed":[],"replaced":["pricing.xlsx"]}}}`)
	c := r.Changes
	if c == nil || r.Extra != nil || c.Extra != nil {
		t.Fatalf("changes = %+v, revision Extra = %v", c, r.Extra)
	}
	if c.Title == nil || val(c.Title.From) != "Roof Repair" || val(c.Title.To) != "Roof Replacement" || c.Title.Extra != nil {
		t.Errorf("title = %+v", c.Title)
	}
	if d := c.Description; d == nil || val(d.From.Text) != "Replace the roof." || d.From.Length != nil || val(d.To.Text) != "Furnish and install" || val(d.To.Length) != 1089 || d.Extra != nil || d.To.Extra != nil {
		t.Errorf("description = %+v", c.Description)
	}
	if c.ContactName == nil || c.ContactName.From != nil || val(c.ContactName.To) != "Pat Lee" || c.Agency == nil || val(c.Agency.To) != "Parks and Recreation" || c.SourceStatus != nil {
		t.Errorf("contact_name = %+v, agency = %+v, source_status = %+v", c.ContactName, c.Agency, c.SourceStatus)
	}
	if c.DueDate == nil || !val(c.DueDate.From).Equal(time.Date(2026, 9, 16, 22, 0, 0, 0, time.UTC)) || !val(c.DueDate.To).Equal(time.Date(2026, 9, 23, 22, 0, 0, 0, time.UTC)) || c.DueDate.Extra != nil || c.PostedDate == nil {
		t.Errorf("due_date = %+v", c.DueDate)
	}
	if c.CategoryCodes == nil || !slices.Equal(c.CategoryCodes.From, []string{"91536"}) || !slices.Equal(c.CategoryCodes.To, []string{"91536", "92045"}) {
		t.Errorf("category_codes = %+v", c.CategoryCodes)
	}
	if c.Files == nil || !slices.Equal(c.Files.Added, []string{"addendum-1.pdf"}) || c.Files.Removed == nil || len(c.Files.Removed) != 0 || !slices.Equal(c.Files.Replaced, []string{"pricing.xlsx"}) {
		t.Errorf("files = %+v", c.Files)
	}
	back, err := json.Marshal(c.Description)
	if err != nil || string(back) != `{"from":"Replace the roof.","to":{"length":1089,"truncated":"Furnish and install"}}` {
		t.Errorf("description re-encodes as %s (%v), want the forms the API sent", back, err)
	}
}

func TestSledRevisionChangesTypeEveryObservedPath(t *testing.T) {
	obs := observedTypes(t)
	typ := reflect.TypeOf(SledOpportunityRevision{})
	checked := 0
	for resource, prefix := range map[string]string{"sled/opportunities": "revisions[].", "sled-opportunities_revisions": ""} {
		for path, p := range obs[resource] {
			rest, ok := strings.CutPrefix(path, prefix)
			if !ok || !strings.HasPrefix(rest, "changes.") {
				continue
			}
			checked++
			field, open, found := fieldAt(typ, rest)
			switch {
			case !found || open:
				t.Errorf("%s %s: no typed field", resource, path)
			case !accepts(field, p.Types, stringKinds(p.StringKind)):
				t.Errorf("%s %s: %s doesn't read prod's %v", resource, path, field, p.Types)
			}
		}
	}
	if checked < 40 {
		t.Fatalf("checked %d observed changes paths, want at least 40", checked)
	}
}

func TestBudgetPagesCarryThePageLevelKeys(t *testing.T) {
	body := map[string]string{
		"/api/budget/accounts/1/quarters/":         `{"count":1,"next":null,"previous":null,"results":[{"tas":"075-2026-2026-0512","quarter":1}],"federal_account_symbol":"075-0512","fiscal_year":2026}`,
		"/api/budget/accounts/1/recipients/":       `{"count":1,"next":null,"previous":null,"results":[{"recipient_id":"ZQGGHJH74DW7","n_contracts":2}],"federal_account_symbol":"075-0512","fiscal_year":2026}`,
		"/api/entities/ZQGGHJH74DW7/budget-flows/": `{"count":1,"next":null,"previous":null,"results":[{"federal_account_symbol":"075-0512","fiscal_year":2026}],"uei":"ZQGGHJH74DW7","fiscal_year":null}`,
	}
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body[r.URL.Path]))
	})
	quarters, err := c.GetBudgetAccountQuarters(context.Background(), "1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if val(quarters.FederalAccountSymbol) != "075-0512" || val(quarters.FiscalYear) != 2026 || len(quarters.Results) != 1 || val(quarters.Results[0].Quarter) != 1 || quarters.Count != 1 {
		t.Errorf("quarters page = %+v", quarters)
	}
	recipients, err := c.GetBudgetAccountRecipients(context.Background(), "1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if val(recipients.FederalAccountSymbol) != "075-0512" || val(recipients.FiscalYear) != 2026 || len(recipients.Results) != 1 || val(recipients.Results[0].NContracts) != 2 {
		t.Errorf("recipients page = %+v", recipients)
	}
	flows, err := c.GetEntityBudgetFlows(context.Background(), "ZQGGHJH74DW7", nil)
	if err != nil {
		t.Fatal(err)
	}
	if val(flows.UEI) != "ZQGGHJH74DW7" || flows.FiscalYear != nil || len(flows.Results) != 1 || val(flows.Results[0].FiscalYear) != 2026 {
		t.Errorf("flows page = %+v", flows)
	}
	var rows int
	for row, err := range c.IterateBudgetAccountQuarters(context.Background(), "1", nil).Seq() {
		if err != nil {
			t.Fatal(err)
		}
		rows += val(row.Quarter)
	}
	if rows != 1 {
		t.Errorf("iterated quarters summed to %d", rows)
	}
}

func TestListIDVsDecodesChildAwardTransactionSnapshots(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"count":1,"next":null,"previous":null,"cursor":null,"previous_cursor":null,"results":[{"key":"CONT_IDV_W91CRB20D0001_9700","awards":[{"key":"CONT_AWD_W91CRB25F0012_9700_W91CRB20D0001_9700","transactions":[{
			"status":"F","closed_by":null,"obligated":125000.5,"created_by":"buyer.one@example.gov","action_type":"C","approved_by":"approver.two@example.gov",
			"closed_date":"2025-09-30","description":"INCREMENTAL FUNDING","created_date":"20250314","approval_date":"2025-03-15","closed_status":"N",
			"last_modified_by":"buyer.one@example.gov","transaction_date":"2025-03-14","last_date_to_order":null,"last_modified_date":"2025-03-15T10:20:30",
			"transaction_number":"0","modification_number":"P00003","undefinitized_action":"X","current_completion_date":"2026-03-13",
			"non_governmental_dollars":null,"ultimate_completion_date":"2029-03-13","base_and_all_options_value":250000,"domestic_or_foreign_entity":null,
			"total_estimated_order_value":null,"purchase_card_as_payment_method":"N","base_and_exercised_options_value":125000.5,
			"contingency_humanitarian_or_peacekeeping_operation":"X"}]}]}]}`))
	})
	page, err := c.ListIDVs(context.Background(), &ListIDVsOptions{ListOptions: ListOptions{Shape: "key,awards(key,transactions)"}})
	if err != nil {
		t.Fatal(err)
	}
	assertQueryContains(t, capturedURL, map[string]string{"shape": "key,awards(key,transactions)"}, nil)
	if len(page.Results) != 1 || len(page.Results[0].Awards) != 1 || len(page.Results[0].Awards[0].Transactions) != 1 {
		t.Fatalf("results = %+v", page.Results)
	}
	idv, award := page.Results[0], page.Results[0].Awards[0]
	tx := award.Transactions[0]
	if idv.Extra != nil || award.Extra != nil || tx.Extra != nil {
		t.Fatalf("Extra: idv %v, award %v, transaction %v", idv.Extra, award.Extra, tx.Extra)
	}
	if val(tx.Status) != "F" || tx.ClosedBy != nil || val(tx.Obligated) != 125000.5 || val(tx.CreatedBy) != "buyer.one@example.gov" ||
		tx.ActionType == nil || val(tx.ActionType.Code) != "C" || tx.CreatedDate.String() != "2025-03-14" || tx.ClosedDate.String() != "2025-09-30" ||
		tx.ClosedStatus == nil || val(tx.ClosedStatus) || !val(tx.LastModifiedDate).Equal(time.Date(2025, 3, 15, 10, 20, 30, 0, time.UTC)) || val(tx.TransactionNumber) != "0" ||
		tx.UndefinitizedAction == nil || val(tx.UndefinitizedAction.Code) != "X" || tx.UndefinitizedAction.Description != nil || tx.UltimateCompletionDate.String() != "2029-03-13" || val(tx.BaseAndAllOptionsValue) != 250000 ||
		tx.PurchaseCardAsPaymentMethod == nil || val(tx.PurchaseCardAsPaymentMethod) || tx.ContingencyHumanitarianOrPeacekeepingOperation == nil || val(tx.ContingencyHumanitarianOrPeacekeepingOperation.Code) != "X" {
		t.Errorf("transaction = %+v", tx)
	}
}
