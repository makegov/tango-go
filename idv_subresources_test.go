package tango

import (
	"context"
	"errors"
	"net/url"
	"testing"
)

func TestListIDVAwardsRequiresKey(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.ListIDVAwards(context.Background(), "", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestListIDVAwardsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListIDVAwards(context.Background(), "IDV-KEY-001", nil)
	assertPathContains(t, capturedURL, "/api/idvs/IDV-KEY-001/awards/")
}

func TestListIDVAwardsWithFilters(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListIDVAwards(context.Background(), "KEY1", &ListContractsOptions{
		AwardingAgency: []string{"9700"},
		FiscalYear:     "2024",
		AwardType:      "C",
		ObligatedGte:   "1000",
		ObligatedLte:   "5000",
		PopEndDateGte:  "2025-01-01",
		PopEndDateLte:  "2025-12-31",
	})
	assertQueryContains(t, capturedURL, map[string]string{
		"awarding_agency":  "9700",
		"fiscal_year":      "2024",
		"award_type":       "C",
		"obligated_gte":    "1000",
		"obligated_lte":    "5000",
		"pop_end_date_gte": "2025-01-01",
		"pop_end_date_lte": "2025-12-31",
	}, []string{"idv_type", "last_date_to_order_gte", "last_date_to_order_lte"})
}

func TestListIDVChildIDVsRequiresKey(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.ListIDVChildIDVs(context.Background(), "", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestListIDVChildIDVsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListIDVChildIDVs(context.Background(), "PARENT-KEY", nil)
	assertPathContains(t, capturedURL, "/api/idvs/PARENT-KEY/idvs/")
}

func TestListIDVTransactionsRequiresKey(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.ListIDVTransactions(context.Background(), "", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestListIDVTransactionsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListIDVTransactions(context.Background(), "IDV-TX-KEY", nil)
	assertPathContains(t, capturedURL, "/api/idvs/IDV-TX-KEY/transactions/")
}

func TestListIDVTransactionsSendsOnlyPageAndLimit(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListIDVTransactions(context.Background(), "KEY1", &PageOptions{Page: 3, Limit: 20})
	u, err := url.Parse(capturedURL)
	if err != nil {
		t.Fatalf("parse %q: %v", capturedURL, err)
	}
	if got := u.RawQuery; got != "limit=20&page=3" {
		t.Errorf("query: want %q, got %q", "limit=20&page=3", got)
	}
}

func TestListIDVLcatsRequiresKey(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.ListIDVLcats(context.Background(), "", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestListIDVLcatsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListIDVLcats(context.Background(), "IDV-KEY-LCAT", nil)
	assertPathContains(t, capturedURL, "/api/idvs/IDV-KEY-LCAT/lcats/")
}

func TestListIDVLcatsWithOptions(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListIDVLcats(context.Background(), "KEY1", &EntityLcatsOptions{
		Ordering: []string{"-labor_category"},
		Search:   "senior",
	})
	assertQueryContains(t, capturedURL, map[string]string{
		"ordering": "-labor_category",
		"search":   "senior",
	}, nil)
}

func TestListIDVSubresourcePathEscape(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	_, _ = c.ListIDVAwards(context.Background(), "KEY WITH SPACE", nil)
	assertPathContains(t, capturedURL, "KEY%20WITH%20SPACE")
}

func TestIDVListsForwardCommercialItemAcquisitionProcedures(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLHandler(&capturedURL))
	opts := &ListIDVsOptions{CommercialItemAcquisitionProcedures: []string{"A", "E"}}

	_, _ = c.ListIDVs(context.Background(), opts)
	assertPathContains(t, capturedURL, "/api/idvs/")
	assertQueryContains(t, capturedURL, map[string]string{"commercial_item_acquisition_procedures": "A|E"}, nil)

	_, _ = c.ListIDVAwards(context.Background(), "IDV-1", &ListContractsOptions{CommercialItemAcquisitionProcedures: []string{"A", "E"}})
	assertPathContains(t, capturedURL, "/api/idvs/IDV-1/awards/")
	assertQueryContains(t, capturedURL, map[string]string{"commercial_item_acquisition_procedures": "A|E"}, nil)

	_, _ = c.ListIDVChildIDVs(context.Background(), "IDV-1", opts)
	assertPathContains(t, capturedURL, "/api/idvs/IDV-1/idvs/")
	assertQueryContains(t, capturedURL, map[string]string{"commercial_item_acquisition_procedures": "A|E"}, nil)
}
