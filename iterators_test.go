package tango

import (
	"context"
	"net/http"
	"net/url"
	"sync"
	"testing"
)

type iterCase struct {
	name   string
	cursor bool
	run    func(c *Client) (int, error)
}

func drain[T any](it *Iterator[T]) (int, error) {
	n := 0
	for it.Next() {
		n++
	}
	return n, it.Err()
}

func iterCases() []iterCase {
	ctx := context.Background()
	lo := ListOptions{Limit: 7}
	return []iterCase{
		{"IterateAgencies", false, func(c *Client) (int, error) {
			return drain(c.IterateAgencies(ctx, &ListAgenciesOptions{ListOptions: ListOptions{Limit: 7}}))
		}},
		{"IterateAgencyAwardingContracts", true, func(c *Client) (int, error) {
			return drain(c.IterateAgencyAwardingContracts(ctx, "9700", &AgencyContractsOptions{ListOptions: lo}))
		}},
		{"IterateAgencyFundingContracts", true, func(c *Client) (int, error) {
			return drain(c.IterateAgencyFundingContracts(ctx, "9700", &AgencyContractsOptions{ListOptions: lo}))
		}},
		{"IterateAssistanceDirectPaymentListings", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceDirectPaymentListings(ctx, "K", &PageOptions{Limit: 7}))
		}},
		{"IterateAssistanceDirectPaymentTransactions", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceDirectPaymentTransactions(ctx, "K", &PageOptions{Limit: 7}))
		}},
		{"IterateAssistanceGrantListings", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceGrantListings(ctx, "K", &PageOptions{Limit: 7}))
		}},
		{"IterateAssistanceGrantTransactions", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceGrantTransactions(ctx, "K", &PageOptions{Limit: 7}))
		}},
		{"IterateAssistanceLoanListings", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceLoanListings(ctx, "K", &PageOptions{Limit: 7}))
		}},
		{"IterateAssistanceLoanTransactions", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceLoanTransactions(ctx, "K", &PageOptions{Limit: 7}))
		}},
		{"IterateAssistanceOtherListings", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceOtherListings(ctx, "K", &PageOptions{Limit: 7}))
		}},
		{"IterateAssistanceOtherTransactions", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceOtherTransactions(ctx, "K", &PageOptions{Limit: 7}))
		}},
		{"IterateAssistanceListings", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceListings(ctx, &lo))
		}},
		{"IterateBudgetAccountQuarters", false, func(c *Client) (int, error) {
			return drain(c.IterateBudgetAccountQuarters(ctx, "1", &BudgetAccountQuartersOptions{PageOptions: PageOptions{Limit: 7}}))
		}},
		{"IterateBudgetAccountRecipients", false, func(c *Client) (int, error) {
			return drain(c.IterateBudgetAccountRecipients(ctx, "1", &BudgetAccountRecipientsOptions{PageOptions: PageOptions{Limit: 7}}))
		}},
		{"IterateBusinessTypes", false, func(c *Client) (int, error) {
			return drain(c.IterateBusinessTypes(ctx, &lo))
		}},
		{"IterateContractSubawards", false, func(c *Client) (int, error) {
			return drain(c.IterateContractSubawards(ctx, "K", &EntitySubawardsOptions{ListOptions: lo}))
		}},
		{"IterateContractTransactions", false, func(c *Client) (int, error) {
			return drain(c.IterateContractTransactions(ctx, "K", &PageOptions{Limit: 7}))
		}},
		{"IterateDepartments", false, func(c *Client) (int, error) {
			return drain(c.IterateDepartments(ctx, &lo))
		}},
		{"IterateEntityBudgetFlows", false, func(c *Client) (int, error) {
			return drain(c.IterateEntityBudgetFlows(ctx, "UEI1", &EntityBudgetFlowsOptions{PageOptions: PageOptions{Limit: 7}}))
		}},
		{"IterateEntityContracts", true, func(c *Client) (int, error) {
			return drain(c.IterateEntityContracts(ctx, "UEI1", &EntitySubresourceOptions{ListOptions: lo}))
		}},
		{"IterateEntityIDVs", true, func(c *Client) (int, error) {
			return drain(c.IterateEntityIDVs(ctx, "UEI1", &EntitySubresourceOptions{ListOptions: lo}))
		}},
		{"IterateEntityOTAs", true, func(c *Client) (int, error) {
			return drain(c.IterateEntityOTAs(ctx, "UEI1", &EntitySubresourceOptions{ListOptions: lo}))
		}},
		{"IterateEntityOTIDVs", true, func(c *Client) (int, error) {
			return drain(c.IterateEntityOTIDVs(ctx, "UEI1", &EntitySubresourceOptions{ListOptions: lo}))
		}},
		{"IterateEntityLcats", false, func(c *Client) (int, error) {
			return drain(c.IterateEntityLcats(ctx, "UEI1", &EntityLcatsOptions{ListOptions: lo}))
		}},
		{"IterateEntitySubawards", false, func(c *Client) (int, error) {
			return drain(c.IterateEntitySubawards(ctx, "UEI1", &EntitySubawardsOptions{ListOptions: lo}))
		}},
		{"IterateIDVAwards", true, func(c *Client) (int, error) {
			return drain(c.IterateIDVAwards(ctx, "K", &ListContractsOptions{ListOptions: lo}))
		}},
		{"IterateIDVChildIDVs", true, func(c *Client) (int, error) {
			return drain(c.IterateIDVChildIDVs(ctx, "K", &ListIDVsOptions{ListOptions: lo}))
		}},
		{"IterateIDVLcats", false, func(c *Client) (int, error) {
			return drain(c.IterateIDVLcats(ctx, "K", &EntityLcatsOptions{ListOptions: lo}))
		}},
		{"IterateIDVTransactions", false, func(c *Client) (int, error) {
			return drain(c.IterateIDVTransactions(ctx, "K", &PageOptions{Limit: 7}))
		}},
		{"IterateMasSins", false, func(c *Client) (int, error) {
			return drain(c.IterateMasSins(ctx, &ListMasSinsOptions{ListOptions: lo}))
		}},
		{"IterateNAICS", false, func(c *Client) (int, error) {
			return drain(c.IterateNAICS(ctx, &ListNAICSOptions{ListOptions: lo}))
		}},
		{"IterateOffices", false, func(c *Client) (int, error) {
			return drain(c.IterateOffices(ctx, &ListOfficesOptions{ListOptions: lo}))
		}},
		{"IterateOrganizations", false, func(c *Client) (int, error) {
			return drain(c.IterateOrganizations(ctx, &ListOrganizationsOptions{ListOptions: lo}))
		}},
		{"IteratePSC", false, func(c *Client) (int, error) {
			return drain(c.IteratePSC(ctx, &ListPSCOptions{ListOptions: lo}))
		}},
		{"IterateSledOpportunityRevisions", false, func(c *Client) (int, error) {
			return drain(c.IterateSledOpportunityRevisions(ctx, "O", &ListSledOpportunityRevisionsOptions{PageOptions: PageOptions{Limit: 7}}))
		}},
		{"IterateSubawards", false, func(c *Client) (int, error) {
			return drain(c.IterateSubawards(ctx, &ListSubawardsOptions{ListOptions: lo}))
		}},
		{"IterateSubgrants", false, func(c *Client) (int, error) {
			return drain(c.IterateSubgrants(ctx, &ListSubgrantsOptions{ListOptions: lo}))
		}},
		{"IterateAssistanceGrantSubgrants", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceGrantSubgrants(ctx, "K", &ListSubgrantsOptions{ListOptions: lo}))
		}},
		{"IterateAssistanceLoanSubgrants", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceLoanSubgrants(ctx, "K", &ListSubgrantsOptions{ListOptions: lo}))
		}},
		{"IterateAssistanceDirectPaymentSubgrants", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceDirectPaymentSubgrants(ctx, "K", &ListSubgrantsOptions{ListOptions: lo}))
		}},
		{"IterateAssistanceOtherSubgrants", false, func(c *Client) (int, error) {
			return drain(c.IterateAssistanceOtherSubgrants(ctx, "K", &ListSubgrantsOptions{ListOptions: lo}))
		}},
		{"IterateEntitySubgrants", false, func(c *Client) (int, error) {
			return drain(c.IterateEntitySubgrants(ctx, "UEI1", &ListSubgrantsOptions{ListOptions: lo}))
		}},
		{"IterateVehicleAwardees", false, func(c *Client) (int, error) {
			return drain(c.IterateVehicleAwardees(ctx, "V", &ListVehicleAwardeesOptions{ListOptions: lo}))
		}},
		{"IterateVehicleOrders", false, func(c *Client) (int, error) {
			return drain(c.IterateVehicleOrders(ctx, "V", &ListVehicleOrdersOptions{ListOptions: lo}))
		}},
		{"IterateWebhookEndpoints", false, func(c *Client) (int, error) {
			return drain(c.IterateWebhookEndpoints(ctx, &PageOptions{Limit: 7}))
		}},
	}
}

func twoPageServer(t *testing.T, cursor bool, sizeParam string) (*Client, *[]url.Values) {
	t.Helper()
	var mu sync.Mutex
	seen := []url.Values{}
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.URL.Query())
		first := len(seen) == 1
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if !first {
			w.Write([]byte(`{"count":2,"next":null,"results":[{"n":2}]}`))
			return
		}
		next := "http://example" + r.URL.Path + "?" + sizeParam + "=7&page=2"
		if cursor {
			next = "http://example" + r.URL.Path + "?" + sizeParam + "=7&cursor=c2"
		}
		w.Write([]byte(`{"count":2,"next":"` + next + `","results":[{"n":1}]}`))
	})
	return c, &seen
}

func TestNewIteratorsFollowNextAndKeepOptions(t *testing.T) {
	for _, tc := range iterCases() {
		t.Run(tc.name, func(t *testing.T) {
			c, seen := twoPageServer(t, tc.cursor, "limit")
			n, err := tc.run(c)
			if err != nil {
				t.Fatalf("unexpected: %v", err)
			}
			if n != 2 || len(*seen) != 2 {
				t.Fatalf("yielded %d items over %d requests, want 2 over 2", n, len(*seen))
			}
			second := (*seen)[1]
			if second.Get("limit") != "7" {
				t.Errorf("second request dropped limit: %q", second.Encode())
			}
			if tc.cursor {
				if second.Get("cursor") != "c2" || second.Has("page") {
					t.Errorf("second request sent %q, want cursor=c2 and no page", second.Encode())
				}
			} else if second.Get("page") != "2" || second.Has("cursor") {
				t.Errorf("second request sent %q, want page=2 and no cursor", second.Encode())
			}
		})
	}
}

func TestIterateWebhookAlertsPagesWithPageSize(t *testing.T) {
	c, seen := twoPageServer(t, false, "page_size")
	n, err := drain(c.IterateWebhookAlerts(context.Background(), &ListWebhookAlertsOptions{PageSize: 7}))
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if n != 2 || len(*seen) != 2 {
		t.Fatalf("yielded %d items over %d requests, want 2 over 2", n, len(*seen))
	}
	if second := (*seen)[1]; second.Get("page") != "2" || second.Get("page_size") != "7" || second.Has("limit") {
		t.Errorf("second request sent %q, want page=2 and page_size=7", second.Encode())
	}
}
