package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// fixtures builds one row per record from the contract's shape tree, every key filled with a value shaped like what the API sends for it.
// Keys come from contract.json, never from the Go structs, and values from the field's name and its JSON type in types.json, never from the Go type.
func (g *generator) fixtures() ([]byte, error) {
	out := map[string]any{}
	for _, r := range records {
		var routeOnly []string
		if syn, ok := synthetic[r.key]; ok {
			routeOnly = syn.routeOnly
		}
		row, err := g.row(r.key, g.types[r.key], g.contractShape(r.key), "", routeOnly)
		if err != nil {
			return nil, err
		}
		out[r.name] = row
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(out); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (g *generator) row(key string, n *node, s *shape, path string, routeOnly []string) (map[string]any, error) {
	out := map[string]any{}
	keys := append([]string{}, s.Fields...)
	keys = append(keys, routeOnly...)
	keys = append(keys, prodOnly[[2]string{key, path}]...)
	for _, f := range keys {
		if f == "*" {
			continue
		}
		if _, isExpand := s.Expands[f]; isExpand {
			continue
		}
		if _, isExpand := n.Expands[f]; isExpand {
			continue
		}
		p := join(path, f)
		if override, ok := fieldOverride[[2]string{key, p}]; ok {
			v, err := overrideSample(override)
			if err != nil {
				return nil, fmt.Errorf("%s:%s: %w", key, p, err)
			}
			out[f] = v
			continue
		}
		t, ok := n.Fields[f]
		if !ok {
			return nil, fmt.Errorf("%s:%s: no type for a contract field", key, p)
		}
		out[f] = sample(f, t)
	}
	for _, e := range sortedKeys(s.Expands) {
		p := join(path, e)
		c, sub := n.Expands[e], s.Expands[e]
		if rec, ok := reuseRecord[reuse[[2]string{key, p}]]; ok {
			var routeOnly []string
			if syn, ok := synthetic[rec]; ok {
				routeOnly = syn.routeOnly
			}
			child, err := g.row(rec, g.types[rec], sub, "", routeOnly)
			if err != nil {
				return nil, err
			}
			out[e] = wrap(c.Kind, child)
			continue
		}
		child, err := g.row(key, c, sub, p, nil)
		if err != nil {
			return nil, err
		}
		out[e] = wrap(c.Kind, child)
	}
	return out, nil
}

func wrap(kind string, child map[string]any) any {
	if kind == "list" {
		return []any{child}
	}
	return child
}

// overrideSample fills a leaf typed by fieldOverride with a value of the struct the tango writer produces.
func overrideSample(goType string) (any, error) {
	base := strings.TrimLeft(goType, "*[]")
	var v map[string]any
	switch base {
	case "BudgetSourceAnomaly":
		v = map[string]any{
			"code": "contract_exceeds_obligations", "field": "contract_obligated", "bound_field": "obligated_total", "action": "capped",
			"reported_value": 73470455401.8, "served_value": 4748670061.77, "likely_cause": "single_row_outlier",
			"affected_fields": []any{"contract_obligated", "contract_share_of_obligated"},
			"source": map[string]any{"dataset": "usaspending_file_c", "fiscal_year": 2024, "rows": []any{map[string]any{
				"fiscal_period": 12, "piid": "70Z02324C93210001", "parent_piid": "70Z02319D93200001", "tas": "020-X-4159-000",
				"reporting_agency_id": "020", "transaction_obligated_amount": 68721785340.03, "file_c_source": "award",
			}}},
		}
	case "AssistanceRecipientOwner":
		v = map[string]any{"uei": "PARENT12345A", "duns": "080037479", "legal_business_name": "HAMMER HOLDINGS", "legal_business_name_raw": "Hammer Holdings"}
	case "AssistanceRecipientBusinessType":
		v = map[string]any{"code": "R", "description": "Small Business"}
	case "AwardOffice":
		v = map[string]any{"office_code": "W91CRB", "office_name": "W6QK ACC-APG", "agency_code": "2100", "agency_name": "Department of the Army", "department_code": "9700", "department_name": "Department of Defense", "organization_id": "7c1f9e3a-0f0b-5a54-9a7d-1f2e3d4c5b6a"}
	default:
		for _, ls := range leafStructs {
			if ls.name == base {
				v = leafSample(ls)
			}
		}
		if v == nil {
			return nil, fmt.Errorf("no sample for %s", goType)
		}
	}
	if strings.HasPrefix(goType, "[]") {
		return []any{v}, nil
	}
	return v, nil
}

func leafSample(ls leafStruct) map[string]any {
	out := map[string]any{}
	for f, t := range ls.fields {
		if _, scalar := scalarTypes[t]; scalar {
			out[f] = sample(f, t)
			continue
		}
		for _, inner := range leafStructs {
			if "[]"+inner.name == t {
				out[f] = []any{leafSample(inner)}
			}
		}
	}
	return out
}

// sample is a value of JSON type t shaped like what the API sends under a key named name.
func sample(name, t string) any {
	n := strings.ToLower(name)
	switch t {
	case "string":
		return sampleString(n)
	case "int":
		return sampleInt(n)
	case "float":
		return sampleFloat(n)
	case "bool":
		return !strings.HasPrefix(n, "is_excluded") && !strings.Contains(n, "deleted")
	case "codedesc":
		return map[string]any{"code": "J", "description": "Firm Fixed Price"}
	case "map":
		return map[string]any{"source": "upstream", "count": 2.0}
	case "any":
		return "2025-03-14"
	case "[]string":
		return []any{sampleString(singular(n)), sampleString(singular(n)) + "-2"}
	case "[]int":
		return []any{sampleInt(singular(n)), sampleInt(singular(n)) + 1}
	case "[]float":
		return []any{sampleFloat(n), 250.5}
	case "[]map":
		return []any{map[string]any{"name": "Office of Acquisition Management", "amount": 1250.75}}
	case "[]any":
		return []any{"D302", map[string]any{"scheme": "NIGP", "code": "92045"}}
	}
	return nil
}

func has(n string, parts ...string) bool {
	for _, p := range parts {
		if strings.Contains(n, p) {
			return true
		}
	}
	return false
}

func sampleString(n string) string {
	switch {
	case has(n, "email"):
		return "contracting.officer@army.mil"
	case has(n, "phone", "fax"):
		return "410-555-0142"
	case has(n, "url", "link", "website", "href"):
		return "https://sam.gov/opp/4f2a9c1e8b7d4e0f9a1b2c3d4e5f6a7b/view"
	case n == "uei" || strings.HasSuffix(n, "_uei") || has(n, "ueisam"):
		return "ZQGGHJH74DW7"
	case has(n, "duns"):
		return "080037478"
	case has(n, "cage"):
		return "1ZWK7"
	case has(n, "uuid") || n == "organization_id" || strings.HasSuffix(n, "_uuid"):
		return "8597845d-2a4c-5acd-99ff-1f5fe348501e"
	case strings.HasSuffix(n, "_at") || has(n, "timestamp", "datetime", "_time", "modified", "report_date") || n == "time":
		return "2025-03-14T15:04:05Z"
	case has(n, "date", "deadline", "_on", "expiration", "posted", "closes", "opens"):
		return "2025-03-14"
	case has(n, "piid", "contract_number", "award_number"):
		return "W91CRB25C0012"
	case n == "key" || strings.HasSuffix(n, "_key"):
		return "CONT_AWD_W91CRB25C0012_9700_-NONE-_-NONE-"
	case has(n, "naics"):
		return "541512"
	case has(n, "psc", "product_or_service"):
		return "D302"
	case has(n, "cfda", "assistance_listing"):
		return "93.778"
	case has(n, "fiscal_year", "year"):
		return "2025"
	case has(n, "state"):
		return "VA"
	case has(n, "country"):
		return "USA"
	case has(n, "zip", "postal"):
		return "22314"
	case has(n, "address"):
		return "2800 Eisenhower Ave"
	case has(n, "city"):
		return "Alexandria"
	case has(n, "department_code"):
		return "9700"
	case has(n, "agency_code", "bureau_code"):
		return "2100"
	case has(n, "office_code"):
		return "W91CRB"
	case has(n, "set_aside"):
		return "SBA"
	case has(n, "symbol", "tas"):
		return "097-0100"
	case has(n, "code", "_id", "number", "identifier") || n == "id":
		return "A21"
	case has(n, "department_name"):
		return "Department of Defense"
	case has(n, "office_name"):
		return "W6QK ACC-APG"
	case has(n, "name", "title", "agency", "office", "department", "recipient", "awardee", "protester", "appellant", "judge"):
		return "Department of the Army"
	case has(n, "description", "text", "summary", "note", "digest", "snippet", "reason", "comment"):
		return "Base year of IT modernization support services for the program office."
	case n == "scheme":
		return "unspsc"
	case has(n, "status", "type", "kind", "category", "method", "source", "basis", "procedure"):
		return "active"
	}
	return "Engineering support services"
}

func sampleInt(n string) int {
	switch {
	case has(n, "fiscal_year", "year"):
		return 2025
	case has(n, "naics"):
		return 541512
	case has(n, "month", "period", "quarter"):
		return 9
	case has(n, "count", "number_of", "total", "n_", "size", "length", "chars", "pages"):
		return 37
	case has(n, "position", "sequence", "rank", "level", "version", "order"):
		return 2
	case has(n, "code", "_id") || n == "id":
		return 97
	}
	return 12
}

func sampleFloat(n string) float64 {
	switch {
	case has(n, "pct", "percent", "ratio", "share", "rate", "growth"):
		return 43.75
	case has(n, "count", "number"):
		return 4.0
	}
	return 1234567.89
}
