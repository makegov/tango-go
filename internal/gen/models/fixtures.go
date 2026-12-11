package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// fixtures builds two rows per record from the contract's shape tree, every key filled with a value shaped like what the API sends for it.
// decoded holds each value in its field's one form, the one the model re-encodes it as; sent holds the other form the API may send it in, where its concept has one: a code as a JSON number, a count or an amount as a string, a flag as "Y" or "N", a date as YYYYMMDD, and a datetime without its UTC offset.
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
		out[r.name] = map[string]any{"sent": row.sent, "decoded": row.decoded}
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

// pair is one value in the form the API may send it and the form the model re-encodes it as.
type pair struct {
	sent, decoded any
}

func same(v any) pair { return pair{v, v} }

func (g *generator) row(key string, n *node, s *shape, path string, routeOnly []string) (pair, error) {
	sent, decoded := map[string]any{}, map[string]any{}
	set := func(k string, p pair) { sent[k], decoded[k] = p.sent, p.decoded }
	keys := append([]string{}, s.Fields...)
	keys = append(keys, routeOnly...)
	keys = append(keys, extraKeys(key, path)...)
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
				return pair{}, fmt.Errorf("%s:%s: %w", key, p, err)
			}
			set(f, v)
			continue
		}
		t, ok := n.Fields[f]
		if !ok {
			return pair{}, fmt.Errorf("%s:%s: no type for a contract field", key, p)
		}
		set(f, sample(f, t))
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
				return pair{}, err
			}
			set(e, wrap(c.Kind, child))
			continue
		}
		child, err := g.row(key, c, sub, p, nil)
		if err != nil {
			return pair{}, err
		}
		set(e, wrap(c.Kind, child))
	}
	return pair{sent, decoded}, nil
}

func wrap(kind string, child pair) pair {
	if kind == "list" {
		return pair{[]any{child.sent}, []any{child.decoded}}
	}
	return child
}

// overrideSample fills a leaf typed by fieldOverride with a value of the struct the tango writer produces.
func overrideSample(goType string) (pair, error) {
	base := strings.TrimLeft(goType, "*[]")
	var v pair
	switch base {
	case "BudgetSourceAnomaly":
		v = same(map[string]any{
			"code": "contract_exceeds_obligations", "field": "contract_obligated", "bound_field": "obligated_total", "action": "capped",
			"reported_value": 73470455401.8, "served_value": 4748670061.77, "likely_cause": "single_row_outlier",
			"affected_fields": []any{"contract_obligated", "contract_share_of_obligated"},
			"source": map[string]any{"dataset": "usaspending_file_c", "fiscal_year": 2024, "rows": []any{map[string]any{
				"fiscal_period": 12, "piid": "70Z02324C93210001", "parent_piid": "70Z02319D93200001", "tas": "020-X-4159-000",
				"reporting_agency_id": "020", "transaction_obligated_amount": 68721785340.03, "file_c_source": "award",
			}}},
		})
	case "AssistanceRecipientOwner":
		v = same(map[string]any{"uei": "PARENT12345A", "duns": "080037479", "legal_business_name": "HAMMER HOLDINGS", "legal_business_name_raw": "Hammer Holdings"})
	case "AssistanceRecipientBusinessType":
		v = same(map[string]any{"code": "R", "description": "Small Business"})
	case "SledRevisionChanges":
		changes := func(due string) map[string]any {
			return map[string]any{
				"title":          map[string]any{"from": "Roof Repair", "to": "Roof Replacement"},
				"description":    map[string]any{"from": "Replace the roof.", "to": map[string]any{"truncated": "Base year of IT modernization support services for the program office.", "length": 1089}},
				"contact_name":   map[string]any{"from": nil, "to": "Pat Lee"},
				"due_date":       map[string]any{"from": due, "to": "2025-03-21T15:04:05Z"},
				"category_codes": map[string]any{"from": []any{"91536"}, "to": []any{"91536", "92045"}},
				"files":          map[string]any{"added": []any{"addendum-1.pdf"}, "removed": []any{"specs-v1.pdf"}, "replaced": []any{"pricing.xlsx"}},
			}
		}
		decoded := changes("2025-03-14T15:04:05Z")
		delete(decoded["contact_name"].(map[string]any), "from")
		v = pair{changes("2025-03-14T15:04:05"), decoded}
	case "AwardOffice":
		v = same(map[string]any{"office_code": "W91CRB", "office_name": "W6QK ACC-APG", "agency_code": "2100", "agency_name": "Department of the Army", "department_code": "9700", "department_name": "Department of Defense", "organization_id": "7c1f9e3a-0f0b-5a54-9a7d-1f2e3d4c5b6a"})
	default:
		for _, ls := range leafStructs {
			if ls.name == base {
				v = leafSample(ls)
			}
		}
		if v.decoded == nil {
			return pair{}, fmt.Errorf("no sample for %s", goType)
		}
	}
	if strings.HasPrefix(goType, "[]") {
		return pair{[]any{v.sent}, []any{v.decoded}}, nil
	}
	return v, nil
}

func leafSample(ls leafStruct) pair {
	sent, decoded := map[string]any{}, map[string]any{}
	for f, t := range ls.fields {
		if _, scalar := scalarTypes[t]; scalar {
			p := sample(f, t)
			sent[f], decoded[f] = p.sent, p.decoded
			continue
		}
		for _, inner := range leafStructs {
			if "[]"+inner.name == t {
				p := leafSample(inner)
				sent[f], decoded[f] = []any{p.sent}, []any{p.decoded}
			}
		}
	}
	return pair{sent, decoded}
}

// sample is a value of JSON type t shaped like what the API sends under a key named name, with the other form the API may send it in.
func sample(name, t string) pair {
	n := strings.ToLower(name)
	switch t {
	case "string":
		return codeForm(sampleString(n))
	case "date":
		return pair{"20250314", "2025-03-14"}
	case "datetime":
		return pair{"2025-03-14T15:04:05", "2025-03-14T15:04:05Z"}
	case "int":
		i := sampleInt(n)
		return pair{strconv.Itoa(i), i}
	case "float":
		f := sampleFloat(n)
		return pair{strconv.FormatFloat(f, 'f', -1, 64), f}
	case "bool":
		b := !strings.HasPrefix(n, "is_excluded") && !strings.Contains(n, "deleted")
		return pair{map[bool]string{true: "Y", false: "N"}[b], b}
	case "codedesc":
		return same(map[string]any{"code": "J", "description": "Firm Fixed Price"})
	case "map":
		return same(map[string]any{"source": "upstream", "count": 2.0})
	case "any":
		return same("2025-03-14")
	case "[]string":
		return list(codeForm(sampleString(singular(n))), codeForm(sampleString(singular(n))+"-2"))
	case "[]int":
		i := sampleInt(singular(n))
		return list(pair{strconv.Itoa(i), i}, pair{strconv.Itoa(i + 1), i + 1})
	case "[]float":
		f := sampleFloat(n)
		return list(pair{strconv.FormatFloat(f, 'f', -1, 64), f}, pair{"250.5", 250.5})
	case "[]map":
		return same([]any{map[string]any{"name": "Office of Acquisition Management", "amount": 1250.75}})
	case "[]any":
		return same([]any{"D302", map[string]any{"scheme": "NIGP", "code": "92045"}})
	}
	return pair{}
}

// codeForm sends a string of digits with no leading zero as the JSON number a source can send a code as.
func codeForm(s string) pair {
	if s != "" && s[0] != '0' && strings.Trim(s, "0123456789") == "" {
		return pair{json.Number(s), s}
	}
	return same(s)
}

func list(items ...pair) pair {
	var sent, decoded []any
	for _, p := range items {
		sent = append(sent, p.sent)
		decoded = append(decoded, p.decoded)
	}
	return pair{sent, decoded}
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
