package tango

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"sort"
	"testing"
	"time"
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

func timeAt(t *testing.T, s string) *time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return &v
}

func wantFullEbuyOpportunity(t *testing.T) EbuyOpportunity {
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
		PostedAt:        timeAt(t, "2026-11-20T14:30:00Z"),
		ClosesAt:        timeAt(t, "2026-12-05T21:00:00Z"),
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
	got, ok := page.Results[0].AsEbuyOpportunity()
	if !ok {
		t.Fatal("an eBuy row should decode")
	}
	if want := wantFullEbuyOpportunity(t); !reflect.DeepEqual(got, want) {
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
	if notice.Extra["domain"] != "sam" || notice.Extra["notice_id"] != "n-1" || val(notice.Title) != "Radar sustainment" {
		t.Errorf("SAM notice row: %+v", notice)
	}
	if notice.Office == nil || val(notice.Office.OfficeCode) != "W15P7T" {
		t.Errorf("SAM notice row office: %+v", notice.Office)
	}
	if _, ok := notice.AsEbuyOpportunity(); ok {
		t.Error("a SAM row is not an eBuy row")
	}
	if val(page.Results[1].OpportunityID) != "o-2" || val(page.Results[1].SAMURL) != "https://sam.gov/opp/o-2/view" {
		t.Errorf("SAM opportunity row: %+v", page.Results[1])
	}

	ebuy, ok := page.Results[2].AsEbuyOpportunity()
	if !ok {
		t.Fatal("the eBuy row should decode")
	}
	want := EbuyOpportunity{
		Domain:    "ebuy",
		RequestID: strPtr("RFQ1"),
		Title:     strPtr("Laptops"),
		PostedAt:  timeAt(t, "2026-11-21T09:00:00Z"),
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
	if len(page.Results) != 1 || val(page.Results[0].OpportunityID) != "o-1" || val(page.Results[0].Title) != "Radar sustainment" || page.Results[0].Extra != nil {
		t.Errorf("Results: got %+v", page.Results)
	}
	if page.Count != 42 || page.UpstreamWarnings != nil {
		t.Errorf("Count=%d UpstreamWarnings=%v", page.Count, page.UpstreamWarnings)
	}
	if _, ok := page.Results[0].AsEbuyOpportunity(); ok {
		t.Error("a row with no domain key is not an eBuy row")
	}
}

func TestAsEbuyOpportunityRejectsNonEbuyRows(t *testing.T) {
	cases := map[string]string{
		"no domain":      `{"title":"x"}`,
		"sam domain":     `{"domain":"sam","notice_id":"n-1"}`,
		"null domain":    `{"domain":null,"request_id":"RFQ1"}`,
		"numeric domain": `{"domain":7}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			var row OpportunityRecord
			if err := json.Unmarshal([]byte(body), &row); err != nil {
				t.Fatal(err)
			}
			got, ok := row.AsEbuyOpportunity()
			if ok || !reflect.DeepEqual(got, EbuyOpportunity{}) {
				t.Errorf("got (%+v, %v), want zero value and false", got, ok)
			}
		})
	}
}

func TestAsEbuyOpportunityKeepsUnexpectedTypesInExtra(t *testing.T) {
	var row OpportunityRecord
	if err := json.Unmarshal([]byte(`{"domain":"ebuy","request_id":1835158,"title":"Laptops"}`), &row); err != nil {
		t.Fatal(err)
	}
	got, ok := row.AsEbuyOpportunity()
	if !ok {
		t.Fatal("an eBuy row should decode")
	}
	if got.RequestID != nil || val(got.Title) != "Laptops" {
		t.Errorf("RequestID=%v Title=%v", got.RequestID, got.Title)
	}
	if !reflect.DeepEqual(got.Extra, map[string]any{"request_id": 1835158.0}) {
		t.Errorf("Extra: %v", got.Extra)
	}
}

func TestOpportunityRecordNamesOnlyTitleAndDescriptionOfAnEbuyRow(t *testing.T) {
	ebuyKeys := shapedFields(reflect.TypeOf(EbuyOpportunity{}))
	var shared []string
	for key := range shapedFields(reflect.TypeOf(OpportunityRecord{})) {
		if _, ok := ebuyKeys[key]; ok {
			shared = append(shared, key)
		}
	}
	sort.Strings(shared)
	if !reflect.DeepEqual(shared, []string{"description", "title"}) {
		t.Errorf("OpportunityRecord types the eBuy keys %v; AsEbuyOpportunity reads only title and description from typed fields", shared)
	}
	if len(ebuyKeys) < 14 {
		t.Errorf("EbuyOpportunity names %d keys, want its 14", len(ebuyKeys))
	}
}

func TestEbuyOpportunityUnmarshalJSON(t *testing.T) {
	var got EbuyOpportunity
	if err := json.Unmarshal([]byte(ebuyRowJSON), &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if want := wantFullEbuyOpportunity(t); !reflect.DeepEqual(got, want) {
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
		if opp, ok := row.AsEbuyOpportunity(); ok {
			ebuy = append(ebuy, opp)
		}
	}
	if len(ebuy) != 1 || ebuy[0].RequestID == nil || *ebuy[0].RequestID != "RFQ1835158" {
		t.Errorf("eBuy rows: %+v", ebuy)
	}
}

func TestEbuyOpportunityReadsANaiveDatetimeAsUTCAndKeepsAnUnreadableOneInExtra(t *testing.T) {
	var o EbuyOpportunity
	if err := json.Unmarshal([]byte(`{"domain":"ebuy","posted_at":"2026-11-20T14:30:00","closes_at":"next Friday"}`), &o); err != nil {
		t.Fatal(err)
	}
	if o.PostedAt == nil || !o.PostedAt.Equal(time.Date(2026, 11, 20, 14, 30, 0, 0, time.UTC)) {
		t.Errorf("PostedAt = %v", o.PostedAt)
	}
	if o.ClosesAt != nil || o.Extra["closes_at"] != "next Friday" {
		t.Errorf("ClosesAt = %v, Extra = %v", o.ClosesAt, o.Extra)
	}
}
