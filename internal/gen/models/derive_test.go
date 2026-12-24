package main

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func readTestJSON(t *testing.T, path string, v any) {
	t.Helper()
	if err := readJSON(path, v); err != nil {
		t.Fatal(err)
	}
}

func pinnedDeriver(t *testing.T, con contract) *deriver {
	t.Helper()
	var obs observedTypes
	var fallback map[string]map[string]string
	readTestJSON(t, "observed-types.json", &obs)
	readTestJSON(t, "unobserved.json", &fallback)
	return &deriver{con: con, obs: obs, fallback: fallback, used: map[[2]string]bool{}}
}

func typedContract(t *testing.T) contract {
	t.Helper()
	var con contract
	readTestJSON(t, "testdata/typed_contract.json", &con)
	return con
}

func stripTypes(s *shape) {
	s.FieldTypes, s.Many = nil, nil
	for _, c := range s.Expands {
		stripTypes(c)
	}
}

// derive builds one resource of con twice, as published and with the response types stripped, the way a contract from before they were published reads.
func derive(t *testing.T, con contract, key string) (typed, untyped *node, errs []string) {
	t.Helper()
	d := pinnedDeriver(t, con)
	typed = d.build(key, con.Resources[key], "", "")
	errs = d.errs
	stripTypes(con.Resources[key])
	d = pinnedDeriver(t, con)
	untyped = d.build(key, con.Resources[key], "", "")
	return typed, untyped, errs
}

func TestTypedLeafContractScalarOutsideProdFamilyFails(t *testing.T) {
	_, _, errs := derive(t, typedContract(t), "organizations")
	want := "organizations:l1_fh_key: the contract types it integer, but prod sent [string]"
	if !slices.Contains(errs, want) {
		t.Fatalf("errs %v lack %q", errs, want)
	}
}

func TestTypedLeafContractScalarKeepsConventions(t *testing.T) {
	for _, tc := range []struct{ key, field, want string }{
		{"departments", "code", "string"},
		{"notices", "award_amount", "float"},
		{"notices", "naics_code", "string"},
	} {
		typed, _, errs := derive(t, typedContract(t), tc.key)
		if len(errs) > 0 {
			t.Fatal(errs)
		}
		if got := typed.Fields[tc.field]; got != tc.want {
			t.Errorf("%s:%s is %q, want %q", tc.key, tc.field, got, tc.want)
		}
	}
}

func TestTypedLeafContractItemsOutsideProdFamilyFail(t *testing.T) {
	_, _, errs := derive(t, typedContract(t), "federal_register")
	want := "federal_register:topics: the contract types its items integer, but prod sent items [string]"
	if !slices.Contains(errs, want) {
		t.Fatalf("errs %v lack %q", errs, want)
	}
}

func TestTypedLeafContractItemsKeepCodesAsStrings(t *testing.T) {
	typed, _, errs := derive(t, typedContract(t), "entities")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if typed.Fields["naics_small_codes"] != "[]string" {
		t.Fatalf("naics_small_codes is %q", typed.Fields["naics_small_codes"])
	}
}

func TestFitsSent(t *testing.T) {
	for _, tc := range []struct {
		chosen, derived string
		derivedOK       bool
		sent            []string
		want            bool
	}{
		{"string", "string", true, []string{"integer"}, true},
		{"string", "int", true, []string{"integer"}, false},
		{"float", "int", true, []string{"integer"}, true},
		{"int", "float", true, []string{"integer", "number"}, false},
		{"date", "string", true, []string{"string"}, false},
		{"datetime", "date", true, []string{"string"}, false},
		{"date", "", false, []string{"string"}, true},
		{"date", "string", true, []string{"string", "integer"}, false},
		{"map", "any", false, []string{"object", "array"}, false},
		{"float", "", false, []string{"number"}, true},
	} {
		sent := map[string]bool{}
		for _, s := range tc.sent {
			sent[s] = true
		}
		if got := fitsSent(tc.chosen, tc.derived, tc.derivedOK, sent); got != tc.want {
			t.Errorf("fitsSent(%q, %q, %t, %v) = %t", tc.chosen, tc.derived, tc.derivedOK, tc.sent, got)
		}
	}
}

func TestTypedLeafContractTypesFieldProdNeverSent(t *testing.T) {
	typed, _, errs := derive(t, typedContract(t), "ebuy/requests")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if got := scalarTypes[typed.Fields["contains_cui"]]; got != "*bool" {
		t.Fatalf("contains_cui is %s", got)
	}
}

func TestTypedLeafContractStringKeepsObservedDate(t *testing.T) {
	typed, _, errs := derive(t, typedContract(t), "entities")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if typed.Fields["entity_start_date"] != "date" {
		t.Fatalf("entity_start_date is %q", typed.Fields["entity_start_date"])
	}
}

func TestTypedLeafUnknownFallsBack(t *testing.T) {
	typed, untyped, errs := derive(t, typedContract(t), "assistance/grants")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	got, want := typed.Expands["listings"].Fields, untyped.Expands["listings"].Fields
	if got["first_action_date"] != "date" || got["is_primary"] != "bool" || sig(typed.Expands["listings"]) != sig(untyped.Expands["listings"]) {
		t.Fatalf("listings typed %v, untyped %v", got, want)
	}
}

func TestTypedLeafContradictingProdFails(t *testing.T) {
	_, _, errs := derive(t, typedContract(t), "contracts")
	want := "contracts:competition.solicitation_procedures: the contract types it string, but prod sent [object]"
	if !strings.Contains(strings.Join(errs, "\n"), want) {
		t.Fatalf("errs %v lack %q", errs, want)
	}
}

func TestExpandManyTrueIsSlice(t *testing.T) {
	typed, _, errs := derive(t, typedContract(t), "dibbs/rfqs")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	c := typed.Expands["approved_sources"]
	g := &generator{bySig: map[string]string{sig(c): "DibbsRfqApprovedSource"}}
	if got := g.expandType("dibbs/rfqs", "", "approved_sources", c); got != "[]DibbsRfqApprovedSource" {
		t.Fatalf("approved_sources is %s", got)
	}
}

func TestExpandManyNullFallsBack(t *testing.T) {
	typed, untyped, errs := derive(t, typedContract(t), "grants")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if typed.Expands["cfda_numbers"].Kind != "list" || sig(typed.Expands["cfda_numbers"]) != sig(untyped.Expands["cfda_numbers"]) {
		t.Fatalf("cfda_numbers typed %+v, untyped %+v", typed.Expands["cfda_numbers"], untyped.Expands["cfda_numbers"])
	}
}

func TestUntypedContractDerivesCommittedTypes(t *testing.T) {
	var con contract
	var obs observedTypes
	var fallback map[string]map[string]string
	readTestJSON(t, "contract.json", &con)
	readTestJSON(t, "observed-types.json", &obs)
	readTestJSON(t, "unobserved.json", &fallback)
	types, errs := deriveTypes(con, obs, fallback)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	got, err := json.MarshalIndent(types, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("types.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(append(got, '\n'), want) {
		t.Fatal("deriving the pinned contract no longer reproduces types.json")
	}
}
