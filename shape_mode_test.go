package tango

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestDefaultShapeModeDefaultsToMinimal(t *testing.T) {
	if got := NewClient().cfg.defaultShapeMode; got != DefaultShapeModeMinimal {
		t.Errorf("default mode = %q, want %q", got, DefaultShapeModeMinimal)
	}
	if got := NewClient(WithDefaultShapeMode(DefaultShapeModeAPIDefault)).cfg.defaultShapeMode; got != DefaultShapeModeAPIDefault {
		t.Errorf("mode = %q, want %q", got, DefaultShapeModeAPIDefault)
	}
}

func TestDefaultShapeModeOnListGetAndIterator(t *testing.T) {
	ctx := context.Background()
	routes := []struct {
		name   string
		preset string
		call   func(c *Client, shape string, serverDefault bool) error
	}{
		{"ListContracts", ShapeContractsMinimal, func(c *Client, shape string, serverDefault bool) error {
			_, err := c.ListContracts(ctx, &ListContractsOptions{ListOptions: ListOptions{Shape: shape, ServerDefaultShape: serverDefault}})
			return err
		}},
		{"IterateContracts", ShapeContractsMinimal, func(c *Client, shape string, serverDefault bool) error {
			it := c.IterateContracts(ctx, &ListContractsOptions{ListOptions: ListOptions{Shape: shape, ServerDefaultShape: serverDefault}})
			for it.Next() {
				_ = it.Item()
			}
			return it.Err()
		}},
		{"GetContract", ShapeContractsMinimal, func(c *Client, shape string, serverDefault bool) error {
			_, err := c.GetContract(ctx, "K", &GetEntityOptions{Shape: shape, ServerDefaultShape: serverDefault})
			return err
		}},
		{"GetEntity", ShapeEntitiesComprehensive, func(c *Client, shape string, serverDefault bool) error {
			_, err := c.GetEntity(ctx, "UEI1", &GetEntityOptions{Shape: shape, ServerDefaultShape: serverDefault})
			return err
		}},
	}
	cases := []struct {
		mode          DefaultShapeMode
		shape         string
		serverDefault bool
		wantShape     string
		wantSent      bool
	}{
		{DefaultShapeModeMinimal, "", false, "<preset>", true},
		{DefaultShapeModeMinimal, "key,piid", false, "key,piid", true},
		{DefaultShapeModeMinimal, "", true, "", false},
		{DefaultShapeModeAPIDefault, "", false, "", false},
		{DefaultShapeModeAPIDefault, "key,piid", false, "key,piid", true},
		{DefaultShapeModeAPIDefault, "", true, "", false},
	}
	for _, r := range routes {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/%s/%q/%v", r.name, tc.mode, tc.shape, tc.serverDefault), func(t *testing.T) {
				var q url.Values
				c, _ := newTestClient(t, captureQuery(&q), WithDefaultShapeMode(tc.mode))
				if err := r.call(c, tc.shape, tc.serverDefault); err != nil {
					t.Fatal(err)
				}
				want := tc.wantShape
				if want == "<preset>" {
					want = r.preset
				}
				if q.Has("shape") != tc.wantSent || q.Get("shape") != want {
					t.Errorf("sent %q, want shape %q (sent: %v)", q.Encode(), want, tc.wantSent)
				}
			})
		}
	}
}

func TestAPIDefaultModeSendsNoShapeOnEveryRoute(t *testing.T) {
	for _, pc := range pagedCalls() {
		t.Run(pc.name, func(t *testing.T) {
			var raw string
			c, _ := newTestClient(t, captureURLHandler(&raw), WithDefaultShapeMode(DefaultShapeModeAPIDefault))
			_ = pc.call(c, ListOptions{})
			assertNoShapeSent(t, raw)
			_ = pc.call(c, ListOptions{Shape: "a,b"})
			assertQueryContains(t, raw, map[string]string{"shape": "a,b"}, nil)
		})
	}
	for _, g := range shapedGets() {
		t.Run(g.name, func(t *testing.T) {
			var raw string
			c, _ := newTestClient(t, captureURLRecordHandler(&raw), WithDefaultShapeMode(DefaultShapeModeAPIDefault))
			_ = g.call(c, nil)
			assertNoShapeSent(t, raw)
			_ = g.call(c, &GetEntityOptions{Shape: "a,b"})
			assertQueryContains(t, raw, map[string]string{"shape": "a,b"}, nil)
		})
	}
}

func assertNoShapeSent(t *testing.T, rawURI string) {
	t.Helper()
	u, err := url.Parse(rawURI)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Has("shape") {
		t.Errorf("sent %q, want no shape", u.RawQuery)
	}
}

func TestExtraShapeWinsOverDefaultShapeMode(t *testing.T) {
	for _, mode := range []DefaultShapeMode{DefaultShapeModeMinimal, DefaultShapeModeAPIDefault} {
		var q url.Values
		c, _ := newTestClient(t, captureQuery(&q), WithDefaultShapeMode(mode))
		_, _ = c.ListContracts(context.Background(), &ListContractsOptions{Extra: map[string]any{"shape": "key"}})
		if q.Get("shape") != "key" {
			t.Errorf("%s: sent %q, want Extra's shape", mode, q.Encode())
		}
	}
}

func TestAPIDefaultModeDecodesTheWiderPayload(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"key":"K","piid":"P1","obligated":"12.50","naics_code":{"code":"541512"},"brand_new_field":[1,2]}`))
	}, WithDefaultShapeMode(DefaultShapeModeAPIDefault))
	rec, err := c.GetContract(context.Background(), "K", nil)
	if err != nil {
		t.Fatal(err)
	}
	if val(rec.Key) != "K" || val(rec.PIID) != "P1" || rec.Extra["brand_new_field"] == nil {
		t.Errorf("decoded %+v", rec)
	}
}

func TestRoutePresetTravelsBesideTheQuery(t *testing.T) {
	q, preset, err := (&ListContractsOptions{}).toQuery(cursorRoute(ShapeContractsMinimal))
	if err != nil {
		t.Fatal(err)
	}
	if preset != ShapeContractsMinimal || len(q) != 1 || q.Get("limit") != "25" {
		t.Errorf("query %q, preset %q; want only limit, and the preset apart", q.Encode(), preset)
	}
	q, preset, _ = (&GetEntityOptions{Shape: "key"}).toQuery(ShapeContractsMinimal)
	if preset != "" || q.Get("shape") != "key" {
		t.Errorf("a caller's shape returned preset %q and query %q", preset, q.Encode())
	}
}

func TestUnknownDefaultShapeModeFailsEveryRequest(t *testing.T) {
	sent := false
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { sent = true }, WithDefaultShapeMode("api-default"))
	_, err := c.ListContracts(context.Background(), nil)
	if !isValidationError(err) || !strings.Contains(err.Error(), `"api-default"`) {
		t.Errorf("err = %v, want *ValidationError naming the mode", err)
	}
	if _, err := c.GetContract(context.Background(), "K", nil); !isValidationError(err) {
		t.Errorf("GetContract err = %v, want *ValidationError", err)
	}
	if sent {
		t.Error("a request reached the server")
	}
}
