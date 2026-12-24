package tango

import (
	"context"
	"net/url"
	"testing"
)

var listDefaultShapes = map[string]string{
	"ListAgencyAwardingContracts":          ShapeContractsMinimal,
	"ListAgencyFundingContracts":           ShapeContractsMinimal,
	"ListAssistanceGrants":                 ShapeAssistanceAwardsMinimal,
	"ListContracts":                        ShapeContractsMinimal,
	"ListEntityContracts":                  ShapeContractsMinimal,
	"ListEntityIDVs":                       ShapeIDVsMinimal,
	"ListEntityOTAs":                       ShapeOTAsMinimal,
	"ListEntityOTIDVs":                     ShapeOTIDVsMinimal,
	"ListAssistanceOther":                  ShapeAssistanceAwardsMinimal,
	"ListIDVs":                             ShapeIDVsMinimal,
	"ListIDVAwards":                        ShapeContractsMinimal,
	"ListIDVChildIDVs":                     ShapeIDVsMinimal,
	"ListOTAs":                             ShapeOTAsMinimal,
	"ListOTIDVs":                           ShapeOTIDVsMinimal,
	"ListOTIDVAwards":                      ShapeContractsMinimal,
	"ListAssistanceListings":               "",
	"ListBudgetAccounts":                   ShapeBudgetAccountsMinimal,
	"ListBusinessTypes":                    "",
	"ListContractAppeals":                  ShapeContractAppealsMinimal,
	"ListContractSubawards":                ShapeSubawardsMinimal,
	"ListDepartments":                      "",
	"ListDibbsAwards":                      ShapeDibbsAwardsMinimal,
	"ListDibbsRfps":                        ShapeDibbsRfpsMinimal,
	"ListDibbsRfqs":                        ShapeDibbsRfqsMinimal,
	"ListEbuyRequests":                     ShapeEbuyRequestsMinimal,
	"ListEntities":                         ShapeEntitiesMinimal,
	"ListEntityLcats":                      "",
	"ListEntitySubawards":                  ShapeSubawardsMinimal,
	"ListExclusions":                       ShapeExclusionsMinimal,
	"ListFederalRegisterDocuments":         ShapeFederalRegisterMinimal,
	"ListForecasts":                        ShapeForecastsMinimal,
	"ListGrants":                           ShapeGrantsMinimal,
	"ListGsaElibraryContracts":             ShapeGsaElibraryContractsMinimal,
	"ListIDVLcats":                         "",
	"ListItDashboard":                      ShapeItdashboardInvestmentsMinimal,
	"ListMasSins":                          "",
	"ListNAICS":                            "",
	"ListAwardAnnouncements":               ShapeAwardAnnouncementsMinimal,
	"ListNotices":                          ShapeNoticesMinimal,
	"ListOffices":                          "",
	"ListOpportunities":                    ShapeOpportunitiesMinimal,
	"ListOrganizations":                    ShapeOrganizationsMinimal,
	"ListProtests":                         ShapeProtestsMinimal,
	"ListPSC":                              "",
	"ListSbirSolicitations":                ShapeSbirSolicitationsMinimal,
	"ListSbirTopics":                       ShapeSbirTopicsMinimal,
	"ListSledForecasts":                    ShapeSledForecastsMinimal,
	"ListSledOpportunities":                ShapeSledOpportunitiesMinimal,
	"ListSubawards":                        ShapeSubawardsMinimal,
	"ListSubgrants":                        ShapeSubgrantsMinimal,
	"ListAssistanceGrantSubgrants":         ShapeSubgrantsMinimal,
	"ListAssistanceLoanSubgrants":          ShapeSubgrantsMinimal,
	"ListAssistanceDirectPaymentSubgrants": ShapeSubgrantsMinimal,
	"ListAssistanceOtherSubgrants":         ShapeSubgrantsMinimal,
	"ListEntitySubgrants":                  ShapeSubgrantsMinimal,
	"ListVehicles":                         ShapeVehiclesMinimal,
	"ListVehicleAwardees":                  ShapeVehicleAwardeesMinimal,
	"ListVehicleOrders":                    ShapeVehicleOrdersMinimal,
}

func TestListsSendDefaultLimitAndShape(t *testing.T) {
	calls := pagedCalls()
	if len(calls) != len(listDefaultShapes) {
		t.Fatalf("pagedCalls has %d routes, listDefaultShapes %d", len(calls), len(listDefaultShapes))
	}
	for _, pc := range calls {
		t.Run(pc.name, func(t *testing.T) {
			want, ok := listDefaultShapes[pc.name]
			if !ok {
				t.Fatalf("no default shape listed for %s", pc.name)
			}
			var q url.Values
			c, _ := newTestClient(t, captureQuery(&q))
			_ = pc.call(c, ListOptions{})
			if q.Get("limit") != "25" || q.Get("shape") != want || (want == "" && q.Has("shape")) {
				t.Errorf("sent %q, want limit=25 and shape %q", q.Encode(), want)
			}
			_ = pc.call(c, ListOptions{Limit: 3, Shape: "a,b"})
			if q.Get("limit") != "3" || q.Get("shape") != "a,b" {
				t.Errorf("caller's limit and shape lost: %q", q.Encode())
			}
			_ = pc.call(c, ListOptions{ServerDefaultShape: true})
			if q.Has("shape") {
				t.Errorf("ServerDefaultShape sent %q", q.Encode())
			}
			if err := pc.call(c, ListOptions{Shape: "a", ServerDefaultShape: true}); !isValidationError(err) {
				t.Errorf("Shape with ServerDefaultShape returned %v, want *ValidationError", err)
			}
		})
	}
}

var getDefaultShapes = map[string]string{
	"GetAgency":                  "",
	"GetAssistanceListing":       "",
	"GetBusinessType":            "",
	"GetMasSin":                  "",
	"GetNAICS":                   "",
	"GetOrganization":            ShapeOrganizationsMinimal,
	"GetPSC":                     "",
	"GetAssistanceGrant":         ShapeAssistanceAwardsMinimal,
	"GetAssistanceLoan":          ShapeAssistanceAwardsMinimal,
	"GetAssistanceDirectPayment": ShapeAssistanceAwardsMinimal,
	"GetAssistanceOther":         ShapeAssistanceAwardsMinimal,
	"GetBudgetAccount":           ShapeBudgetAccountsMinimal,
	"GetContractAppeal":          ShapeContractAppealsComprehensive,
	"GetContract":                ShapeContractsMinimal,
	"GetDibbsAward":              ShapeDibbsAwardsMinimal,
	"GetDibbsRfp":                ShapeDibbsRfpsMinimal,
	"GetDibbsRfq":                ShapeDibbsRfqsMinimal,
	"GetEbuyRequest":             ShapeEbuyRequestsComprehensive,
	"GetEntity":                  ShapeEntitiesComprehensive,
	"GetExclusion":               ShapeExclusionsMinimal,
	"GetFederalRegisterDocument": ShapeFederalRegisterComprehensive,
	"GetForecast":                ShapeForecastsMinimal,
	"GetGrant":                   ShapeGrantsMinimal,
	"GetGsaElibraryContract":     ShapeGsaElibraryContractsMinimal,
	"GetIDV":                     ShapeIDVsComprehensive,
	"GetItDashboard":             ShapeItdashboardInvestmentsComprehensive,
	"GetAwardAnnouncement":       ShapeAwardAnnouncementsComprehensive,
	"GetNotice":                  ShapeNoticesMinimal,
	"GetOffice":                  "",
	"GetDepartment":              "",
	"GetOpportunity":             ShapeOpportunitiesMinimal,
	"GetOTA":                     ShapeOTAsMinimal,
	"GetOTIDV":                   ShapeOTIDVsMinimal,
	"GetProtest":                 ShapeProtestsMinimal,
	"GetSbirSolicitation":        ShapeSbirSolicitationsMinimal,
	"GetSbirTopic":               ShapeSbirTopicsMinimal,
	"GetSledForecast":            ShapeSledForecastsComprehensive,
	"GetSledOpportunity":         ShapeSledOpportunitiesComprehensive,
	"GetSubaward":                ShapeSubawardsMinimal,
	"GetSubgrant":                ShapeSubgrantsMinimal,
	"GetVehicle":                 ShapeVehiclesComprehensive,
}

func TestShapedGetsSendDefaultShape(t *testing.T) {
	gets := shapedGets()
	if len(gets) != len(getDefaultShapes) {
		t.Fatalf("shapedGets has %d routes, getDefaultShapes %d", len(gets), len(getDefaultShapes))
	}
	for _, g := range gets {
		t.Run(g.name, func(t *testing.T) {
			want, ok := getDefaultShapes[g.name]
			if !ok {
				t.Fatalf("no default shape listed for %s", g.name)
			}
			var q url.Values
			c, _ := newTestClient(t, captureQuery(&q))
			_ = g.call(c, nil)
			if q.Get("shape") != want || (want == "" && q.Has("shape")) {
				t.Errorf("nil opts sent %q, want shape %q", q.Encode(), want)
			}
			if q.Has("limit") {
				t.Errorf("detail GET sent limit: %q", q.Encode())
			}
			_ = g.call(c, &GetEntityOptions{ServerDefaultShape: true})
			if q.Has("shape") {
				t.Errorf("ServerDefaultShape sent %q", q.Encode())
			}
			if err := g.call(c, &GetEntityOptions{Shape: "a", ServerDefaultShape: true}); !isValidationError(err) {
				t.Errorf("Shape with ServerDefaultShape returned %v, want *ValidationError", err)
			}
		})
	}
}

func TestEbuyDefaultShapesNameTheCUIFields(t *testing.T) {
	for name, shape := range map[string]string{"list": ShapeEbuyRequestsMinimal, "detail": ShapeEbuyRequestsComprehensive} {
		if _, ok := parseShape(t, shape)["contains_cui"]; !ok {
			t.Errorf("%s shape omits contains_cui", name)
		}
	}
	attachments := parseShape(t, ShapeEbuyRequestsComprehensive)["attachments"]
	for _, leaf := range []string{"cui_status", "cui_marking"} {
		if _, ok := attachments[leaf]; !ok {
			t.Errorf("detail shape's attachments omit %s", leaf)
		}
	}
}

func TestItDashboardDefaultShapesRequestOrganization(t *testing.T) {
	for name, shape := range map[string]string{"list": ShapeItdashboardInvestmentsMinimal, "detail": ShapeItdashboardInvestmentsComprehensive} {
		org, ok := parseShape(t, shape)["organization"]
		if !ok {
			t.Errorf("%s shape omits organization", name)
			continue
		}
		if _, all := org["*"]; !all || len(org) != 1 {
			t.Errorf("%s shape requests organization(%v), want organization(*)", name, org)
		}
	}
}

func TestPageOnlyListsSendTheirDefaultLimit(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		limit string
		call  func(c *Client)
	}{
		{"ListAgencies", "25", func(c *Client) { _, _ = c.ListAgencies(ctx, nil) }},
		{"ListAssistanceGrantTransactions", "100", func(c *Client) { _, _ = c.ListAssistanceGrantTransactions(ctx, "K", nil) }},
		{"ListAssistanceGrantListings", "10", func(c *Client) { _, _ = c.ListAssistanceGrantListings(ctx, "K", nil) }},
		{"ListContractTransactions", "100", func(c *Client) { _, _ = c.ListContractTransactions(ctx, "K", nil) }},
		{"ListIDVTransactions", "100", func(c *Client) { _, _ = c.ListIDVTransactions(ctx, "K", nil) }},
		{"GetBudgetAccountQuarters", "25", func(c *Client) { _, _ = c.GetBudgetAccountQuarters(ctx, "1", nil) }},
		{"GetBudgetAccountRecipients", "25", func(c *Client) { _, _ = c.GetBudgetAccountRecipients(ctx, "1", nil) }},
		{"GetEntityBudgetFlows", "25", func(c *Client) { _, _ = c.GetEntityBudgetFlows(ctx, "UEI1", nil) }},
		{"ListSledOpportunityRevisions", "25", func(c *Client) { _, _ = c.ListSledOpportunityRevisions(ctx, "O", nil) }},
		{"ListWebhookEndpoints", "25", func(c *Client) { _, _ = c.ListWebhookEndpoints(ctx, nil) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var q url.Values
			c, _ := newTestClient(t, captureQuery(&q))
			tc.call(c)
			if q.Get("limit") != tc.limit || len(q) != 1 {
				t.Errorf("sent %q, want only limit=%s", q.Encode(), tc.limit)
			}
		})
	}
}

func TestWebhookAlertsSendNoDefaultPageSize(t *testing.T) {
	var q url.Values
	c, _ := newTestClient(t, captureQuery(&q))
	_, _ = c.ListWebhookAlerts(context.Background(), nil)
	if len(q) != 0 {
		t.Errorf("sent %q, want no query", q.Encode())
	}
}
