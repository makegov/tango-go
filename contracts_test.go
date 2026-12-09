package tango

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestListContractsFilterMapping(t *testing.T) {
	cases := []struct {
		name    string
		opts    *ListContractsOptions
		wantQS  map[string]string
		notInQS []string
	}{
		{
			name:    "nil opts produces empty query",
			opts:    nil,
			wantQS:  map[string]string{},
			notInQS: []string{"award_date", "awarding_agency", "search"},
		},
		{
			name:    "award dates",
			opts:    &ListContractsOptions{AwardDate: "2024-01-01", AwardDateGte: "2024-01-01", AwardDateLte: "2024-12-31"},
			wantQS:  map[string]string{"award_date": "2024-01-01", "award_date_gte": "2024-01-01", "award_date_lte": "2024-12-31"},
			notInQS: nil,
		},
		{
			name: "fiscal year bounds",
			opts: &ListContractsOptions{FiscalYear: "2024", FiscalYearGte: "2023", FiscalYearLte: "2025"},
			wantQS: map[string]string{
				"fiscal_year":     "2024",
				"fiscal_year_gte": "2023",
				"fiscal_year_lte": "2025",
			},
		},
		{
			name: "obligated bounds",
			opts: &ListContractsOptions{ObligatedGte: "1000", ObligatedLte: "999999"},
			wantQS: map[string]string{
				"obligated_gte": "1000",
				"obligated_lte": "999999",
			},
		},
		{
			name: "pop dates",
			opts: &ListContractsOptions{
				PopStartDateGte: "2024-01-01",
				PopStartDateLte: "2024-06-30",
				PopEndDateGte:   "2025-01-01",
				PopEndDateLte:   "2025-12-31",
			},
			wantQS: map[string]string{
				"pop_start_date_gte": "2024-01-01",
				"pop_start_date_lte": "2024-06-30",
				"pop_end_date_gte":   "2025-01-01",
				"pop_end_date_lte":   "2025-12-31",
			},
		},
		{
			name: "expiring bounds",
			opts: &ListContractsOptions{ExpiringGte: "2024-01-01", ExpiringLte: "2024-12-31"},
			wantQS: map[string]string{
				"expiring_gte": "2024-01-01",
				"expiring_lte": "2024-12-31",
			},
		},
		{
			name: "agencies and identifiers",
			opts: &ListContractsOptions{
				AwardingAgency:         []string{"9700"},
				FundingAgency:          []string{"9800"},
				PIID:                   "W15P7T19C0001",
				SolicitationIdentifier: []string{"SOL001"},
			},
			wantQS: map[string]string{
				"awarding_agency":         "9700",
				"funding_agency":          "9800",
				"piid":                    "W15P7T19C0001",
				"solicitation_identifier": "SOL001",
			},
		},
		{
			name: "naics sdk alias wins over raw",
			opts: &ListContractsOptions{NAICS: []string{"541330"}, NAICSCode: []string{"541512"}},
			wantQS: map[string]string{
				"naics": "541512", // alias wins
			},
		},
		{
			name: "naics raw when alias empty",
			opts: &ListContractsOptions{NAICS: []string{"541330"}},
			wantQS: map[string]string{
				"naics": "541330",
			},
		},
		{
			name:   "psc alias wins",
			opts:   &ListContractsOptions{PSC: []string{"R410"}, PSCCode: []string{"D302"}},
			wantQS: map[string]string{"psc": "D302"},
		},
		{
			name:   "recipient alias wins",
			opts:   &ListContractsOptions{Recipient: "OldCo", RecipientName: "NewCo"},
			wantQS: map[string]string{"recipient": "NewCo"},
		},
		{
			name:   "uei alias wins",
			opts:   &ListContractsOptions{UEI: []string{"OLD123"}, RecipientUEI: []string{"NEW456"}},
			wantQS: map[string]string{"uei": "NEW456"},
		},
		{
			name:   "set_aside alias wins",
			opts:   &ListContractsOptions{SetAside: []string{"8A"}, SetAsideType: []string{"HZC"}},
			wantQS: map[string]string{"set_aside": "HZC"},
		},
		{
			name:   "keyword alias wins over search",
			opts:   &ListContractsOptions{Search: "test", Keyword: "better"},
			wantQS: map[string]string{"search": "better"},
		},
		{
			name:   "sort asc",
			opts:   &ListContractsOptions{Sort: "award_date", Order: "asc"},
			wantQS: map[string]string{"ordering": "award_date"},
		},
		{
			name:   "sort desc",
			opts:   &ListContractsOptions{Sort: "award_date", Order: "desc"},
			wantQS: map[string]string{"ordering": "-award_date"},
		},
		{
			name:   "ordering direct (no sort)",
			opts:   &ListContractsOptions{Ordering: []string{"piid"}},
			wantQS: map[string]string{"ordering": "piid"},
		},
		{
			name:   "extra map string",
			opts:   &ListContractsOptions{Extra: map[string]any{"custom_filter": "val"}},
			wantQS: map[string]string{"custom_filter": "val"},
		},
		{
			name:    "zero values omitted",
			opts:    &ListContractsOptions{},
			notInQS: []string{"award_date", "awarding_agency", "naics", "psc", "uei", "ordering"},
		},
		{
			name: "list options applied",
			opts: &ListContractsOptions{
				ListOptions: ListOptions{Limit: 10, Shape: ShapeContractsMinimal},
			},
			wantQS: map[string]string{"limit": "10", "shape": ShapeContractsMinimal},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var capturedURL string
			c, _ := newTestClient(t, captureURLHandler(&capturedURL))

			_, _ = c.ListContracts(context.Background(), tc.opts)
			assertQueryContains(t, capturedURL, tc.wantQS, tc.notInQS)
		})
	}
}

func TestListContractsNilOpts(t *testing.T) {
	c, _ := newTestClient(t, http.HandlerFunc(emptyListHandler))
	resp, err := c.ListContracts(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if resp == nil {
		t.Fatal("expected non-nil response")
	}
}

func TestIterateContractsBuildsIterator(t *testing.T) {
	c, _ := newTestClient(t, http.HandlerFunc(emptyListHandler))
	it := c.IterateContracts(context.Background(), nil)
	if it == nil {
		t.Fatal("expected non-nil iterator")
	}
}

func TestExtraEncodesStringsAndTheListWrappers(t *testing.T) {
	var q url.Values
	c, _ := newTestClient(t, captureQuery(&q))
	_, err := c.ListBudgetAccounts(context.Background(), &ListBudgetAccountsOptions{
		Extra: map[string]any{
			"enacted_ba__gte":  "1000000",
			"agency":           Pipe{"EPA", "DOT"},
			"bureau_name__in":  Comma{"Office of Water", "Federal Highway Administration"},
			"account_category": Repeated{"discretionary", "mandatory"},
			"empty":            Pipe{},
		},
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if q.Get("enacted_ba__gte") != "1000000" || q.Get("agency") != "EPA|DOT" || q.Get("bureau_name__in") != "Office of Water,Federal Highway Administration" {
		t.Errorf("sent %q", q.Encode())
	}
	if got := q["account_category"]; len(got) != 2 || got[0] != "discretionary" || got[1] != "mandatory" || q.Has("empty") {
		t.Errorf("sent %q", q.Encode())
	}
}

func TestExtraEncodesNumbersInDecimalAndBoolsInLowercase(t *testing.T) {
	var q url.Values
	c, _ := newTestClient(t, captureQuery(&q))
	_, err := c.ListBudgetAccounts(context.Background(), &ListBudgetAccountsOptions{
		Extra: map[string]any{
			"fiscal_year":       2024,
			"enacted_ba__gte":   int64(1000000),
			"level":             uint8(2),
			"obligated_total":   1234.5,
			"enacted_ba__lte":   1e21,
			"unobligated_pct":   float32(0.1),
			"data_through_null": true,
			"is_active":         false,
		},
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	want := map[string]string{
		"fiscal_year": "2024", "enacted_ba__gte": "1000000", "level": "2", "obligated_total": "1234.5",
		"enacted_ba__lte": "1000000000000000000000", "unobligated_pct": "0.1", "data_through_null": "true", "is_active": "false",
	}
	for k, v := range want {
		if got := q.Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
}

func TestExtraRefusesAListMapOrOtherValueUnwrapped(t *testing.T) {
	values := map[string]any{
		"bare list": []string{"A", "B"}, "int list": []int{1, 2}, "map": map[string]string{"a": "b"},
		"nil": nil, "struct": struct{}{}, "NaN": math.NaN(), "infinity": math.Inf(1),
	}
	for name, v := range values {
		t.Run(name, func(t *testing.T) {
			calls := 0
			c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { calls++ })
			_, err := c.ListContracts(context.Background(), &ListContractsOptions{Extra: map[string]any{"x": v}})
			if !isValidationError(err) || !strings.Contains(err.Error(), `Extra["x"]`) || calls != 0 {
				t.Errorf("err = %v after %d calls, want a *ValidationError naming the key before any request", err, calls)
			}
		})
	}
}

func TestExtraRefusesPagingKeys(t *testing.T) {
	for key, option := range map[string]string{"page": "Page", "cursor": "Cursor", "limit": "Limit"} {
		t.Run(key, func(t *testing.T) {
			calls := 0
			c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { calls++ })
			_, err := c.ListContracts(context.Background(), &ListContractsOptions{Extra: map[string]any{key: "2"}})
			if !isValidationError(err) || !strings.Contains(err.Error(), option) || calls != 0 {
				t.Errorf("err = %v after %d calls, want a *ValidationError naming %s", err, calls, option)
			}
		})
	}
}

func TestExtraCannotLoopAnIterator(t *testing.T) {
	calls := 0
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"count":2,"next":"https://tango.makegov.com/api/entities/?page=2","results":[{"uei":"ZQGGHJH74DW7"}]}`))
	})
	it := c.IterateEntities(context.Background(), &ListEntitiesOptions{Extra: map[string]any{"page": "1"}})
	for it.Next() {
		if calls > 2 {
			t.Fatal("the iterator kept fetching the page Extra pinned")
		}
	}
	if !isValidationError(it.Err()) || calls != 0 {
		t.Errorf("err = %v after %d calls, want *ValidationError before any request", it.Err(), calls)
	}
}

func TestExtraReplacesTypedParam(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListIDVs(context.Background(), &ListIDVsOptions{
		PIID:  "TYPED",
		Extra: map[string]any{"piid": "EXTRA"},
	})
	u, _ := url.Parse(capturedURL)
	if got := u.Query()["piid"]; len(got) != 1 || got[0] != "EXTRA" {
		t.Errorf("piid = %q, want a single EXTRA", got)
	}
}

func TestListContractsExtraEmptyStringOmitted(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListContracts(context.Background(), &ListContractsOptions{
		Extra: map[string]any{"empty_str": ""},
	})
	assertQueryContains(t, capturedURL, nil, []string{"empty_str"})
}

func TestListContractsAwardType(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListContracts(context.Background(), &ListContractsOptions{
		AwardType: "A",
	})
	assertQueryContains(t, capturedURL, map[string]string{"award_type": "A"}, nil)
}

func TestGetContractRequiresKey(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.GetContract(context.Background(), "", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestGetContractBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLRecordHandler(&capturedURL))
	_, _ = c.GetContract(context.Background(), "KEY-1", nil)
	assertPathContains(t, capturedURL, "/api/contracts/KEY-1/")
}

func TestListContractSubawardsRequiresKey(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.ListContractSubawards(context.Background(), "", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestListContractSubawardsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListContractSubawards(context.Background(), "KEY-1", nil)
	assertPathContains(t, capturedURL, "/api/contracts/KEY-1/subawards/")
}

func TestListContractTransactionsRequiresKey(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.ListContractTransactions(context.Background(), "", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestListContractTransactionsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListContractTransactions(context.Background(), "KEY-1", nil)
	assertPathContains(t, capturedURL, "/api/contracts/KEY-1/transactions/")
}

func TestListContractsServerError(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	})
	_, err := c.ListContracts(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
}

func TestListContractSubawardsForwardsSubawardFilters(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListContractSubawards(context.Background(), "KEY-1", &EntitySubawardsOptions{SubUEI: "SUB123456789", FiscalYear: "2025", Ordering: []string{"-last_modified_date"}})
	assertPathContains(t, capturedURL, "/api/contracts/KEY-1/subawards/")
	assertQueryContains(t, capturedURL, map[string]string{"sub_uei": "SUB123456789", "fiscal_year": "2025", "ordering": "-last_modified_date"}, []string{"search"})
}

func TestListContractTransactionsPaginates(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListContractTransactions(context.Background(), "KEY-1", &PageOptions{Page: 2, Limit: 100})
	u, err := url.Parse(capturedURL)
	if err != nil {
		t.Fatalf("parse %q: %v", capturedURL, err)
	}
	if got := u.RawQuery; got != "limit=100&page=2" {
		t.Errorf("query: want %q, got %q", "limit=100&page=2", got)
	}
}

func TestAwardListsForwardKey(t *testing.T) {
	cases := map[string]func(c *Client){
		"contracts": func(c *Client) {
			_, _ = c.ListContracts(context.Background(), &ListContractsOptions{Key: []string{"K1", "K2"}})
		},
		"idvs": func(c *Client) {
			_, _ = c.ListIDVs(context.Background(), &ListIDVsOptions{Key: []string{"K1", "K2"}})
		},
		"otas": func(c *Client) {
			_, _ = c.ListOTAs(context.Background(), &ListOTAsOptions{Key: []string{"K1", "K2"}})
		},
		"otidvs": func(c *Client) {
			_, _ = c.ListOTIDVs(context.Background(), &ListOTIDVsOptions{Key: []string{"K1", "K2"}})
		},
		"otidv awards": func(c *Client) {
			_, _ = c.ListOTIDVAwards(context.Background(), "OT1", &ListOTIDVAwardsOptions{Key: []string{"K1", "K2"}})
		},
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			var capturedURL string
			c, _ := newTestClient(t, captureURLHandler(&capturedURL))
			call(c)
			assertQueryContains(t, capturedURL, map[string]string{"key": "K1|K2"}, nil)
		})
	}
}

func TestSingletonGettersForwardShapeNotPagination(t *testing.T) {
	cases := []struct {
		name string
		path string
		get  func(c *Client, ctx context.Context, id string, opts *GetEntityOptions) (map[string]any, error)
	}{
		{"contract", "/api/contracts/X/", extraOf((*Client).GetContract)},
		{"subaward", "/api/subawards/X/", extraOf((*Client).GetSubaward)},
		{"opportunity", "/api/opportunities/X/", extraOf((*Client).GetOpportunity)},
		{"notice", "/api/notices/X/", extraOf((*Client).GetNotice)},
		{"forecast", "/api/forecasts/X/", extraOf((*Client).GetForecast)},
		{"grant", "/api/grants/X/", extraOf((*Client).GetGrant)},
		{"budget account", "/api/budget/accounts/X/", extraOf((*Client).GetBudgetAccount)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var capturedURL string
			c, _ := newTestClient(t, captureURLRecordHandler(&capturedURL))
			if _, err := tc.get(c, context.Background(), "X", &GetEntityOptions{Shape: "*", FlatLists: true}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertPathContains(t, capturedURL, tc.path)
			assertQueryContains(t, capturedURL, map[string]string{"shape": "*", "flat_lists": "true"}, []string{"page", "limit", "cursor"})
		})
	}
}

func TestListContractsForwardsCommercialItemAcquisitionProceduresAndPipedUEIs(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListContracts(context.Background(), &ListContractsOptions{
		CommercialItemAcquisitionProcedures: []string{"e"},
		RecipientUEI:                        []string{"ABC123DEF456", "ZZZ999YYY888"},
	})
	assertQueryContains(t, capturedURL, map[string]string{
		"commercial_item_acquisition_procedures": "e",
		"uei":                                    "ABC123DEF456|ZZZ999YYY888",
	}, nil)
}

func TestObligationsByFiscalYear(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":3,"results":[
			{"key":"C1","obligations_by_fiscal_year":[{"fiscal_year":2024,"obligated":1500.25},{"fiscal_year":2025,"obligated":-20.5,"note":"x"}]},
			{"key":"IDV1","obligations_by_fiscal_year":null},
			{"key":"C2"}
		]}`))
	})
	resp, err := c.ListContracts(context.Background(), &ListContractsOptions{
		ListOptions: ListOptions{Shape: "key,obligations_by_fiscal_year(fiscal_year,obligated)"},
	})
	if err != nil {
		t.Fatalf("ListContracts: %v", err)
	}

	years := resp.Results[0].ObligationsByFiscalYear
	if len(years) != 2 || *years[0].FiscalYear != 2024 || *years[0].Obligated != 1500.25 || *years[1].FiscalYear != 2025 || *years[1].Obligated != -20.5 {
		t.Fatalf("unexpected decode: %+v", years)
	}
	if years[1].Extra["note"] != "x" {
		t.Errorf("unknown key should land in Extra, got %v", years[1].Extra)
	}

	for _, row := range resp.Results[1:] {
		if row.ObligationsByFiscalYear != nil {
			t.Errorf("%v: want nil for a null or absent expand; got %v", val(row.Key), row.ObligationsByFiscalYear)
		}
	}
}
