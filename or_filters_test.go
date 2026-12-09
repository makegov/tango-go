package tango

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

// orFilters is the pinned list of each contract resource's multi-value params, by how the API splits them.
type orFilters struct {
	Resources map[string]struct {
		OrPipe    []string `json:"or_pipe"`
		CommaList []string `json:"comma_list"`
		Repeated  []string `json:"repeated"`
	} `json:"resources"`
}

func loadORFilters(t *testing.T) orFilters {
	t.Helper()
	raw, err := os.ReadFile("internal/gen/models/or-filters.json")
	if err != nil {
		t.Fatal(err)
	}
	var f orFilters
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// encoding is how a param's values go on the wire: "|" or "," joined, repeated keys, or one value.
func (f orFilters) encoding(resource, param string) string {
	r := f.Resources[resource]
	switch {
	case slices.Contains(r.OrPipe, param):
		return "pipe"
	case param == "ordering" || slices.Contains(r.CommaList, param):
		return "comma"
	case slices.Contains(r.Repeated, param):
		return "repeated"
	}
	return "single"
}

// filterRoute is one list method and the contract resource its filters belong to.
type filterRoute struct {
	method   string
	resource string
	opts     reflect.Type
	call     func(c *Client, opts any) error
}

func listRoute[O, R any](method, resource string, list func(*Client, context.Context, *O) (R, error)) filterRoute {
	return filterRoute{method, resource, reflect.TypeOf((*O)(nil)).Elem(), func(c *Client, opts any) error {
		_, err := list(c, context.Background(), opts.(*O))
		return err
	}}
}

func filterRoutes() []filterRoute {
	const uei, key = "ZQGGHJH74DW7", "CONT_AWD_X"
	return []filterRoute{
		listRoute("ListAgencies", "agencies", (*Client).ListAgencies),
		listRoute("ListAgencyAwardingContracts", "agencies_contracts_awarding", func(c *Client, ctx context.Context, o *AgencyContractsOptions) (any, error) {
			return c.ListAgencyAwardingContracts(ctx, "9700", o)
		}),
		listRoute("ListAgencyFundingContracts", "agencies_contracts_funding", func(c *Client, ctx context.Context, o *AgencyContractsOptions) (any, error) {
			return c.ListAgencyFundingContracts(ctx, "9700", o)
		}),
		listRoute("ListAssistanceGrants", "assistance/grants", (*Client).ListAssistanceGrants),
		listRoute("ListAssistanceLoans", "assistance/loans", (*Client).ListAssistanceLoans),
		listRoute("ListAssistanceDirectPayments", "assistance/direct_payments", (*Client).ListAssistanceDirectPayments),
		listRoute("ListAssistanceOther", "assistance/other", (*Client).ListAssistanceOther),
		listRoute("ListSubgrants", "assistance/subgrants", (*Client).ListSubgrants),
		listRoute("ListAssistanceDirectPaymentSubgrants", "assistance_direct_payments_subgrants", func(c *Client, ctx context.Context, o *ListSubgrantsOptions) (any, error) {
			return c.ListAssistanceDirectPaymentSubgrants(ctx, key, o)
		}),
		listRoute("ListEntitySubgrants", "entities_subgrants", func(c *Client, ctx context.Context, o *ListSubgrantsOptions) (any, error) {
			return c.ListEntitySubgrants(ctx, uei, o)
		}),
		listRoute("ListAwardAnnouncements", "news/award_announcements", (*Client).ListAwardAnnouncements),
		listRoute("ListBudgetAccounts", "budget/accounts", (*Client).ListBudgetAccounts),
		listRoute("ListContractAppeals", "contract_appeals", (*Client).ListContractAppeals),
		listRoute("ListContracts", "contracts", (*Client).ListContracts),
		listRoute("ListIDVAwards", "idvs_awards", func(c *Client, ctx context.Context, o *ListContractsOptions) (any, error) {
			return c.ListIDVAwards(ctx, key, o)
		}),
		listRoute("ListVehicleOrders", "vehicles_orders", func(c *Client, ctx context.Context, o *ListVehicleOrdersOptions) (any, error) {
			return c.ListVehicleOrders(ctx, "8597845d-2a4c-5acd-99ff-1f5fe348501e", o)
		}),
		listRoute("ListContractSubawards", "contracts_subawards", func(c *Client, ctx context.Context, o *EntitySubawardsOptions) (any, error) {
			return c.ListContractSubawards(ctx, key, o)
		}),
		listRoute("ListEntitySubawards", "entities_subawards", func(c *Client, ctx context.Context, o *EntitySubawardsOptions) (any, error) {
			return c.ListEntitySubawards(ctx, uei, o)
		}),
		listRoute("ListSubawards", "subawards", (*Client).ListSubawards),
		listRoute("ListDibbsAwards", "dibbs/awards", (*Client).ListDibbsAwards),
		listRoute("ListDibbsRfps", "dibbs/rfps", (*Client).ListDibbsRfps),
		listRoute("ListDibbsRfqs", "dibbs/rfqs", (*Client).ListDibbsRfqs),
		listRoute("ListEbuyRequests", "ebuy/requests", (*Client).ListEbuyRequests),
		listRoute("ListEntities", "entities", (*Client).ListEntities),
		listRoute("ListEntityContracts", "entities_contracts", func(c *Client, ctx context.Context, o *EntitySubresourceOptions) (any, error) {
			return c.ListEntityContracts(ctx, uei, o)
		}),
		listRoute("ListEntityIDVs", "entities_idvs", func(c *Client, ctx context.Context, o *EntitySubresourceOptions) (any, error) {
			return c.ListEntityIDVs(ctx, uei, o)
		}),
		listRoute("ListEntityOTAs", "entities_otas", func(c *Client, ctx context.Context, o *EntitySubresourceOptions) (any, error) {
			return c.ListEntityOTAs(ctx, uei, o)
		}),
		listRoute("ListEntityOTIDVs", "entities_otidvs", func(c *Client, ctx context.Context, o *EntitySubresourceOptions) (any, error) {
			return c.ListEntityOTIDVs(ctx, uei, o)
		}),
		listRoute("ListEntityLcats", "entities_lcats", func(c *Client, ctx context.Context, o *EntityLcatsOptions) (any, error) {
			return c.ListEntityLcats(ctx, uei, o)
		}),
		listRoute("ListIDVLcats", "idvs_lcats", func(c *Client, ctx context.Context, o *EntityLcatsOptions) (any, error) {
			return c.ListIDVLcats(ctx, key, o)
		}),
		listRoute("ListExclusions", "exclusions", (*Client).ListExclusions),
		listRoute("ListFederalRegisterDocuments", "federal_register", (*Client).ListFederalRegisterDocuments),
		listRoute("ListForecasts", "forecasts", (*Client).ListForecasts),
		listRoute("ListGrants", "grants", (*Client).ListGrants),
		listRoute("ListGsaElibraryContracts", "gsa_elibrary_contracts", (*Client).ListGsaElibraryContracts),
		listRoute("ListIDVs", "idvs", (*Client).ListIDVs),
		listRoute("ListIDVChildIDVs", "idvs_idvs", func(c *Client, ctx context.Context, o *ListIDVsOptions) (any, error) {
			return c.ListIDVChildIDVs(ctx, key, o)
		}),
		listRoute("ListItDashboard", "itdashboard", (*Client).ListItDashboard),
		listRoute("ListMasSins", "mas_sins", (*Client).ListMasSins),
		listRoute("ListNAICS", "naics", (*Client).ListNAICS),
		listRoute("ListNotices", "notices", (*Client).ListNotices),
		listRoute("ListOffices", "offices", (*Client).ListOffices),
		listRoute("ListOpportunities", "opportunities", (*Client).ListOpportunities),
		listRoute("ListOrganizations", "organizations", (*Client).ListOrganizations),
		listRoute("ListPSC", "psc", (*Client).ListPSC),
		listRoute("ListProtests", "protests", (*Client).ListProtests),
		listRoute("ListOTAs", "otas", (*Client).ListOTAs),
		listRoute("ListOTIDVs", "otidvs", (*Client).ListOTIDVs),
		listRoute("ListOTIDVAwards", "otidvs_awards", func(c *Client, ctx context.Context, o *ListOTIDVAwardsOptions) (any, error) {
			return c.ListOTIDVAwards(ctx, key, o)
		}),
		listRoute("ListSbirTopics", "sbir/topics", (*Client).ListSbirTopics),
		listRoute("ListSbirSolicitations", "sbir/solicitations", (*Client).ListSbirSolicitations),
		listRoute("ListSledOpportunities", "sled/opportunities", (*Client).ListSledOpportunities),
		listRoute("ListSledForecasts", "sled/forecasts", (*Client).ListSledForecasts),
		listRoute("ListVehicles", "vehicles", (*Client).ListVehicles),
	}
}

// composedFields send nothing on their own: each only modifies the param another field sends.
var composedFields = map[string]bool{
	"ListContractsOptions.Order": true,
}

// singleByDesign are fields that send a multi-value param as one value, each for the reason given.
var singleByDesign = map[string]string{
	"ListContractsOptions.Sort": "one sort key that Order prefixes with a direction; Ordering takes the list",
}

// probe sets field f of the options at v to a sample of its type: two values for a list, one otherwise.
func probe(t *testing.T, v reflect.Value) {
	t.Helper()
	switch v.Kind() {
	case reflect.String:
		v.SetString("a")
	case reflect.Slice:
		v.Set(reflect.ValueOf([]string{"a", "b"}))
	case reflect.Int:
		v.SetInt(7)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		v.Elem().SetBool(true)
	default:
		t.Fatalf("no probe for %s", v.Type())
	}
}

// pagingOnly are options types whose every field pages or shapes, so they carry no filter.
var pagingOnly = map[reflect.Type]bool{reflect.TypeOf(ListOptions{}): true, reflect.TypeOf(PageOptions{}): true, reflect.TypeOf(ListWebhookAlertsOptions{}): true}

// filterFields returns every filter field of an options struct, leaving out paging, shaping, and Extra.
func filterFields(typ reflect.Type) []reflect.StructField {
	if pagingOnly[typ] {
		return nil
	}
	var out []reflect.StructField
	for _, f := range reflect.VisibleFields(typ) {
		if f.Anonymous || !f.IsExported() || f.Name == "Extra" {
			continue
		}
		if outer := typ.FieldByIndex(f.Index[:1]); outer.Anonymous && (outer.Type == reflect.TypeOf(ListOptions{}) || outer.Type == reflect.TypeOf(PageOptions{})) {
			continue
		}
		out = append(out, f)
	}
	return out
}

func TestTypedFiltersEncodeAsTheAPISplitsThem(t *testing.T) {
	filters := loadORFilters(t)
	checked := map[string]bool{}
	for _, r := range filterRoutes() {
		if _, ok := filters.Resources[r.resource]; !ok {
			t.Errorf("%s: resource %q is not in or-filters.json", r.method, r.resource)
			continue
		}
		var q url.Values
		c, _ := newTestClient(t, captureQuery(&q))
		if err := r.call(c, reflect.New(r.opts).Interface()); err != nil {
			t.Fatalf("%s: %v", r.method, err)
		}
		base := q
		for _, f := range filterFields(r.opts) {
			name := r.opts.Name() + "." + f.Name
			opts := reflect.New(r.opts)
			probe(t, opts.Elem().FieldByIndex(f.Index))
			q = nil
			if err := r.call(c, opts.Interface()); err != nil {
				t.Errorf("%s: %s: %v", r.method, name, err)
				continue
			}
			var sent []string
			for k := range q {
				if !slices.Equal(q[k], base[k]) {
					sent = append(sent, k)
				}
			}
			if len(sent) == 0 {
				if !composedFields[name] {
					t.Errorf("%s: %s sends no param", r.method, name)
				}
				continue
			}
			if len(sent) > 1 {
				t.Errorf("%s: %s sends %v", r.method, name, sent)
				continue
			}
			param := sent[0]
			checked[name+" "+param] = true
			want := filters.encoding(r.resource, param)
			if _, ok := singleByDesign[name]; ok {
				want = "single"
			}
			isList := f.Type == reflect.TypeOf([]string(nil))
			got := q[param]
			switch want {
			case "pipe":
				if !isList || len(got) != 1 || got[0] != "a|b" {
					t.Errorf("%s: %s (%s) is %s sending %q; the API ORs it, so it takes []string joined with |", r.method, name, param, f.Type, got)
				}
			case "comma":
				if !isList || len(got) != 1 || got[0] != "a,b" {
					t.Errorf("%s: %s (%s) is %s sending %q; the API reads a comma list, so it takes []string joined with ,", r.method, name, param, f.Type, got)
				}
			case "repeated":
				if !isList || !slices.Equal(got, []string{"a", "b"}) {
					t.Errorf("%s: %s (%s) is %s sending %q; the API reads repeated keys", r.method, name, param, f.Type, got)
				}
			default:
				if isList {
					t.Errorf("%s: %s (%s) is a list, but the API reads one value", r.method, name, param)
				}
			}
		}
	}
	if len(checked) < 400 {
		t.Errorf("checked %d fields, want at least 400", len(checked))
	}
	for _, must := range []string{"ListContractsOptions.UEI uei", "ListBudgetAccountsOptions.AgencyCodeIn agency_code__in", "ListOrganizationsOptions.Type type", "ListContractsOptions.PIID piid"} {
		if !checked[must] {
			t.Errorf("the sweep missed %s", must)
		}
	}
}

func TestFilterRoutesCoverEveryListMethodWithFilters(t *testing.T) {
	covered := map[string]bool{}
	for _, r := range filterRoutes() {
		covered[r.method] = true
		if _, shaped := r.opts.FieldByName("Shape"); !shaped {
			t.Errorf("%s: every contract resource is shaped, but %s has no Shape", r.method, r.opts.Name())
		}
	}
	// These lists take filters but have no contract resource of their own, so or-filters.json can't classify them; the three subgrant lists share ListSubgrantsOptions, which ListAssistanceDirectPaymentSubgrants checks.
	unmapped := map[string]bool{
		"ListSledOpportunityRevisions": true, "ListVehicleAwardees": true, "ListLcats": true, "ListMetrics": true,
		"ListAssistanceGrantSubgrants": true, "ListAssistanceLoanSubgrants": true, "ListAssistanceOtherSubgrants": true,
	}
	var missing []string
	ct := reflect.TypeOf(&Client{})
	for i := 0; i < ct.NumMethod(); i++ {
		m := ct.Method(i)
		if !strings.HasPrefix(m.Name, "List") || m.Type.NumIn() < 3 {
			continue
		}
		last := m.Type.In(m.Type.NumIn() - 1)
		if last.Kind() != reflect.Pointer || last.Elem().Kind() != reflect.Struct || len(filterFields(last.Elem())) == 0 {
			continue
		}
		if !covered[m.Name] && !unmapped[m.Name] {
			missing = append(missing, m.Name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("list methods with filters missing from filterRoutes: %v", missing)
	}
	if len(covered) < 50 {
		t.Errorf("filterRoutes has %d methods, want at least 50", len(covered))
	}
}
