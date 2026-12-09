package tango

import (
	"context"
	"errors"
	"net/http"
	"net/url"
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
				AwardingAgency:         "9700",
				FundingAgency:          "9800",
				PIID:                   "W15P7T19C0001",
				SolicitationIdentifier: "SOL001",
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
			opts: &ListContractsOptions{NAICS: "541330", NAICSCode: "541512"},
			wantQS: map[string]string{
				"naics": "541512", // alias wins
			},
		},
		{
			name: "naics raw when alias empty",
			opts: &ListContractsOptions{NAICS: "541330"},
			wantQS: map[string]string{
				"naics": "541330",
			},
		},
		{
			name:   "psc alias wins",
			opts:   &ListContractsOptions{PSC: "R410", PSCCode: "D302"},
			wantQS: map[string]string{"psc": "D302"},
		},
		{
			name:   "recipient alias wins",
			opts:   &ListContractsOptions{Recipient: "OldCo", RecipientName: "NewCo"},
			wantQS: map[string]string{"recipient": "NewCo"},
		},
		{
			name:   "uei alias wins",
			opts:   &ListContractsOptions{UEI: "OLD123", RecipientUEI: "NEW456"},
			wantQS: map[string]string{"uei": "NEW456"},
		},
		{
			name:   "set_aside alias wins",
			opts:   &ListContractsOptions{SetAside: "8A", SetAsideType: "HZC"},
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
			opts:   &ListContractsOptions{Ordering: "piid"},
			wantQS: map[string]string{"ordering": "piid"},
		},
		{
			name:   "extra map string",
			opts:   &ListContractsOptions{Extra: map[string]any{"custom_filter": "val"}},
			wantQS: map[string]string{"custom_filter": "val"},
		},
		{
			name:   "extra map int",
			opts:   &ListContractsOptions{Extra: map[string]any{"year": 2024}},
			wantQS: map[string]string{"year": "2024"},
		},
		{
			name:   "extra map bool",
			opts:   &ListContractsOptions{Extra: map[string]any{"active": true}},
			wantQS: map[string]string{"active": "true"},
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

func TestExtraEncodesValuesByType(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, err := c.ListContracts(context.Background(), &ListContractsOptions{
		Extra: map[string]any{
			"s":    "hello",
			"i":    42,
			"i64":  int64(100),
			"f":    3.14,
			"b":    false,
			"list": []string{"A", "B"},
			"nil":  nil,
		},
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	assertQueryContains(t, capturedURL, map[string]string{
		"s": "hello", "i": "42", "i64": "100", "f": "3.14", "b": "false", "list": "A|B",
	}, []string{"nil"})
}

func TestExtraRejectsUnsupportedType(t *testing.T) {
	calls := 0
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { calls++ })
	_, err := c.ListContracts(context.Background(), &ListContractsOptions{
		Extra: map[string]any{"bad": struct{}{}},
	})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
	if calls != 0 {
		t.Errorf("server saw %d calls, want 0", calls)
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

func TestListContractsExtraFloat64(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListContracts(context.Background(), &ListContractsOptions{
		Extra: map[string]any{"amount": float64(1234.5)},
	})
	assertQueryContains(t, capturedURL, map[string]string{"amount": "1234.5"}, nil)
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
	_, _ = c.ListContractSubawards(context.Background(), "KEY-1", &EntitySubawardsOptions{SubUEI: "SUB123456789", FiscalYear: "2025", Ordering: "-last_modified_date"})
	assertPathContains(t, capturedURL, "/api/contracts/KEY-1/subawards/")
	assertQueryContains(t, capturedURL, map[string]string{"sub_uei": "SUB123456789", "fiscal_year": "2025", "ordering": "-last_modified_date"}, []string{"search"})
}

func TestListContractTransactionsPaginates(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListContractTransactions(context.Background(), "KEY-1", &TransactionsOptions{Page: 2, Limit: 100})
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
			_, _ = c.ListContracts(context.Background(), &ListContractsOptions{Key: "K1|K2"})
		},
		"idvs": func(c *Client) {
			_, _ = c.ListIDVs(context.Background(), &ListIDVsOptions{Key: "K1|K2"})
		},
		"otas": func(c *Client) {
			_, _ = c.ListOTAs(context.Background(), &ListOTAsOptions{Key: "K1|K2"})
		},
		"otidvs": func(c *Client) {
			_, _ = c.ListOTIDVs(context.Background(), &ListOTIDVsOptions{Key: "K1|K2"})
		},
		"otidv awards": func(c *Client) {
			_, _ = c.ListOTIDVAwards(context.Background(), "OT1", &ListOTIDVAwardsOptions{Key: "K1|K2"})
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
		get  func(c *Client, ctx context.Context, id string, opts *GetEntityOptions) (Record, error)
	}{
		{"contract", "/api/contracts/X/", (*Client).GetContract},
		{"subaward", "/api/subawards/X/", (*Client).GetSubaward},
		{"opportunity", "/api/opportunities/X/", (*Client).GetOpportunity},
		{"notice", "/api/notices/X/", (*Client).GetNotice},
		{"forecast", "/api/forecasts/X/", (*Client).GetForecast},
		{"grant", "/api/grants/X/", (*Client).GetGrant},
		{"budget account", "/api/budget/accounts/X/", (*Client).GetBudgetAccount},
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
		CommercialItemAcquisitionProcedures: "e",
		RecipientUEI:                        "ABC123DEF456|ZZZ999YYY888",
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

	years, err := ObligationsByFiscalYear(resp.Results[0])
	if err != nil {
		t.Fatalf("ObligationsByFiscalYear: %v", err)
	}
	if len(years) != 2 || *years[0].FiscalYear != 2024 || *years[0].Obligated != 1500.25 || *years[1].FiscalYear != 2025 || *years[1].Obligated != -20.5 {
		t.Fatalf("unexpected decode: %+v", years)
	}
	if years[1].Extra["note"] != "x" {
		t.Errorf("unknown key should land in Extra, got %v", years[1].Extra)
	}

	for _, row := range resp.Results[1:] {
		got, err := ObligationsByFiscalYear(row)
		if err != nil || got != nil {
			t.Errorf("%v: want nil, nil for a null or absent expand; got %v, %v", row["key"], got, err)
		}
	}
}

func TestObligationsByFiscalYearNarrowedShape(t *testing.T) {
	got, err := ObligationsByFiscalYear(Record{"obligations_by_fiscal_year": []any{map[string]any{"fiscal_year": float64(2026)}}})
	if err != nil {
		t.Fatalf("ObligationsByFiscalYear: %v", err)
	}
	if len(got) != 1 || *got[0].FiscalYear != 2026 || got[0].Obligated != nil {
		t.Fatalf("unexpected decode: %+v", got)
	}
}

func TestObligationsByFiscalYearRejectsMalformedValue(t *testing.T) {
	if _, err := ObligationsByFiscalYear(Record{"obligations_by_fiscal_year": "nope"}); err == nil {
		t.Fatal("want an error for a non-list value")
	}
}
