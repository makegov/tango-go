package tango

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
)

// twoPageHandler serves two one-row pages whose rows carry field as "row-1" and "row-2", recording every request URI so a test can check the iterator forwards filters to the second page.
func twoPageHandler(seen *[]string, field string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		*seen = append(*seen, r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprintf(w, `{"count":2,"next":null,"results":[{%q:"row-2"}]}`, field)
			return
		}
		fmt.Fprintf(w, `{"count":2,"next":"http://%s%s?page=2","results":[{%q:"row-1"}]}`, r.Host, r.URL.Path, field)
	}
}

// drainField walks a typed iterator and collects one field of each row.
func drainField[T any](it *Iterator[T], get func(T) *string) ([]string, error) {
	var out []string
	for it.Next() {
		out = append(out, val(get(it.Item())))
	}
	return out, it.Err()
}

func TestListExclusionsFilterMapping(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListExclusions(context.Background(), &ListExclusionsOptions{
		ListOptions:           ListOptions{Limit: 10},
		Active:                boolPtr(false),
		Delisted:              boolPtr(true),
		ClassificationType:    []string{"Firm"},
		ExclusionType:         []string{"Ineligible (Proceedings Completed)"},
		ExclusionProgram:      []string{"Reciprocal"},
		ExcludingAgencyCode:   []string{"HHS"},
		ExcludingAgencyName:   []string{"Department of Health and Human Services"},
		Agency:                []string{"HHS", "EPA"},
		UEI:                   []string{"ABC123DEF456"},
		CageCode:              []string{"1ABC2"},
		NPI:                   []string{"1234567890"},
		EntityUEI:             []string{"ZZZ999YYY888"},
		ActivateDateAfter:     "2024-01-01",
		ActivateDateBefore:    "2024-12-31",
		TerminationDateAfter:  "2025-01-01",
		TerminationDateBefore: "2025-12-31",
		UpdateDateAfter:       "2026-01-01",
		UpdateDateBefore:      "2026-06-30",
		Search:                []string{"acme"},
		Ordering:              []string{"-activate_date"},
	})
	assertPathContains(t, capturedURL, "/api/exclusions/")
	assertQueryContains(t, capturedURL, map[string]string{
		"limit":                   "10",
		"active":                  "false",
		"delisted":                "true",
		"classification_type":     "Firm",
		"exclusion_type":          "Ineligible (Proceedings Completed)",
		"exclusion_program":       "Reciprocal",
		"excluding_agency_code":   "HHS",
		"excluding_agency_name":   "Department of Health and Human Services",
		"agency":                  "HHS|EPA",
		"uei":                     "ABC123DEF456",
		"cage_code":               "1ABC2",
		"npi":                     "1234567890",
		"entity_uei":              "ZZZ999YYY888",
		"activate_date_after":     "2024-01-01",
		"activate_date_before":    "2024-12-31",
		"termination_date_after":  "2025-01-01",
		"termination_date_before": "2025-12-31",
		"update_date_after":       "2026-01-01",
		"update_date_before":      "2026-06-30",
		"search":                  "acme",
		"ordering":                "-activate_date",
	}, nil)
}

func TestListDibbsRfqsFilterMapping(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListDibbsRfqs(context.Background(), &ListDibbsRfqsOptions{
		Open:                   boolPtr(false),
		NSN:                    []string{"5305-01-123-4567", "5305-01-765-4321"},
		PartNumber:             []string{"MS24693"},
		FSC:                    []string{"5305", "5306"},
		Solicitation:           []string{"SPE1C126Q0337"},
		PurchaseRequest:        []string{"7012345678"},
		SetAside:               []string{"Y"},
		StatusCode:             []string{"O"},
		Organization:           []string{"100000000"},
		ApprovedSourceCAGECode: []string{"1ABC5", "0XYZ1"},
		ApprovedPartNumber:     []string{"MS24693-C274"},
		ReferenceCAGECode:      []string{"81349"},
		PriorAwardeeCAGECode:   []string{"3DEF7", "4GHI8"},
		QuantityMin:            5,
		QuantityMax:            500,
		ReturnByDateAfter:      "2026-10-01",
		ReturnByDateBefore:     "2026-10-31",
		IssueDateAfter:         "2026-09-01",
		IssueDateBefore:        "2026-09-30",
		Search:                 []string{"screw"},
		Ordering:               []string{"return_by_date"},
	})
	assertPathContains(t, capturedURL, "/api/dibbs/rfqs/")
	assertQueryContains(t, capturedURL, map[string]string{
		"open":                      "false",
		"nsn":                       "5305-01-123-4567|5305-01-765-4321",
		"part_number":               "MS24693",
		"fsc":                       "5305|5306",
		"solicitation":              "SPE1C126Q0337",
		"purchase_request":          "7012345678",
		"set_aside":                 "Y",
		"status_code":               "O",
		"organization":              "100000000",
		"approved_source_cage_code": "1ABC5|0XYZ1",
		"approved_part_number":      "MS24693-C274",
		"reference_cage_code":       "81349",
		"prior_awardee_cage_code":   "3DEF7|4GHI8",
		"quantity_min":              "5",
		"quantity_max":              "500",
		"return_by_date_after":      "2026-10-01",
		"return_by_date_before":     "2026-10-31",
		"issue_date_after":          "2026-09-01",
		"issue_date_before":         "2026-09-30",
		"search":                    "screw",
		"ordering":                  "return_by_date",
	}, nil)
}

func TestGetDibbsRfqDecodesParsedDocumentExpands(t *testing.T) {
	const body = `{"uuid":"U","details":{"clin":"0001","buyer_code":"PMCB","delivery_days":"120","fob":"D","qup":"1","dpas_rating":"DO-A1","clause_codes":["52.211-17","52.246-2"],"first_article_required":false,"has_drawings":true,"packaging":{"PKG":"QUP-001"}},` +
		`"approved_sources":[{"cage_code":"1ABC5","part_number":"MS24693-C274","company_name":"ACME FASTENERS"}],` +
		`"reference_drawings":[{"cage_code":"81349","drawing_number":"MIL-DTL-1222","drawing_kind":"REFERENCE"}],` +
		`"procurement_history":[{"cage_code":"3DEF7","contract_number":"SPE7M125P1234","quantity":"250.000","unit_cost":1.25,"award_date":"2025-06-30","surplus":null}],` +
		`"text":{"char_count":68210,"page_count":4,"extraction_status":"completed","extracted_at":"2026-11-02T14:05:00Z","extracted_text":"SOLICITATION SPE1C126Q0337"}}`
	var gotShape string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotShape = r.URL.Query().Get("shape")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})
	shape := "uuid,details(*),approved_sources(*),reference_drawings(*),procurement_history(*),text(*)"
	rfq, err := c.GetDibbsRfq(context.Background(), "U", &GetEntityOptions{Shape: shape})
	if err != nil {
		t.Fatal(err)
	}
	if gotShape != shape {
		t.Errorf("shape sent = %q, want %q", gotShape, shape)
	}
	d := rfq.Details
	var pkg map[string]any
	if d != nil {
		pkg, _ = d.Packaging.(map[string]any)
	}
	if d == nil || val(d.CLIN) != "0001" || val(d.FOB) != "D" || val(d.QUP) != "1" || val(d.DPASRating) != "DO-A1" || d.DeliveryDays == nil || *d.DeliveryDays != 120 ||
		len(d.ClauseCodes) != 2 || d.HasDrawings == nil || !*d.HasDrawings || pkg["PKG"] != "QUP-001" || len(d.Extra) != 0 {
		t.Errorf("details = %+v", d)
	}
	if len(rfq.ApprovedSources) != 1 || val(rfq.ApprovedSources[0].CAGECode) != "1ABC5" || val(rfq.ApprovedSources[0].CompanyName) != "ACME FASTENERS" {
		t.Errorf("approved_sources = %+v", rfq.ApprovedSources)
	}
	if len(rfq.ReferenceDrawings) != 1 || val(rfq.ReferenceDrawings[0].DrawingNumber) != "MIL-DTL-1222" || val(rfq.ReferenceDrawings[0].DrawingKind) != "REFERENCE" {
		t.Errorf("reference_drawings = %+v", rfq.ReferenceDrawings)
	}
	if len(rfq.ProcurementHistory) != 1 {
		t.Fatalf("procurement_history = %+v", rfq.ProcurementHistory)
	}
	h := rfq.ProcurementHistory[0]
	if h.Quantity == nil || *h.Quantity != 250 || h.UnitCost == nil || *h.UnitCost != 1.25 || h.AwardDate == nil || h.AwardDate.String() != "2025-06-30" || h.Surplus != nil || len(h.Extra) != 0 {
		t.Errorf("procurement_history[0] = %+v", h)
	}
	tx := rfq.Text
	if tx == nil || tx.CharCount == nil || *tx.CharCount != 68210 || val(tx.ExtractionStatus) != "completed" || tx.ExtractedAt == nil || val(tx.ExtractedText) != "SOLICITATION SPE1C126Q0337" {
		t.Errorf("text = %+v", tx)
	}
	if len(rfq.Extra) != 0 {
		t.Errorf("Extra = %v, want every key typed", rfq.Extra)
	}
}

func TestListDibbsRfqsParsedFilterBelowSmallIsATierError(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"detail":"This filter requires the Small plan or above.","code":"tier_required","required_tier":"Small"}`)
	})
	_, err := c.ListDibbsRfqs(context.Background(), &ListDibbsRfqsOptions{ApprovedSourceCAGECode: []string{"1ABC5"}})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden || apiErr.Code != "tier_required" {
		t.Fatalf("err = %#v, want a 403 APIError with code tier_required", err)
	}
}

func TestListDibbsRfpsFilterMapping(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListDibbsRfps(context.Background(), &ListDibbsRfpsOptions{
		Open:             boolPtr(true),
		NSN:              []string{"2530-01-111-2222"},
		PartNumber:       []string{"A1"},
		FSC:              []string{"2530"},
		Solicitation:     []string{"SPE7M126R0001"},
		BuyerCode:        []string{"PMCA"},
		Organization:     []string{"100000000"},
		IssuedDateAfter:  "2026-08-01",
		IssuedDateBefore: "2026-08-31",
		ClosesDateAfter:  "2026-10-01",
		ClosesDateBefore: "2026-11-01",
		Search:           []string{"brake"},
		Ordering:         []string{"-closes_date"},
	})
	assertPathContains(t, capturedURL, "/api/dibbs/rfps/")
	assertQueryContains(t, capturedURL, map[string]string{
		"open":               "true",
		"nsn":                "2530-01-111-2222",
		"part_number":        "A1",
		"fsc":                "2530",
		"solicitation":       "SPE7M126R0001",
		"buyer_code":         "PMCA",
		"organization":       "100000000",
		"issued_date_after":  "2026-08-01",
		"issued_date_before": "2026-08-31",
		"closes_date_after":  "2026-10-01",
		"closes_date_before": "2026-11-01",
		"search":             "brake",
		"ordering":           "-closes_date",
	}, nil)
}

func TestListDibbsAwardsFilterMapping(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListDibbsAwards(context.Background(), &ListDibbsAwardsOptions{
		NSN:                   []string{"5305-01-123-4567"},
		PartNumber:            []string{"MS24693"},
		FSC:                   []string{"5305"},
		Solicitation:          []string{"SPE1C126Q0337"},
		AwardNumber:           []string{"SPE1C126P1234"},
		DeliveryOrderNumber:   []string{"0001"},
		PurchaseRequest:       []string{"7012345678"},
		AwardeeCage:           []string{"1ABC2"},
		Entity:                []string{"ABC123DEF456"},
		Organization:          []string{"100000000"},
		AwardDateAfter:        "2026-01-01",
		AwardDateBefore:       "2026-06-30",
		PostedDateAfter:       "2026-01-02",
		PostedDateBefore:      "2026-07-01",
		TotalContractPriceMin: "1000",
		TotalContractPriceMax: "250000.50",
		Search:                []string{"screw"},
		Ordering:              []string{"-award_date"},
	})
	assertPathContains(t, capturedURL, "/api/dibbs/awards/")
	assertQueryContains(t, capturedURL, map[string]string{
		"nsn":                      "5305-01-123-4567",
		"part_number":              "MS24693",
		"fsc":                      "5305",
		"solicitation":             "SPE1C126Q0337",
		"award_number":             "SPE1C126P1234",
		"delivery_order_number":    "0001",
		"purchase_request":         "7012345678",
		"awardee_cage":             "1ABC2",
		"entity":                   "ABC123DEF456",
		"organization":             "100000000",
		"award_date_after":         "2026-01-01",
		"award_date_before":        "2026-06-30",
		"posted_date_after":        "2026-01-02",
		"posted_date_before":       "2026-07-01",
		"total_contract_price_min": "1000",
		"total_contract_price_max": "250000.50",
		"search":                   "screw",
		"ordering":                 "-award_date",
	}, nil)
}

func TestListSbirTopicsFilterMapping(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListSbirTopics(context.Background(), &ListSbirTopicsOptions{
		Activity:           "open",
		Agency:             []string{"DOD"},
		TopicNumber:        "A26-001",
		SolicitationNumber: "DOD_SBIR_2026_P1_C1",
		CycleName:          "DOD_SBIR_2026_P1_CBZ",
		Year:               2026,
		DocSource:          "dsip",
		CloseDateAfter:     "2026-10-01",
		CloseDateBefore:    "2026-10-31",
		OpenDateAfter:      "2026-09-01",
		OpenDateBefore:     "2026-09-30",
		ReleaseDateAfter:   "2026-08-01",
		ReleaseDateBefore:  "2026-08-31",
		Search:             "autonomy",
		Ordering:           []string{"close_date"},
	})
	assertPathContains(t, capturedURL, "/api/sbir/topics/")
	assertQueryContains(t, capturedURL, map[string]string{
		"activity":            "open",
		"agency":              "DOD",
		"topic_number":        "A26-001",
		"solicitation_number": "DOD_SBIR_2026_P1_C1",
		"cycle_name":          "DOD_SBIR_2026_P1_CBZ",
		"year":                "2026",
		"doc_source":          "dsip",
		"close_date_after":    "2026-10-01",
		"close_date_before":   "2026-10-31",
		"open_date_after":     "2026-09-01",
		"open_date_before":    "2026-09-30",
		"release_date_after":  "2026-08-01",
		"release_date_before": "2026-08-31",
		"search":              "autonomy",
		"ordering":            "close_date",
	}, nil)
}

func TestListSbirSolicitationsFilterMapping(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListSbirSolicitations(context.Background(), &ListSbirSolicitationsOptions{
		Activity:           "closed",
		Program:            "STTR",
		SolicitationNumber: "DOD_STTR_2026_P1_C1",
		CycleName:          "2026.1",
		SolicitationStatus: "Closed",
		OutOfCycle:         boolPtr(false),
		Year:               2026,
		StartDateAfter:     "2026-01-01",
		StartDateBefore:    "2026-01-31",
		EndDateAfter:       "2026-03-01",
		EndDateBefore:      "2026-03-31",
		Search:             "quantum",
		Ordering:           []string{"-end_date"},
	})
	assertPathContains(t, capturedURL, "/api/sbir/solicitations/")
	assertQueryContains(t, capturedURL, map[string]string{
		"activity":            "closed",
		"program":             "STTR",
		"solicitation_number": "DOD_STTR_2026_P1_C1",
		"cycle_name":          "2026.1",
		"solicitation_status": "Closed",
		"out_of_cycle":        "false",
		"year":                "2026",
		"start_date_after":    "2026-01-01",
		"start_date_before":   "2026-01-31",
		"end_date_after":      "2026-03-01",
		"end_date_before":     "2026-03-31",
		"search":              "quantum",
		"ordering":            "-end_date",
	}, nil)
}

func TestProcurementResourceListsOmitUnsetFilters(t *testing.T) {
	cases := map[string]func(c *Client) error{
		"exclusions": func(c *Client) error { _, err := c.ListExclusions(context.Background(), nil); return err },
		"dibbs rfqs": func(c *Client) error {
			_, err := c.ListDibbsRfqs(context.Background(), &ListDibbsRfqsOptions{})
			return err
		},
		"dibbs rfps":   func(c *Client) error { _, err := c.ListDibbsRfps(context.Background(), nil); return err },
		"dibbs awards": func(c *Client) error { _, err := c.ListDibbsAwards(context.Background(), nil); return err },
		"sbir topics": func(c *Client) error {
			_, err := c.ListSbirTopics(context.Background(), &ListSbirTopicsOptions{})
			return err
		},
		"sbir solicitations": func(c *Client) error { _, err := c.ListSbirSolicitations(context.Background(), nil); return err },
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			var capturedURL string
			c, _ := newTestClient(t, captureURLHandler(&capturedURL))
			if err := call(c); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertQueryContains(t, capturedURL, nil, []string{"active", "open", "out_of_cycle", "quantity_min", "year", "ordering", "search"})
		})
	}
}

func TestProcurementResourceGetters(t *testing.T) {
	cases := []struct {
		name string
		path string
		get  func(c *Client, ctx context.Context, id string, opts *GetEntityOptions) (map[string]any, error)
	}{
		{"exclusion", "/api/exclusions/", extraOf((*Client).GetExclusion)},
		{"dibbs rfq", "/api/dibbs/rfqs/", extraOf((*Client).GetDibbsRfq)},
		{"dibbs rfp", "/api/dibbs/rfps/", extraOf((*Client).GetDibbsRfp)},
		{"dibbs award", "/api/dibbs/awards/", extraOf((*Client).GetDibbsAward)},
		{"sbir topic", "/api/sbir/topics/", extraOf((*Client).GetSbirTopic)},
		{"sbir solicitation", "/api/sbir/solicitations/", extraOf((*Client).GetSbirSolicitation)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			offline := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
			var ve *ValidationError
			if _, err := tc.get(offline, context.Background(), "", nil); !errors.As(err, &ve) {
				t.Fatalf("empty id: expected *ValidationError, got %T: %v", err, err)
			}

			var capturedURL string
			c, _ := newTestClient(t, captureURLRecordHandler(&capturedURL))
			rec, err := tc.get(c, context.Background(), "a b/c", &GetEntityOptions{Shape: "*", Flat: true})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if rec["id"] != "x" {
				t.Errorf("decoded record: want id x, got %#v", rec)
			}
			assertPathContains(t, capturedURL, tc.path+"a%20b%2Fc/")
			assertQueryContains(t, capturedURL, map[string]string{"shape": "*", "flat": "true"}, []string{"page", "limit"})
		})
	}
}

func TestProcurementResourceIteratorsWalkEveryPage(t *testing.T) {
	ctx := context.Background()
	cases := map[string]struct {
		field string
		walk  func(c *Client) ([]string, error)
	}{
		"exclusions": {"exclusion_key", func(c *Client) ([]string, error) {
			return drainField(c.IterateExclusions(ctx, &ListExclusionsOptions{Search: []string{"keep"}}), func(r ExclusionRecord) *string { return r.ExclusionKey })
		}},
		"dibbs rfqs": {"uuid", func(c *Client) ([]string, error) {
			return drainField(c.IterateDibbsRfqs(ctx, &ListDibbsRfqsOptions{Search: []string{"keep"}}), func(r DibbsRfqRecord) *string { return r.UUID })
		}},
		"dibbs rfps": {"uuid", func(c *Client) ([]string, error) {
			return drainField(c.IterateDibbsRfps(ctx, &ListDibbsRfpsOptions{Search: []string{"keep"}}), func(r DibbsRfpRecord) *string { return r.UUID })
		}},
		"dibbs awards": {"uuid", func(c *Client) ([]string, error) {
			return drainField(c.IterateDibbsAwards(ctx, &ListDibbsAwardsOptions{Search: []string{"keep"}}), func(r DibbsAwardRecord) *string { return r.UUID })
		}},
		"sbir topics": {"topic_id", func(c *Client) ([]string, error) {
			return drainField(c.IterateSbirTopics(ctx, &ListSbirTopicsOptions{Search: "keep"}), func(r SbirTopicRecord) *string { return r.TopicID })
		}},
		"sbir solicitations": {"solicitation_id", func(c *Client) ([]string, error) {
			return drainField(c.IterateSbirSolicitations(ctx, &ListSbirSolicitationsOptions{Search: "keep"}), func(r SbirSolicitationRecord) *string { return r.SolicitationID })
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var seen []string
			c, _ := newTestClient(t, twoPageHandler(&seen, tc.field))
			got, err := tc.walk(c)
			if err != nil {
				t.Fatalf("iterator error: %v", err)
			}
			if len(got) != 2 || got[0] != "row-1" || got[1] != "row-2" {
				t.Fatalf("want rows row-1 and row-2, got %#v", got)
			}
			if len(seen) != 2 {
				t.Fatalf("want 2 requests, got %d: %v", len(seen), seen)
			}
			assertQueryContains(t, seen[1], map[string]string{"page": "2", "search": "keep"}, nil)
		})
	}
}

func TestIterateProcurementResourcesNilOpts(t *testing.T) {
	ctx := context.Background()
	c, _ := newTestClient(t, emptyListHandler)
	drains := []func() ([]string, error){
		func() ([]string, error) {
			return drainField(c.IterateExclusions(ctx, nil), func(r ExclusionRecord) *string { return r.ExclusionKey })
		},
		func() ([]string, error) {
			return drainField(c.IterateDibbsRfqs(ctx, nil), func(r DibbsRfqRecord) *string { return r.UUID })
		},
		func() ([]string, error) {
			return drainField(c.IterateDibbsRfps(ctx, nil), func(r DibbsRfpRecord) *string { return r.UUID })
		},
		func() ([]string, error) {
			return drainField(c.IterateDibbsAwards(ctx, nil), func(r DibbsAwardRecord) *string { return r.UUID })
		},
		func() ([]string, error) {
			return drainField(c.IterateSbirTopics(ctx, nil), func(r SbirTopicRecord) *string { return r.TopicID })
		},
		func() ([]string, error) {
			return drainField(c.IterateSbirSolicitations(ctx, nil), func(r SbirSolicitationRecord) *string { return r.SolicitationID })
		},
	}
	for i, drain := range drains {
		got, err := drain()
		if len(got) != 0 {
			t.Errorf("iterator %d: empty list should yield nothing", i)
		}
		if err != nil {
			t.Errorf("iterator %d: unexpected error %v", i, err)
		}
	}
}
