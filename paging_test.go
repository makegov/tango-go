package tango

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

type pagedCall struct {
	name   string
	cursor bool
	call   func(c *Client, lo ListOptions) error
}

func pagedCalls() []pagedCall {
	ctx := context.Background()
	return []pagedCall{
		{"ListAgencyAwardingContracts", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListAgencyAwardingContracts(ctx, "9700", &AgencyContractsOptions{ListOptions: lo})
			return err
		}},
		{"ListAgencyFundingContracts", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListAgencyFundingContracts(ctx, "9700", &AgencyContractsOptions{ListOptions: lo})
			return err
		}},
		{"ListAssistanceGrants", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListAssistanceGrants(ctx, &ListAssistanceAwardsOptions{ListOptions: lo})
			return err
		}},
		{"ListContracts", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListContracts(ctx, &ListContractsOptions{ListOptions: lo})
			return err
		}},
		{"ListEntityContracts", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListEntityContracts(ctx, "UEI1", &EntitySubresourceOptions{ListOptions: lo})
			return err
		}},
		{"ListEntityIDVs", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListEntityIDVs(ctx, "UEI1", &EntitySubresourceOptions{ListOptions: lo})
			return err
		}},
		{"ListEntityOTAs", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListEntityOTAs(ctx, "UEI1", &EntitySubresourceOptions{ListOptions: lo})
			return err
		}},
		{"ListEntityOTIDVs", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListEntityOTIDVs(ctx, "UEI1", &EntitySubresourceOptions{ListOptions: lo})
			return err
		}},
		{"ListAssistanceOther", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListAssistanceOther(ctx, &ListAssistanceAwardsOptions{ListOptions: lo})
			return err
		}},
		{"ListIDVs", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListIDVs(ctx, &ListIDVsOptions{ListOptions: lo})
			return err
		}},
		{"ListIDVAwards", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListIDVAwards(ctx, "K", &ListContractsOptions{ListOptions: lo})
			return err
		}},
		{"ListIDVChildIDVs", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListIDVChildIDVs(ctx, "K", &ListIDVsOptions{ListOptions: lo})
			return err
		}},
		{"ListOTAs", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListOTAs(ctx, &ListOTAsOptions{ListOptions: lo})
			return err
		}},
		{"ListOTIDVs", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListOTIDVs(ctx, &ListOTIDVsOptions{ListOptions: lo})
			return err
		}},
		{"ListOTIDVAwards", true, func(c *Client, lo ListOptions) error {
			_, err := c.ListOTIDVAwards(ctx, "K", &ListOTIDVAwardsOptions{ListOptions: lo})
			return err
		}},
		{"ListAssistanceListings", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListAssistanceListings(ctx, &lo)
			return err
		}},
		{"ListBudgetAccounts", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListBudgetAccounts(ctx, &ListBudgetAccountsOptions{ListOptions: lo})
			return err
		}},
		{"ListBusinessTypes", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListBusinessTypes(ctx, &lo)
			return err
		}},
		{"ListContractAppeals", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListContractAppeals(ctx, &ListContractAppealsOptions{ListOptions: lo})
			return err
		}},
		{"ListContractSubawards", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListContractSubawards(ctx, "K", &EntitySubawardsOptions{ListOptions: lo})
			return err
		}},
		{"ListDepartments", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListDepartments(ctx, &lo)
			return err
		}},
		{"ListDibbsAwards", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListDibbsAwards(ctx, &ListDibbsAwardsOptions{ListOptions: lo})
			return err
		}},
		{"ListDibbsRfps", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListDibbsRfps(ctx, &ListDibbsRfpsOptions{ListOptions: lo})
			return err
		}},
		{"ListDibbsRfqs", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListDibbsRfqs(ctx, &ListDibbsRfqsOptions{ListOptions: lo})
			return err
		}},
		{"ListEbuyRequests", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListEbuyRequests(ctx, &ListEbuyRequestsOptions{ListOptions: lo})
			return err
		}},
		{"ListEntities", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListEntities(ctx, &ListEntitiesOptions{ListOptions: lo})
			return err
		}},
		{"ListEntityLcats", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListEntityLcats(ctx, "UEI1", &EntityLcatsOptions{ListOptions: lo})
			return err
		}},
		{"ListEntitySubawards", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListEntitySubawards(ctx, "UEI1", &EntitySubawardsOptions{ListOptions: lo})
			return err
		}},
		{"ListExclusions", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListExclusions(ctx, &ListExclusionsOptions{ListOptions: lo})
			return err
		}},
		{"ListFederalRegisterDocuments", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListFederalRegisterDocuments(ctx, &ListFederalRegisterDocumentsOptions{ListOptions: lo})
			return err
		}},
		{"ListForecasts", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListForecasts(ctx, &ListForecastsOptions{ListOptions: lo})
			return err
		}},
		{"ListGrants", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListGrants(ctx, &ListGrantsOptions{ListOptions: lo})
			return err
		}},
		{"ListGsaElibraryContracts", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListGsaElibraryContracts(ctx, &ListGsaElibraryContractsOptions{ListOptions: lo})
			return err
		}},
		{"ListIDVLcats", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListIDVLcats(ctx, "K", &EntityLcatsOptions{ListOptions: lo})
			return err
		}},
		{"ListItDashboard", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListItDashboard(ctx, &ListItDashboardOptions{ListOptions: lo})
			return err
		}},
		{"ListMasSins", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListMasSins(ctx, &ListMasSinsOptions{ListOptions: lo})
			return err
		}},
		{"ListNAICS", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListNAICS(ctx, &ListNAICSOptions{ListOptions: lo})
			return err
		}},
		{"ListAwardAnnouncements", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListAwardAnnouncements(ctx, &ListAwardAnnouncementsOptions{ListOptions: lo})
			return err
		}},
		{"ListNotices", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListNotices(ctx, &ListNoticesOptions{ListOptions: lo})
			return err
		}},
		{"ListOffices", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListOffices(ctx, &ListOfficesOptions{ListOptions: lo})
			return err
		}},
		{"ListOpportunities", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListOpportunities(ctx, &ListOpportunitiesOptions{ListOptions: lo})
			return err
		}},
		{"ListOrganizations", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListOrganizations(ctx, &ListOrganizationsOptions{ListOptions: lo})
			return err
		}},
		{"ListProtests", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListProtests(ctx, &ListProtestsOptions{ListOptions: lo})
			return err
		}},
		{"ListPSC", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListPSC(ctx, &ListPSCOptions{ListOptions: lo})
			return err
		}},
		{"ListSbirSolicitations", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListSbirSolicitations(ctx, &ListSbirSolicitationsOptions{ListOptions: lo})
			return err
		}},
		{"ListSbirTopics", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListSbirTopics(ctx, &ListSbirTopicsOptions{ListOptions: lo})
			return err
		}},
		{"ListSledForecasts", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListSledForecasts(ctx, &ListSledForecastsOptions{ListOptions: lo})
			return err
		}},
		{"ListSledOpportunities", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListSledOpportunities(ctx, &ListSledOpportunitiesOptions{ListOptions: lo})
			return err
		}},
		{"ListSubawards", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListSubawards(ctx, &ListSubawardsOptions{ListOptions: lo})
			return err
		}},
		{"ListSubgrants", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListSubgrants(ctx, &ListSubgrantsOptions{ListOptions: lo})
			return err
		}},
		{"ListAssistanceGrantSubgrants", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListAssistanceGrantSubgrants(ctx, "K", &ListSubgrantsOptions{ListOptions: lo})
			return err
		}},
		{"ListAssistanceLoanSubgrants", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListAssistanceLoanSubgrants(ctx, "K", &ListSubgrantsOptions{ListOptions: lo})
			return err
		}},
		{"ListAssistanceDirectPaymentSubgrants", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListAssistanceDirectPaymentSubgrants(ctx, "K", &ListSubgrantsOptions{ListOptions: lo})
			return err
		}},
		{"ListAssistanceOtherSubgrants", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListAssistanceOtherSubgrants(ctx, "K", &ListSubgrantsOptions{ListOptions: lo})
			return err
		}},
		{"ListEntitySubgrants", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListEntitySubgrants(ctx, "UEI1", &ListSubgrantsOptions{ListOptions: lo})
			return err
		}},
		{"ListVehicles", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListVehicles(ctx, &ListVehiclesOptions{ListOptions: lo})
			return err
		}},
		{"ListVehicleAwardees", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListVehicleAwardees(ctx, "V", &ListVehicleAwardeesOptions{ListOptions: lo})
			return err
		}},
		{"ListVehicleOrders", false, func(c *Client, lo ListOptions) error {
			_, err := c.ListVehicleOrders(ctx, "V", &ListVehicleOrdersOptions{ListOptions: lo})
			return err
		}},
	}
}

func TestListRoutesSendTheirPagingParamAndRefuseTheOther(t *testing.T) {
	for _, pc := range pagedCalls() {
		t.Run(pc.name, func(t *testing.T) {
			var q url.Values
			c, _ := newTestClient(t, captureQuery(&q))
			read, unread, want := ListOptions{Page: 3}, ListOptions{Cursor: "abc"}, "Cursor"
			if pc.cursor {
				read, unread, want = ListOptions{Cursor: "abc"}, ListOptions{Page: 3}, "Page"
			}
			if err := pc.call(c, read); err != nil {
				t.Fatalf("unexpected: %v", err)
			}
			if (pc.cursor && (q.Get("cursor") != "abc" || q.Has("page"))) || (!pc.cursor && (q.Get("page") != "3" || q.Has("cursor"))) {
				t.Errorf("sent %q", q.Encode())
			}
			if err := pc.call(c, unread); !isValidationError(err) || !strings.Contains(err.Error(), "reads no "+want) {
				t.Errorf("unread paging field returned %v, want *ValidationError naming %s", err, want)
			}
		})
	}
}

func TestExactCountOptIn(t *testing.T) {
	ctx := context.Background()
	calls := map[string]func(c *Client, exact bool){
		"ListContracts": func(c *Client, exact bool) { _, _ = c.ListContracts(ctx, &ListContractsOptions{Exact: exact}) },
		"ListIDVs":      func(c *Client, exact bool) { _, _ = c.ListIDVs(ctx, &ListIDVsOptions{Exact: exact}) },
		"ListAssistanceGrants": func(c *Client, exact bool) {
			_, _ = c.ListAssistanceGrants(ctx, &ListAssistanceAwardsOptions{Exact: exact})
		},
		"ListNotices": func(c *Client, exact bool) { _, _ = c.ListNotices(ctx, &ListNoticesOptions{Exact: exact}) },
		"ListOpportunities": func(c *Client, exact bool) {
			_, _ = c.ListOpportunities(ctx, &ListOpportunitiesOptions{Exact: exact})
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			var q url.Values
			c, _ := newTestClient(t, captureQuery(&q))
			call(c, true)
			if q.Get("exact") != "true" {
				t.Errorf("Exact: true sent %q", q.Encode())
			}
			call(c, false)
			if q.Has("exact") {
				t.Errorf("Exact: false sent %q", q.Encode())
			}
		})
	}
}
