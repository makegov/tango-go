package tango

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// shapedModelRows reads the generated fixture: per model, the row as the API may send it ("sent") and as the model re-encodes it ("decoded"), every field and expand of the prod shape contract filled.
func shapedModelRows(t *testing.T) map[string]map[string]map[string]any {
	t.Helper()
	raw, err := os.ReadFile("testdata/shaped_models.json")
	if err != nil {
		t.Fatalf("read fixtures: %v", err)
	}
	var fx map[string]map[string]map[string]any
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatalf("parse fixtures: %v", err)
	}
	return fx
}

// shapedModelFixtures holds one decoded row per model.
func shapedModelFixtures(t *testing.T) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for model, rows := range shapedModelRows(t) {
		out[model] = rows["decoded"]
	}
	return out
}

var shapedModels = map[string]func() any{
	"AgencyRecord":                  func() any { return &AgencyRecord{} },
	"AssistanceAwardRecord":         func() any { return &AssistanceAwardRecord{} },
	"AssistanceListingRecord":       func() any { return &AssistanceListingRecord{} },
	"AwardAnnouncementRecord":       func() any { return &AwardAnnouncementRecord{} },
	"BudgetAccountRecord":           func() any { return &BudgetAccountRecord{} },
	"BusinessTypeRecord":            func() any { return &BusinessTypeRecord{} },
	"ContractAppealRecord":          func() any { return &ContractAppealRecord{} },
	"ContractRecord":                func() any { return &ContractRecord{} },
	"DepartmentRecord":              func() any { return &DepartmentRecord{} },
	"DibbsAwardRecord":              func() any { return &DibbsAwardRecord{} },
	"DibbsRfpRecord":                func() any { return &DibbsRfpRecord{} },
	"DibbsRfqRecord":                func() any { return &DibbsRfqRecord{} },
	"EbuyRequestRecord":             func() any { return &EbuyRequestRecord{} },
	"EntityRecord":                  func() any { return &EntityRecord{} },
	"ExclusionRecord":               func() any { return &ExclusionRecord{} },
	"FederalRegisterDocumentRecord": func() any { return &FederalRegisterDocumentRecord{} },
	"ForecastRecord":                func() any { return &ForecastRecord{} },
	"GrantRecord":                   func() any { return &GrantRecord{} },
	"GsaElibraryContractRecord":     func() any { return &GsaElibraryContractRecord{} },
	"IDVRecord":                     func() any { return &IDVRecord{} },
	"ItDashboardInvestmentRecord":   func() any { return &ItDashboardInvestmentRecord{} },
	"LcatRecord":                    func() any { return &LcatRecord{} },
	"MasSinRecord":                  func() any { return &MasSinRecord{} },
	"NAICSRecord":                   func() any { return &NAICSRecord{} },
	"NoticeRecord":                  func() any { return &NoticeRecord{} },
	"OTARecord":                     func() any { return &OTARecord{} },
	"OTIDVRecord":                   func() any { return &OTIDVRecord{} },
	"OfficeRecord":                  func() any { return &OfficeRecord{} },
	"OpportunityRecord":             func() any { return &OpportunityRecord{} },
	"OrganizationRecord":            func() any { return &OrganizationRecord{} },
	"PSCRecord":                     func() any { return &PSCRecord{} },
	"ProtestRecord":                 func() any { return &ProtestRecord{} },
	"SbirSolicitationRecord":        func() any { return &SbirSolicitationRecord{} },
	"SbirTopicRecord":               func() any { return &SbirTopicRecord{} },
	"SledForecastRecord":            func() any { return &SledForecastRecord{} },
	"SledOpportunityRecord":         func() any { return &SledOpportunityRecord{} },
	"SubawardRecord":                func() any { return &SubawardRecord{} },
	"SubgrantRecord":                func() any { return &SubgrantRecord{} },
	"VehicleAwardeeRecord":          func() any { return &VehicleAwardeeRecord{} },
	"VehicleRecord":                 func() any { return &VehicleRecord{} },
}

// Models without an SDK default shape use their top-level scalars (shape "").
var shapedModelDefaults = []struct {
	model string
	shape string
}{
	{"AgencyRecord", ""},
	{"AssistanceAwardRecord", ShapeAssistanceAwardsMinimal},
	{"AssistanceListingRecord", ""},
	{"AwardAnnouncementRecord", ShapeAwardAnnouncementsMinimal},
	{"AwardAnnouncementRecord", ShapeAwardAnnouncementsComprehensive},
	{"BudgetAccountRecord", ShapeBudgetAccountsMinimal},
	{"BusinessTypeRecord", ""},
	{"ContractAppealRecord", ShapeContractAppealsMinimal},
	{"ContractAppealRecord", ShapeContractAppealsComprehensive},
	{"ContractRecord", ShapeContractsMinimal},
	{"ContractRecord", ShapeVehicleOrdersMinimal},
	{"DepartmentRecord", ""},
	{"DibbsAwardRecord", ShapeDibbsAwardsMinimal},
	{"DibbsRfpRecord", ShapeDibbsRfpsMinimal},
	{"DibbsRfqRecord", ShapeDibbsRfqsMinimal},
	{"EbuyRequestRecord", ShapeEbuyRequestsMinimal},
	{"EbuyRequestRecord", ShapeEbuyRequestsComprehensive},
	{"EntityRecord", ShapeEntitiesMinimal},
	{"EntityRecord", ShapeEntitiesComprehensive},
	{"ExclusionRecord", ShapeExclusionsMinimal},
	{"FederalRegisterDocumentRecord", ShapeFederalRegisterMinimal},
	{"FederalRegisterDocumentRecord", ShapeFederalRegisterComprehensive},
	{"ForecastRecord", ShapeForecastsMinimal},
	{"GrantRecord", ShapeGrantsMinimal},
	{"GsaElibraryContractRecord", ShapeGsaElibraryContractsMinimal},
	{"IDVRecord", ShapeIDVsMinimal},
	{"IDVRecord", ShapeIDVsComprehensive},
	{"ItDashboardInvestmentRecord", ShapeItdashboardInvestmentsMinimal},
	{"ItDashboardInvestmentRecord", ShapeItdashboardInvestmentsComprehensive},
	{"LcatRecord", ""},
	{"MasSinRecord", ""},
	{"NAICSRecord", ""},
	{"NoticeRecord", ShapeNoticesMinimal},
	{"OTARecord", ShapeOTAsMinimal},
	{"OTIDVRecord", ShapeOTIDVsMinimal},
	{"OfficeRecord", ""},
	{"OpportunityRecord", ShapeOpportunitiesMinimal},
	{"OrganizationRecord", ShapeOrganizationsMinimal},
	{"PSCRecord", ""},
	{"ProtestRecord", ShapeProtestsMinimal},
	{"SbirSolicitationRecord", ShapeSbirSolicitationsMinimal},
	{"SbirTopicRecord", ShapeSbirTopicsMinimal},
	{"SledForecastRecord", ShapeSledForecastsMinimal},
	{"SledForecastRecord", ShapeSledForecastsComprehensive},
	{"SledOpportunityRecord", ShapeSledOpportunitiesMinimal},
	{"SledOpportunityRecord", ShapeSledOpportunitiesComprehensive},
	{"SubawardRecord", ShapeSubawardsMinimal},
	{"SubgrantRecord", ShapeSubgrantsMinimal},
	{"VehicleAwardeeRecord", ShapeVehicleAwardeesMinimal},
	{"VehicleRecord", ShapeVehiclesMinimal},
	{"VehicleRecord", ShapeVehiclesComprehensive},
}

type shapeNode map[string]shapeNode

// parseShape reads a shape string such as "key,recipient(uei,display_name),office(*)"; a nil child means the leaf, and a child holding only "*" means everything under it.
func parseShape(t *testing.T, s string) shapeNode {
	t.Helper()
	node, rest := parseShapeList(s)
	if rest != "" {
		t.Fatalf("shape %q: unparsed tail %q", s, rest)
	}
	return node
}

func parseShapeList(s string) (shapeNode, string) {
	node := shapeNode{}
	for s != "" && s[0] != ')' {
		end := strings.IndexAny(s, ",()")
		if end < 0 {
			end = len(s)
		}
		name := strings.TrimSpace(s[:end])
		s = s[end:]
		var child shapeNode
		if strings.HasPrefix(s, "(") {
			child, s = parseShapeList(s[1:])
			s = strings.TrimPrefix(s, ")")
		}
		node[name] = child
		s = strings.TrimPrefix(s, ",")
	}
	return node, s
}

// pruneToShape keeps the parts of row the shape names and reports each name the row lacks.
func pruneToShape(row map[string]any, shape shapeNode, path string, missing *[]string) map[string]any {
	out := map[string]any{}
	for name, child := range shape {
		v, ok := row[name]
		if !ok {
			*missing = append(*missing, path+name)
			continue
		}
		if _, all := child["*"]; child == nil || all {
			out[name] = v
			continue
		}
		switch x := v.(type) {
		case map[string]any:
			out[name] = pruneToShape(x, child, path+name+".", missing)
		case []any:
			var items []any
			for _, el := range x {
				if m, ok := el.(map[string]any); ok {
					items = append(items, pruneToShape(m, child, path+name+".", missing))
				}
			}
			out[name] = items
		default:
			out[name] = v
		}
	}
	return out
}

func topLevelScalars(row map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range row {
		switch v.(type) {
		case map[string]any, []any:
		default:
			out[k] = v
		}
	}
	return out
}

// roundTrip decodes row into a fresh model and re-encodes it.
func roundTrip(t *testing.T, model string, row map[string]any) (any, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(row)
	if err != nil {
		t.Fatalf("%s: marshal row: %v", model, err)
	}
	rec := shapedModels[model]()
	if err := json.Unmarshal(raw, rec); err != nil {
		t.Fatalf("%s: decode: %v", model, err)
	}
	back, err := json.Marshal(rec)
	if err != nil {
		t.Fatalf("%s: re-encode: %v", model, err)
	}
	var got map[string]any
	if err := json.Unmarshal(back, &got); err != nil {
		t.Fatalf("%s: parse re-encoded: %v", model, err)
	}
	return rec, got
}

func extraOfModel(rec any) map[string]any {
	return reflect.ValueOf(rec).Elem().FieldByName("Extra").Interface().(map[string]any)
}

func TestShapedModelFixturesCoverEveryModel(t *testing.T) {
	fx := shapedModelFixtures(t)
	if len(shapedModels) != 40 || len(fx) != len(shapedModels) {
		t.Fatalf("want 40 models with a fixture each, got %d models and %d fixtures", len(shapedModels), len(fx))
	}
	for name := range shapedModels {
		if _, ok := fx[name]; !ok {
			t.Errorf("no fixture for %s", name)
		}
	}
}

func TestShapedModelsDecodeEveryContractField(t *testing.T) {
	for model, rows := range shapedModelRows(t) {
		for _, form := range []string{"sent", "decoded"} {
			t.Run(model+"/"+form, func(t *testing.T) {
				rec, got := roundTrip(t, model, rows[form])
				if !reflect.DeepEqual(got, rows["decoded"]) {
					t.Errorf("fields lost or misread in decode; Extra = %v\n got %v\nwant %v", extraOfModel(rec), got, rows["decoded"])
				}
				if extra := extraOfModel(rec); extra != nil {
					t.Errorf("Extra: want nil for a contract-only row, got %v", extra)
				}
			})
		}
	}
}

func TestShapedModelsDecodeDefaultShapeRows(t *testing.T) {
	fx := shapedModelFixtures(t)
	for _, tc := range shapedModelDefaults {
		t.Run(tc.model+"/"+tc.shape, func(t *testing.T) {
			full, ok := fx[tc.model]
			if !ok {
				t.Fatalf("no fixture for %s", tc.model)
			}
			row := topLevelScalars(full)
			if tc.shape != "" {
				var missing []string
				row = pruneToShape(full, parseShape(t, tc.shape), "", &missing)
				if len(missing) > 0 {
					t.Fatalf("the shape names fields the model doesn't type: %v", missing)
				}
			}
			rec, got := roundTrip(t, tc.model, row)
			if !reflect.DeepEqual(got, row) || extraOfModel(rec) != nil {
				t.Errorf("default-shape row lost fields; Extra = %v", extraOfModel(rec))
			}
		})
	}
}

func TestShapedModelsKeepUnknownKeysInExtra(t *testing.T) {
	fx := shapedModelFixtures(t)
	for model, full := range fx {
		t.Run(model, func(t *testing.T) {
			row := topLevelScalars(full)
			row["not_in_the_contract"] = map[string]any{"nested": true}
			row["recipient.display_name"] = "flat key"
			rec, got := roundTrip(t, model, row)
			extra := extraOfModel(rec)
			if !reflect.DeepEqual(extra["not_in_the_contract"], map[string]any{"nested": true}) || extra["recipient.display_name"] != "flat key" || len(extra) != 2 {
				t.Errorf("Extra = %v", extra)
			}
			if !reflect.DeepEqual(got, row) {
				t.Errorf("re-encoded row: got %v, want %v", got, row)
			}
		})
	}
}

func TestUnmarshalShapedMovesMistypedValuesToExtra(t *testing.T) {
	var rec ContractRecord
	raw := `{"key":"CONT_AWD_1","fiscal_year":"FY2024","recipient":["not","an","object"],"awarding_office":{"office_code":"W91","department_code":{"code":"097"}}}`
	if err := json.Unmarshal([]byte(raw), &rec); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if val(rec.Key) != "CONT_AWD_1" || rec.FiscalYear != nil || rec.Recipient != nil {
		t.Errorf("typed fields: key=%v fiscal_year=%v recipient=%v", rec.Key, rec.FiscalYear, rec.Recipient)
	}
	if rec.Extra["fiscal_year"] != "FY2024" || rec.Extra["recipient"] == nil {
		t.Errorf("Extra = %v", rec.Extra)
	}
	if rec.AwardingOffice == nil || val(rec.AwardingOffice.OfficeCode) != "W91" || !reflect.DeepEqual(rec.AwardingOffice.Extra["department_code"], map[string]any{"code": "097"}) {
		t.Errorf("awarding_office = %+v", rec.AwardingOffice)
	}
}

// saltRow adds an unknown key to every object in v and mistypes one scalar in each, returning the key it mistyped in v itself.
// A mistyped value is one no field reads in any form: text where a number belongs, a list where text belongs.
func saltRow(v any) string {
	switch x := v.(type) {
	case map[string]any:
		mistyped := ""
		for _, k := range slices.Sorted(maps.Keys(x)) {
			saltRow(x[k])
			if mistyped != "" {
				continue
			}
			switch val := x[k].(type) {
			case float64:
				x[k], mistyped = "not a number", k
			case string:
				if val != "any" {
					x[k], mistyped = []any{val}, k
				}
			}
		}
		x["zz_unknown"] = map[string]any{"nested": []any{"kept"}}
		return mistyped
	case []any:
		for _, e := range x {
			saltRow(e)
		}
	}
	return ""
}

func TestShapedModelsRoundTripExtraAndMistypedKeys(t *testing.T) {
	fx := shapedModelFixtures(t)
	for model, row := range fx {
		t.Run(model, func(t *testing.T) {
			mistyped := saltRow(row)
			row["recipient.display_name"] = "flat key"
			rec, got := roundTrip(t, model, row)
			extra := extraOfModel(rec)
			if mistyped == "" || !reflect.DeepEqual(extra[mistyped], row[mistyped]) || extra["zz_unknown"] == nil || extra["recipient.display_name"] != "flat key" {
				t.Fatalf("mistyped %q; Extra = %v", mistyped, extra)
			}
			if !reflect.DeepEqual(got, row) {
				t.Errorf("re-encoded row: got %v, want %v", got, row)
			}
		})
	}
}

func TestMarshalShapedTypedFieldWinsOverExtra(t *testing.T) {
	rec := ContractRecord{
		Key:            strPtr("typed"),
		AwardingOffice: &AwardOffice{OfficeCode: strPtr("W91"), Extra: map[string]any{"office_code": "extra", "department_code": float64(97)}},
		Extra:          map[string]any{"key": "extra", "recipient.display_name": "flat key"},
	}
	got, err := json.Marshal(rec)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"awarding_office":{"department_code":97,"office_code":"W91"},"key":"typed","recipient.display_name":"flat key"}`
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestShapedModelsRejectNonObjectTopLevel(t *testing.T) {
	var rec ContractRecord
	if err := json.Unmarshal([]byte(`["CONT_AWD_1"]`), &rec); err == nil {
		t.Error("want an error decoding an array as a record")
	}
}

func TestBareChoiceLeavesDecodeIntoTheirExpand(t *testing.T) {
	var contract ContractRecord
	if err := json.Unmarshal([]byte(`{"set_aside":"SBA","award_type":{"code":"D","description":"Definitive Contract"}}`), &contract); err != nil {
		t.Fatalf("decode contract: %v", err)
	}
	if contract.SetAside == nil || val(contract.SetAside.Code) != "SBA" || contract.SetAside.Description != nil {
		t.Errorf("set_aside = %+v", contract.SetAside)
	}
	if val(contract.AwardType.Code) != "D" || val(contract.AwardType.Description) != "Definitive Contract" {
		t.Errorf("award_type = %+v", contract.AwardType)
	}

	var idv IDVRecord
	if err := json.Unmarshal([]byte(`{"cost_or_pricing_data":"N","who_can_use":"ONLY MY AGENCY","idv_type":{"code":"B","description":"IDC"}}`), &idv); err != nil {
		t.Fatalf("decode idv: %v", err)
	}
	if idv.CostOrPricingData == nil || val(idv.CostOrPricingData.Code) != "N" || idv.WhoCanUse == nil || val(idv.WhoCanUse.Code) != "ONLY MY AGENCY" || val(idv.IDVType.Description) != "IDC" || idv.Extra != nil {
		t.Errorf("idv choice codes = %+v %+v %+v", idv.CostOrPricingData, idv.WhoCanUse, idv.IDVType)
	}

	var opp OpportunityRecord
	if err := json.Unmarshal([]byte(`{"set_aside":"Total Small Business Set-Aside (FAR 19.5)"}`), &opp); err != nil {
		t.Fatalf("decode opportunity: %v", err)
	}
	if opp.SetAside == nil || val(opp.SetAside.Description) != "Total Small Business Set-Aside (FAR 19.5)" || opp.SetAside.Code != nil {
		t.Errorf("opportunity set_aside = %+v", opp.SetAside)
	}
}

func TestMarshalShapedKeepsEmptyListsAndMaps(t *testing.T) {
	var rec BudgetAccountRecord
	if err := json.Unmarshal([]byte(`{"federal_account_symbol":"012-4391","source_anomalies":[]}`), &rec); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"federal_account_symbol":"012-4391","source_anomalies":[]}` {
		t.Errorf("re-encoded %s, want source_anomalies kept as [] and absent fields left out", got)
	}
	got, err = json.Marshal(GrantRecord{Forecast: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"forecast":{}}` {
		t.Errorf("re-encoded %s, want the empty map kept and the nil one left out", got)
	}
}

// typeCovers reports every key of row, at any depth, that typ has no json field for.
func typeCovers(typ reflect.Type, row map[string]any, path string) []string {
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct {
		return nil
	}
	fields := shapedFields(typ)
	var missing []string
	for _, key := range slices.Sorted(maps.Keys(row)) {
		i, ok := fields[key]
		if !ok {
			missing = append(missing, path+key)
			continue
		}
		switch v := row[key].(type) {
		case map[string]any:
			missing = append(missing, typeCovers(typ.Field(i).Type, v, path+key+".")...)
		case []any:
			for _, el := range v {
				if m, ok := el.(map[string]any); ok {
					missing = append(missing, typeCovers(typ.Field(i).Type, m, path+key+".")...)
				}
			}
		}
	}
	return missing
}

func TestShapedModelsTypeEveryContractKeyAtEveryDepth(t *testing.T) {
	for model, row := range shapedModelFixtures(t) {
		t.Run(model, func(t *testing.T) {
			if missing := typeCovers(reflect.TypeOf(shapedModels[model]()), row, ""); len(missing) > 0 {
				t.Errorf("contract keys with no typed field: %v", missing)
			}
		})
	}
}

// nonNullableFields reports every json field reachable from typ, at any depth, that can't be nil.
func nonNullableFields(typ reflect.Type, path string, seen map[reflect.Type]bool) []string {
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct || seen[typ] {
		return nil
	}
	seen[typ] = true
	var bad []string
	for name, i := range shapedFields(typ) {
		f := typ.Field(i).Type
		switch f.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface:
			bad = append(bad, nonNullableFields(f, path+name+".", seen)...)
		default:
			bad = append(bad, path+typ.Name()+"."+name)
		}
	}
	return bad
}

func TestShapedModelFieldsStayNilWhenAbsent(t *testing.T) {
	seen := map[reflect.Type]bool{}
	for model, ctor := range shapedModels {
		if bad := nonNullableFields(reflect.TypeOf(ctor()), "", seen); len(bad) > 0 {
			t.Errorf("%s: fields that read as a zero value when absent: %v", model, bad)
		}
	}
	if len(seen) < 100 {
		t.Errorf("walked %d model types, want the generated set", len(seen))
	}
}

func TestVehicleAgencyDetailsReadsAnOfficeSentAsAString(t *testing.T) {
	raw := `{"agency_details":{"awarding_office":"{\"office_code\": \"6395\", \"office_name\": null, \"department_code\": null}","funding_office":{"office_code":"CL000","organization_id":"de7791b0-2552-5303-9c41-e87e8e19ec42"}}}`
	var v VehicleRecord
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatal(err)
	}
	d := v.AgencyDetails
	if d == nil || d.AwardingOffice == nil || val(d.AwardingOffice.OfficeCode) != "6395" || d.FundingOffice == nil || val(d.FundingOffice.OfficeCode) != "CL000" || d.Extra != nil {
		t.Errorf("agency_details = %+v", d)
	}
}

func TestSledCategoryCodesReadObjectsAndBareCodes(t *testing.T) {
	var o SledOpportunityRecord
	if err := json.Unmarshal([]byte(`{"category_codes":[{"code":"801200","scheme":"unspsc"},"92045"]}`), &o); err != nil {
		t.Fatal(err)
	}
	if len(o.CategoryCodes) != 2 || val(o.CategoryCodes[0].Scheme) != "unspsc" || val(o.CategoryCodes[1].Code) != "92045" || o.CategoryCodes[1].Scheme != nil || o.Extra != nil {
		t.Errorf("category_codes = %+v, extra = %v", o.CategoryCodes, o.Extra)
	}
}
