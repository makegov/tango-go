package tango

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

const ebuyRowJSON = `{
	"domain": "ebuy",
	"request_id": "RFQ1835158",
	"request_type": "RFQ",
	"title": "Cloud migration support",
	"description": "Migrate three workloads.",
	"set_aside_type": "Small Business",
	"contract_type": "Firm Fixed Price",
	"award_method": "Best Value",
	"reference_number": "47QTCA-26-Q-0001",
	"buyer_name": "Pat Buyer",
	"buyer_department": "General Services Administration",
	"buyer_agency": "Federal Acquisition Service",
	"posted_at": "2026-11-20T14:30:00Z",
	"closes_at": "2026-12-05T21:00:00Z",
	"new_field": "kept"
}`

func jsonListHandler(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}
}

func strPtr(s string) *string { return &s }

func wantFullEbuyOpportunity() EbuyOpportunity {
	return EbuyOpportunity{
		Domain:          "ebuy",
		RequestID:       strPtr("RFQ1835158"),
		RequestType:     strPtr("RFQ"),
		Title:           strPtr("Cloud migration support"),
		Description:     strPtr("Migrate three workloads."),
		SetAsideType:    strPtr("Small Business"),
		ContractType:    strPtr("Firm Fixed Price"),
		AwardMethod:     strPtr("Best Value"),
		ReferenceNumber: strPtr("47QTCA-26-Q-0001"),
		BuyerName:       strPtr("Pat Buyer"),
		BuyerDepartment: strPtr("General Services Administration"),
		BuyerAgency:     strPtr("Federal Acquisition Service"),
		PostedAt:        strPtr("2026-11-20T14:30:00Z"),
		ClosesAt:        strPtr("2026-12-05T21:00:00Z"),
		Extra:           map[string]any{"new_field": "kept"},
	}
}

func TestListOpportunitiesEbuyPageDecodesEveryField(t *testing.T) {
	c, _ := newTestClient(t, jsonListHandler(`{"count":1,"next":null,"previous":null,"results":[`+ebuyRowJSON+`]}`))
	page, err := c.ListOpportunities(context.Background(), &ListOpportunitiesOptions{Extra: map[string]any{"domain": "ebuy"}})
	if err != nil {
		t.Fatalf("ListOpportunities: %v", err)
	}
	if len(page.Results) != 1 {
		t.Fatalf("want 1 row, got %d", len(page.Results))
	}
	got, ok := EbuyOpportunityFromRecord(page.Results[0])
	if !ok {
		t.Fatal("an eBuy row should decode")
	}
	if want := wantFullEbuyOpportunity(); !reflect.DeepEqual(got, want) {
		t.Errorf("EbuyOpportunity:\n got %+v\nwant %+v", got, want)
	}
	if page.UpstreamWarnings != nil {
		t.Errorf("UpstreamWarnings: want nil, got %v", page.UpstreamWarnings)
	}
}

func TestListOpportunitiesCombinedPageKeepsSamRowsRawAndOrder(t *testing.T) {
	body := `{"count":null,"next":null,"previous":null,"upstream_warnings":["ebuy: unavailable"],"results":[
		{"domain":"sam","notice_id":"n-1","title":"Radar sustainment","office":{"office_code":"W15P7T"}},
		{"domain":"sam","opportunity_id":"o-2","title":"Hangar repair","sam_url":"https://sam.gov/opp/o-2/view"},
		{"domain":"ebuy","request_id":"RFQ1","title":"Laptops","set_aside_type":null,"buyer_department":null,"posted_at":"2026-11-21T09:00:00Z","closes_at":null}
	]}`
	c, _ := newTestClient(t, jsonListHandler(body))
	page, err := c.ListOpportunities(context.Background(), &ListOpportunitiesOptions{
		ListOptions: ListOptions{Shape: "opportunity_id,title"},
		Extra:       map[string]any{"domain": "sam,ebuy"},
	})
	if err != nil {
		t.Fatalf("ListOpportunities: %v", err)
	}
	if len(page.Results) != 3 {
		t.Fatalf("want 3 rows, got %d", len(page.Results))
	}

	notice := page.Results[0]
	if notice["domain"] != "sam" || notice["notice_id"] != "n-1" || notice["title"] != "Radar sustainment" {
		t.Errorf("SAM notice row: %v", notice)
	}
	if office, _ := notice["office"].(map[string]any); office["office_code"] != "W15P7T" {
		t.Errorf("SAM notice row office: %v", notice["office"])
	}
	if _, ok := EbuyOpportunityFromRecord(notice); ok {
		t.Error("a SAM row is not an eBuy row")
	}
	if page.Results[1]["opportunity_id"] != "o-2" || page.Results[1]["sam_url"] != "https://sam.gov/opp/o-2/view" {
		t.Errorf("SAM opportunity row: %v", page.Results[1])
	}

	ebuy, ok := EbuyOpportunityFromRecord(page.Results[2])
	if !ok {
		t.Fatal("the eBuy row should decode")
	}
	want := EbuyOpportunity{
		Domain:    "ebuy",
		RequestID: strPtr("RFQ1"),
		Title:     strPtr("Laptops"),
		PostedAt:  strPtr("2026-11-21T09:00:00Z"),
	}
	if !reflect.DeepEqual(ebuy, want) {
		t.Errorf("EbuyOpportunity:\n got %+v\nwant %+v", ebuy, want)
	}

	if !reflect.DeepEqual(page.UpstreamWarnings, []string{"ebuy: unavailable"}) {
		t.Errorf("UpstreamWarnings: %v", page.UpstreamWarnings)
	}
	if page.Count != 3 {
		t.Errorf("a null count reports the rows on the page: want 3, got %d", page.Count)
	}
}

func TestListOpportunitiesPlainPageIsUnchanged(t *testing.T) {
	c, _ := newTestClient(t, jsonListHandler(`{"count":42,"next":"https://tango.makegov.com/api/opportunities/?page=2","previous":null,"results":[
		{"opportunity_id":"o-1","title":"Radar sustainment"}
	]}`))
	page, err := c.ListOpportunities(context.Background(), &ListOpportunitiesOptions{ListOptions: ListOptions{Shape: "opportunity_id,title"}})
	if err != nil {
		t.Fatalf("ListOpportunities: %v", err)
	}
	want := []Record{{"opportunity_id": "o-1", "title": "Radar sustainment"}}
	if !reflect.DeepEqual(page.Results, want) {
		t.Errorf("Results: got %v, want %v", page.Results, want)
	}
	if page.Count != 42 || page.UpstreamWarnings != nil {
		t.Errorf("Count=%d UpstreamWarnings=%v", page.Count, page.UpstreamWarnings)
	}
	if _, ok := EbuyOpportunityFromRecord(page.Results[0]); ok {
		t.Error("a row with no domain key is not an eBuy row")
	}
}

func TestEbuyOpportunityFromRecordRejectsNonEbuyRows(t *testing.T) {
	cases := map[string]Record{
		"nil record":     nil,
		"no domain":      {"title": "x"},
		"sam domain":     {"domain": "sam", "notice_id": "n-1"},
		"null domain":    {"domain": nil, "request_id": "RFQ1"},
		"numeric domain": {"domain": 7.0},
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			got, ok := EbuyOpportunityFromRecord(r)
			if ok || !reflect.DeepEqual(got, EbuyOpportunity{}) {
				t.Errorf("got (%+v, %v), want zero value and false", got, ok)
			}
		})
	}
}

func TestEbuyOpportunityFromRecordKeepsUnexpectedTypesInExtra(t *testing.T) {
	got, ok := EbuyOpportunityFromRecord(Record{"domain": "ebuy", "request_id": 1835158.0, "title": "Laptops"})
	if !ok {
		t.Fatal("an eBuy row should decode")
	}
	if got.RequestID != nil || got.Title == nil || *got.Title != "Laptops" {
		t.Errorf("RequestID=%v Title=%v", got.RequestID, got.Title)
	}
	if !reflect.DeepEqual(got.Extra, map[string]any{"request_id": 1835158.0}) {
		t.Errorf("Extra: %v", got.Extra)
	}
}

func TestEbuyOpportunityUnmarshalJSON(t *testing.T) {
	var got EbuyOpportunity
	if err := json.Unmarshal([]byte(ebuyRowJSON), &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if want := wantFullEbuyOpportunity(); !reflect.DeepEqual(got, want) {
		t.Errorf("EbuyOpportunity:\n got %+v\nwant %+v", got, want)
	}
	if err := json.Unmarshal([]byte(`["not","an","object"]`), &got); err == nil {
		t.Error("a non-object should fail to decode")
	}
}

func TestIterateOpportunitiesYieldsEbuyRows(t *testing.T) {
	c, _ := newTestClient(t, jsonListHandler(`{"count":2,"next":null,"results":[
		{"domain":"sam","opportunity_id":"o-1"},
		`+ebuyRowJSON+`
	]}`))
	var ebuy []EbuyOpportunity
	for row, err := range c.IterateOpportunities(context.Background(), nil).Seq() {
		if err != nil {
			t.Fatalf("iterate: %v", err)
		}
		if opp, ok := EbuyOpportunityFromRecord(row); ok {
			ebuy = append(ebuy, opp)
		}
	}
	if len(ebuy) != 1 || ebuy[0].RequestID == nil || *ebuy[0].RequestID != "RFQ1835158" {
		t.Errorf("eBuy rows: %+v", ebuy)
	}
}
