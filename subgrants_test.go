package tango

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"
)

func TestSubgrantRoutesBuildPaths(t *testing.T) {
	ctx := context.Background()
	cases := map[string]func(c *Client){
		"/api/assistance/subgrants/":                 func(c *Client) { _, _ = c.ListSubgrants(ctx, nil) },
		"/api/assistance/subgrants/0b6c-uuid/":       func(c *Client) { _, _ = c.GetSubgrant(ctx, "0b6c-uuid", nil) },
		"/api/assistance/grants/ASST%20G/subgrants/": func(c *Client) { _, _ = c.ListAssistanceGrantSubgrants(ctx, "ASST G", nil) },
		"/api/assistance/loans/ASST_L/subgrants/":    func(c *Client) { _, _ = c.ListAssistanceLoanSubgrants(ctx, "ASST_L", nil) },
		"/api/assistance/direct_payments/ASST_D/subgrants/": func(c *Client) {
			_, _ = c.ListAssistanceDirectPaymentSubgrants(ctx, "ASST_D", nil)
		},
		"/api/assistance/other/ASST_O/subgrants/": func(c *Client) { _, _ = c.ListAssistanceOtherSubgrants(ctx, "ASST_O", nil) },
		"/api/entities/UEI123456789/subgrants/":   func(c *Client) { _, _ = c.ListEntitySubgrants(ctx, "UEI123456789", nil) },
	}
	for want, call := range cases {
		t.Run(want, func(t *testing.T) {
			var path string
			c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				path = r.URL.EscapedPath()
				w.Write([]byte(`{"count":0,"results":[]}`))
			})
			call(c)
			if path != want {
				t.Errorf("path = %q, want %q", path, want)
			}
		})
	}
}

func TestListSubgrantsSendsEveryFilter(t *testing.T) {
	var q url.Values
	c, _ := newTestClient(t, captureQuery(&q))
	_, err := c.ListSubgrants(context.Background(), &ListSubgrantsOptions{
		ListOptions:          ListOptions{Page: 2, Limit: 50, Flat: true, Joiner: "__"},
		AssistanceListing:    "12.300",
		AwardKey:             "ASST_NON_1",
		FAIN:                 "N00014",
		FiscalYear:           "2025",
		FiscalYearGte:        "2024",
		FiscalYearLte:        "2026",
		IncludeRetired:       boolPtr(true),
		Key:                  "k1|k2",
		PrimeAssistanceGroup: "grant|loan",
		PrimeUEI:             "PRIME1234567",
		Recipient:            "acme",
		SubUEI:               "SUB123456789",
		Ordering:             "-last_modified_date",
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	want := url.Values{}
	for k, v := range map[string]string{
		"page": "2", "limit": "50", "shape": ShapeSubgrantsMinimal, "flat": "true", "joiner": "__",
		"assistance_listing": "12.300", "award_key": "ASST_NON_1", "fain": "N00014",
		"fiscal_year": "2025", "fiscal_year_gte": "2024", "fiscal_year_lte": "2026",
		"include_retired": "true", "key": "k1|k2", "prime_assistance_group": "grant|loan",
		"prime_uei": "PRIME1234567", "recipient": "acme", "sub_uei": "SUB123456789",
		"ordering": "-last_modified_date",
	} {
		want.Set(k, v)
	}
	if q.Encode() != want.Encode() {
		t.Errorf("query =\n %s\nwant\n %s", q.Encode(), want.Encode())
	}
}

func TestSubgrantRoutesRequireTheirKey(t *testing.T) {
	ctx := context.Background()
	c := NewClient(WithAPIKey("k"), WithBaseURL("http://localhost:0"), WithRetries(0))
	calls := map[string]func() error{
		"GetSubgrant":                          func() error { _, err := c.GetSubgrant(ctx, "", nil); return err },
		"ListAssistanceGrantSubgrants":         func() error { _, err := c.ListAssistanceGrantSubgrants(ctx, "", nil); return err },
		"ListAssistanceLoanSubgrants":          func() error { _, err := c.ListAssistanceLoanSubgrants(ctx, "", nil); return err },
		"ListAssistanceDirectPaymentSubgrants": func() error { _, err := c.ListAssistanceDirectPaymentSubgrants(ctx, "", nil); return err },
		"ListAssistanceOtherSubgrants":         func() error { _, err := c.ListAssistanceOtherSubgrants(ctx, "", nil); return err },
		"ListEntitySubgrants":                  func() error { _, err := c.ListEntitySubgrants(ctx, "", nil); return err },
	}
	for name, call := range calls {
		var ve *ValidationError
		if err := call(); !errors.As(err, &ve) {
			t.Errorf("%s: expected *ValidationError, got %T: %v", name, err, err)
		}
	}
}
