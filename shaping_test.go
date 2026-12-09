package tango

import (
	"context"
	"net/http"
	"net/url"
	"testing"
)

type shapedGet struct {
	name string
	call func(c *Client, o *GetEntityOptions) error
}

func shapedGets() []shapedGet {
	ctx := context.Background()
	return []shapedGet{
		{"GetAgency", func(c *Client, o *GetEntityOptions) error { _, err := c.GetAgency(ctx, "9700", o); return err }},
		{"GetAssistanceListing", func(c *Client, o *GetEntityOptions) error {
			_, err := c.GetAssistanceListing(ctx, "10.001", o)
			return err
		}},
		{"GetBusinessType", func(c *Client, o *GetEntityOptions) error { _, err := c.GetBusinessType(ctx, "8A", o); return err }},
		{"GetMasSin", func(c *Client, o *GetEntityOptions) error { _, err := c.GetMasSin(ctx, "54151S", o); return err }},
		{"GetNAICS", func(c *Client, o *GetEntityOptions) error { _, err := c.GetNAICS(ctx, "541512", o); return err }},
		{"GetOrganization", func(c *Client, o *GetEntityOptions) error { _, err := c.GetOrganization(ctx, "K", o); return err }},
		{"GetPSC", func(c *Client, o *GetEntityOptions) error { _, err := c.GetPSC(ctx, "D302", o); return err }},
		{"GetAssistanceGrant", func(c *Client, o *GetEntityOptions) error { _, err := c.GetAssistanceGrant(ctx, "K", o); return err }},
		{"GetAssistanceLoan", func(c *Client, o *GetEntityOptions) error { _, err := c.GetAssistanceLoan(ctx, "K", o); return err }},
		{"GetAssistanceDirectPayment", func(c *Client, o *GetEntityOptions) error {
			_, err := c.GetAssistanceDirectPayment(ctx, "K", o)
			return err
		}},
		{"GetAssistanceOther", func(c *Client, o *GetEntityOptions) error { _, err := c.GetAssistanceOther(ctx, "K", o); return err }},
		{"GetBudgetAccount", func(c *Client, o *GetEntityOptions) error { _, err := c.GetBudgetAccount(ctx, "1", o); return err }},
		{"GetContractAppeal", func(c *Client, o *GetEntityOptions) error { _, err := c.GetContractAppeal(ctx, "U", o); return err }},
		{"GetContract", func(c *Client, o *GetEntityOptions) error { _, err := c.GetContract(ctx, "K", o); return err }},
		{"GetDibbsAward", func(c *Client, o *GetEntityOptions) error { _, err := c.GetDibbsAward(ctx, "U", o); return err }},
		{"GetDibbsRfp", func(c *Client, o *GetEntityOptions) error { _, err := c.GetDibbsRfp(ctx, "U", o); return err }},
		{"GetDibbsRfq", func(c *Client, o *GetEntityOptions) error { _, err := c.GetDibbsRfq(ctx, "U", o); return err }},
		{"GetEbuyRequest", func(c *Client, o *GetEntityOptions) error { _, err := c.GetEbuyRequest(ctx, "R", o); return err }},
		{"GetEntity", func(c *Client, o *GetEntityOptions) error { _, err := c.GetEntity(ctx, "UEI1", o); return err }},
		{"GetExclusion", func(c *Client, o *GetEntityOptions) error { _, err := c.GetExclusion(ctx, "X", o); return err }},
		{"GetFederalRegisterDocument", func(c *Client, o *GetEntityOptions) error {
			_, err := c.GetFederalRegisterDocument(ctx, "U", o)
			return err
		}},
		{"GetForecast", func(c *Client, o *GetEntityOptions) error { _, err := c.GetForecast(ctx, "1", o); return err }},
		{"GetGrant", func(c *Client, o *GetEntityOptions) error { _, err := c.GetGrant(ctx, "1", o); return err }},
		{"GetGsaElibraryContract", func(c *Client, o *GetEntityOptions) error {
			_, err := c.GetGsaElibraryContract(ctx, "U", o)
			return err
		}},
		{"GetIDV", func(c *Client, o *GetEntityOptions) error { _, err := c.GetIDV(ctx, "K", o); return err }},
		{"GetItDashboard", func(c *Client, o *GetEntityOptions) error { _, err := c.GetItDashboard(ctx, "U", o); return err }},
		{"GetAwardAnnouncement", func(c *Client, o *GetEntityOptions) error {
			_, err := c.GetAwardAnnouncement(ctx, "U", o)
			return err
		}},
		{"GetNotice", func(c *Client, o *GetEntityOptions) error { _, err := c.GetNotice(ctx, "N", o); return err }},
		{"GetOpportunity", func(c *Client, o *GetEntityOptions) error { _, err := c.GetOpportunity(ctx, "O", o); return err }},
		{"GetOTA", func(c *Client, o *GetEntityOptions) error { _, err := c.GetOTA(ctx, "K", o); return err }},
		{"GetOTIDV", func(c *Client, o *GetEntityOptions) error { _, err := c.GetOTIDV(ctx, "K", o); return err }},
		{"GetProtest", func(c *Client, o *GetEntityOptions) error { _, err := c.GetProtest(ctx, "P", o); return err }},
		{"GetSbirSolicitation", func(c *Client, o *GetEntityOptions) error {
			_, err := c.GetSbirSolicitation(ctx, "S", o)
			return err
		}},
		{"GetSbirTopic", func(c *Client, o *GetEntityOptions) error { _, err := c.GetSbirTopic(ctx, "T", o); return err }},
		{"GetSledForecast", func(c *Client, o *GetEntityOptions) error { _, err := c.GetSledForecast(ctx, "F", o); return err }},
		{"GetSledOpportunity", func(c *Client, o *GetEntityOptions) error {
			_, err := c.GetSledOpportunity(ctx, "O", o)
			return err
		}},
		{"GetSubaward", func(c *Client, o *GetEntityOptions) error { _, err := c.GetSubaward(ctx, "K", o); return err }},
		{"GetSubgrant", func(c *Client, o *GetEntityOptions) error { _, err := c.GetSubgrant(ctx, "K", o); return err }},
		{"GetVehicle", func(c *Client, o *GetEntityOptions) error {
			var vo *GetVehicleOptions
			if o != nil {
				vo = &GetVehicleOptions{GetEntityOptions: *o}
			}
			_, err := c.GetVehicle(ctx, "U", vo)
			return err
		}},
	}
}

func captureQuery(captured *url.Values) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		*captured = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"count":0,"results":[]}`))
	}
}

func TestShapedGetsSendJoinerOnlyWithFlat(t *testing.T) {
	for _, g := range shapedGets() {
		t.Run(g.name, func(t *testing.T) {
			var q url.Values
			c, _ := newTestClient(t, captureQuery(&q))
			_ = g.call(c, &GetEntityOptions{Shape: "a,b", Flat: true, FlatLists: true, Joiner: "__"})
			if q.Get("shape") != "a,b" || q.Get("flat") != "true" || q.Get("flat_lists") != "true" || q.Get("joiner") != "__" {
				t.Errorf("flat request sent %q", q.Encode())
			}
			_ = g.call(c, &GetEntityOptions{Joiner: "__"})
			if q.Has("joiner") {
				t.Errorf("joiner without flat sent %q", q.Encode())
			}
		})
	}
}

func TestListsSendJoinerOnlyWithFlat(t *testing.T) {
	for _, pc := range pagedCalls() {
		t.Run(pc.name, func(t *testing.T) {
			var q url.Values
			c, _ := newTestClient(t, captureQuery(&q))
			_ = pc.call(c, ListOptions{Flat: true, Joiner: "__"})
			if q.Get("flat") != "true" || q.Get("joiner") != "__" {
				t.Errorf("flat request sent %q", q.Encode())
			}
			_ = pc.call(c, ListOptions{Joiner: "__"})
			if q.Has("joiner") {
				t.Errorf("joiner without flat sent %q", q.Encode())
			}
		})
	}
}

func TestStructJoinerOverridesListOptionsJoiner(t *testing.T) {
	var q url.Values
	c, _ := newTestClient(t, captureQuery(&q))
	_, _ = c.ListOTAs(context.Background(), &ListOTAsOptions{ListOptions: ListOptions{Flat: true, Joiner: "."}, Joiner: "__"})
	if q.Get("joiner") != "__" {
		t.Errorf("joiner = %q, want the struct's __", q.Get("joiner"))
	}
	_, _ = c.ListOTAs(context.Background(), &ListOTAsOptions{Joiner: "__"})
	if q.Has("joiner") {
		t.Errorf("joiner without flat sent %q", q.Encode())
	}
}
