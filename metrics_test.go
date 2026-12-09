package tango

import (
	"context"
	"errors"
	"net/url"
	"testing"
)

func TestGetNAICSMetricsRequiresCode(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.GetNAICSMetrics(context.Background(), "", 12, "month", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty code, got %T: %v", err, err)
	}
}

func TestGetNAICSMetricsRequiresPositiveMonths(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.GetNAICSMetrics(context.Background(), "541512", 0, "month", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for months=0, got %T: %v", err, err)
	}
}

func TestGetNAICSMetricsRequiresPeriodGrouping(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.GetNAICSMetrics(context.Background(), "541512", 12, "", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty periodGrouping, got %T: %v", err, err)
	}
}

func TestGetNAICSMetricsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLRecordHandler(&capturedURL))
	_, _ = c.GetNAICSMetrics(context.Background(), "541512", 12, "month", nil)
	assertPathContains(t, capturedURL, "/api/naics/541512/metrics/12/month/")
}

func TestGetPSCMetricsRequiresCode(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.GetPSCMetrics(context.Background(), "", 6, "quarter", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestGetPSCMetricsRequiresPositiveMonths(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.GetPSCMetrics(context.Background(), "D302", -1, "month", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestGetPSCMetricsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLRecordHandler(&capturedURL))
	_, _ = c.GetPSCMetrics(context.Background(), "D302", 24, "year", nil)
	assertPathContains(t, capturedURL, "/api/psc/D302/metrics/24/year/")
}

func TestGetEntityMetricsRequiresUEI(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.GetEntityMetrics(context.Background(), "", 12, "month", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
}

func TestGetEntityMetricsBuildsPath(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLRecordHandler(&capturedURL))
	_, _ = c.GetEntityMetrics(context.Background(), "UEI12345", 6, "quarter", nil)
	assertPathContains(t, capturedURL, "/api/entities/UEI12345/metrics/6/quarter/")
}

func TestListMetricsDispatchesToNAICS(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLRecordHandler(&capturedURL))
	_, _ = c.ListMetrics(context.Background(), ListMetricsOptions{
		OwnerType:      MetricsOwnerNAICS,
		OwnerID:        "541512",
		Months:         12,
		PeriodGrouping: "month",
	})
	assertPathContains(t, capturedURL, "/api/naics/541512/metrics/")
}

func TestListMetricsDispatchesToPSC(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLRecordHandler(&capturedURL))
	_, _ = c.ListMetrics(context.Background(), ListMetricsOptions{
		OwnerType:      MetricsOwnerPSC,
		OwnerID:        "D302",
		Months:         6,
		PeriodGrouping: "quarter",
	})
	assertPathContains(t, capturedURL, "/api/psc/D302/metrics/")
}

func TestListMetricsDispatchesToEntity(t *testing.T) {
	var capturedURL string
	c, _ := newTestClient(t, captureURLRecordHandler(&capturedURL))
	_, _ = c.ListMetrics(context.Background(), ListMetricsOptions{
		OwnerType:      MetricsOwnerEntity,
		OwnerID:        "UEI99999",
		Months:         24,
		PeriodGrouping: "year",
	})
	assertPathContains(t, capturedURL, "/api/entities/UEI99999/metrics/")
}

func TestListMetricsRequiresOwnerID(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.ListMetrics(context.Background(), ListMetricsOptions{
		OwnerType:      MetricsOwnerNAICS,
		Months:         12,
		PeriodGrouping: "month",
	})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty OwnerID, got %T: %v", err, err)
	}
}

func TestListMetricsRequiresPositiveMonths(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.ListMetrics(context.Background(), ListMetricsOptions{
		OwnerType:      MetricsOwnerNAICS,
		OwnerID:        "541512",
		Months:         0,
		PeriodGrouping: "month",
	})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for Months=0, got %T: %v", err, err)
	}
}

func TestListMetricsRequiresPeriodGrouping(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.ListMetrics(context.Background(), ListMetricsOptions{
		OwnerType: MetricsOwnerNAICS,
		OwnerID:   "541512",
		Months:    12,
	})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for empty PeriodGrouping, got %T: %v", err, err)
	}
}

func TestListMetricsUnknownOwnerType(t *testing.T) {
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	_, err := c.ListMetrics(context.Background(), ListMetricsOptions{
		OwnerType:      "bogus",
		OwnerID:        "123",
		Months:         12,
		PeriodGrouping: "month",
	})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError for unknown OwnerType, got %T: %v", err, err)
	}
}

func TestMetricsOptionsWireFormat(t *testing.T) {
	ctx := context.Background()
	opts := &MetricsOptions{FiscalYear: true, GroupBy: []string{"agency", "department"}, Rolling: true}
	calls := map[string]func(c *Client){
		"GetNAICSMetrics":  func(c *Client) { _, _ = c.GetNAICSMetrics(ctx, "541512", 12, "month", opts) },
		"GetPSCMetrics":    func(c *Client) { _, _ = c.GetPSCMetrics(ctx, "D302", 12, "month", opts) },
		"GetEntityMetrics": func(c *Client) { _, _ = c.GetEntityMetrics(ctx, "UEI1", 12, "month", opts) },
		"ListMetrics": func(c *Client) {
			_, _ = c.ListMetrics(ctx, ListMetricsOptions{OwnerType: MetricsOwnerPSC, OwnerID: "D302", Months: 12, PeriodGrouping: "month", FiscalYear: true, GroupBy: []string{"agency", "department"}, Rolling: true})
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			var q url.Values
			c, _ := newTestClient(t, captureQuery(&q))
			call(c)
			if q.Get("fiscal_year") != "true" || q.Get("group_by") != "agency,department" || q.Get("rolling") != "true" {
				t.Errorf("sent %q", q.Encode())
			}
		})
	}
}

func TestMetricsNilOptionsSendNoQuery(t *testing.T) {
	var captured string
	c, _ := newTestClient(t, captureURLRecordHandler(&captured))
	_, _ = c.GetNAICSMetrics(context.Background(), "541512", 12, "month", nil)
	if captured != "/api/naics/541512/metrics/12/month/" {
		t.Errorf("URL = %q, want no query", captured)
	}
}
