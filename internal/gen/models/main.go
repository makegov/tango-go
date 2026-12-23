// Command models generates the SDK's typed shaped models and their decode fixtures from the pinned shape contract.
//
// It reads contract.json, the Tango API's shape contract trimmed to each resource's shape tree, and types.json, the JSON type of every field in those trees.
// It refuses to run when the two disagree, so a model can't drift from the contract without this program failing.
// Run it with go generate from the module root; it rewrites the *_models.go files named in familyFiles and testdata/shaped_models.json.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// node is one object in the type map: its leaf types and its expands.
type node struct {
	Kind     string            `json:"kind,omitempty"`
	LeafInto string            `json:"leaf_into,omitempty"`
	Fields   map[string]string `json:"fields"`
	Expands  map[string]*node  `json:"expands"`
}

// shape is one object in the contract's shape tree.
// FieldTypes and Many are the response types the contract publishes; a contract from before it published them has neither, and the derivation types everything.
type shape struct {
	Fields     []string             `json:"fields"`
	Expands    map[string]*shape    `json:"expands"`
	FieldTypes map[string]fieldType `json:"field_types"`
	Many       *bool                `json:"many"`
}

// fieldType is the response type the contract publishes for one field: Type, and for an array, the type of its Items.
type fieldType struct {
	Type  string `json:"type"`
	Items string `json:"items"`
}

type contract struct {
	Meta      map[string]any    `json:"meta"`
	Resources map[string]*shape `json:"resources"`
}

var scalarTypes = map[string]string{
	"string": "*string", "date": "*Date", "datetime": "*time.Time", "int": "*int", "float": "*float64", "bool": "*bool", "map": "map[string]any", "any": "any",
	"[]string": "[]string", "[]int": "[]int", "[]float": "[]float64", "[]map": "[]map[string]any", "[]any": "[]any", "codedesc": "*CodeDescription",
}

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	dir := filepath.Join(root, "internal", "gen", "models")
	var con contract
	var obs observedTypes
	var fallback map[string]map[string]string
	must(readJSON(filepath.Join(dir, "contract.json"), &con))
	must(readJSON(filepath.Join(dir, "observed-types.json"), &obs))
	must(readJSON(filepath.Join(dir, "unobserved.json"), &fallback))

	types, errs := deriveTypes(con, obs, fallback)
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		fmt.Fprintf(os.Stderr, "models: %d fields observed-types.json and unobserved.json can't type\n", len(errs))
		os.Exit(1)
	}
	typeMap, err := json.MarshalIndent(types, "", " ")
	must(err)
	must(os.WriteFile(filepath.Join(dir, "types.json"), append(typeMap, '\n'), 0o644))

	g := newGenerator(types, con)
	if errs := g.checkContract(); len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		fmt.Fprintf(os.Stderr, "models: %d disagreements between types.json and contract.json\n", len(errs))
		os.Exit(1)
	}
	g.nameTypes()
	g.defineAll()
	for file, src := range g.emitFiles() {
		must(os.WriteFile(filepath.Join(root, file), src, 0o644))
	}
	fixtures, err := g.fixtures()
	must(err)
	must(os.WriteFile(filepath.Join(root, "testdata", "shaped_models.json"), fixtures, 0o644))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "models:", err)
		os.Exit(1)
	}
}

func readJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

// member is one field of a generated struct.
type member struct {
	json, goName, goType string
}

// def is one generated struct: its fields, the field a bare leaf decodes into, the families that use it, and its first path.
type def struct {
	members  []member
	leafInto string
	families map[string]bool
	usedBy   []string
	expands  []string
}

type generator struct {
	types   map[string]*node
	con     contract
	recName map[string]string
	family  map[string]string
	bySig   map[string]string
	occ     map[string][][2]string
	sigOrd  []string
	defs    map[string]*def
}

func newGenerator(types map[string]*node, con contract) *generator {
	g := &generator{types: types, con: con, recName: map[string]string{}, family: map[string]string{}, bySig: map[string]string{}, occ: map[string][][2]string{}, defs: map[string]*def{}}
	for _, r := range records {
		g.recName[r.key] = r.name
		g.family[r.key] = r.family
	}
	for key, s := range synthetic {
		base := cloneNode(types[s.base])
		extra := types[key]
		for f, t := range extra.Fields {
			base.Fields[f] = t
		}
		for e, c := range extra.Expands {
			if c.Kind == "" {
				c.Kind = "list"
			}
			base.Expands[e] = c
		}
		types[key] = base
	}
	for _, n := range types {
		delete(n.Fields, "*")
	}
	return g
}

func cloneNode(n *node) *node {
	out := &node{Kind: n.Kind, LeafInto: n.LeafInto, Fields: map[string]string{}, Expands: map[string]*node{}}
	for k, v := range n.Fields {
		out.Fields[k] = v
	}
	for k, v := range n.Expands {
		out.Expands[k] = cloneNode(v)
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

// contractShape returns the contract subtree a record's keys must cover.
func (g *generator) contractShape(key string) *shape {
	if s, ok := synthetic[key]; ok {
		return g.con.Resources[s.contractKey].Expands[s.contractPath]
	}
	return g.con.Resources[key]
}

// checkContract reports every key the type map and the contract disagree on, for every record.
func (g *generator) checkContract() []string {
	var errs []string
	for _, r := range records {
		n, s := g.types[r.key], g.contractShape(r.key)
		if n == nil || s == nil {
			errs = append(errs, fmt.Sprintf("%s: missing from types.json or contract.json", r.key))
			continue
		}
		var allowed []string
		if syn, ok := synthetic[r.key]; ok {
			allowed = syn.routeOnly
		}
		errs = append(errs, g.compare(r.key, "", n, s, allowed)...)
	}
	return errs
}

func (g *generator) compare(key, path string, n *node, s *shape, routeOnly []string) []string {
	routeOnly = append(slices.Clone(routeOnly), extraKeys(key, path)...)
	var errs []string
	want := map[string]bool{}
	for _, f := range s.Fields {
		if f != "*" {
			want[f] = true
		}
	}
	for f := range n.Fields {
		if !want[f] && !slices.Contains(routeOnly, f) {
			errs = append(errs, fmt.Sprintf("%s:%s: types.json has a field the contract doesn't", key, join(path, f)))
		}
	}
	for f := range want {
		if _, ok := n.Fields[f]; !ok {
			errs = append(errs, fmt.Sprintf("%s:%s: the contract has a field types.json doesn't type", key, join(path, f)))
		}
	}
	for e := range n.Expands {
		if _, ok := s.Expands[e]; !ok && !slices.Contains(routeOnly, e) {
			errs = append(errs, fmt.Sprintf("%s:%s: types.json has an expand the contract doesn't", key, join(path, e)))
		}
	}
	for _, e := range sortedKeys(s.Expands) {
		c, ok := n.Expands[e]
		p := join(path, e)
		if !ok {
			errs = append(errs, fmt.Sprintf("%s:%s: the contract has an expand types.json doesn't type", key, p))
			continue
		}
		if target, ok := reuse[[2]string{key, p}]; ok {
			if rec, ok := reuseRecord[target]; ok {
				errs = append(errs, coveredBy(key, p, s.Expands[e], g.contractShape(rec))...)
			}
			continue
		}
		errs = append(errs, g.compare(key, p, c, s.Expands[e], nil)...)
	}
	return errs
}

// coveredBy reports the keys of sub that the reused model's contract tree lacks.
func coveredBy(key, path string, sub, model *shape) []string {
	var errs []string
	for _, f := range sub.Fields {
		if f != "*" && !slices.Contains(model.Fields, f) {
			errs = append(errs, fmt.Sprintf("%s:%s: reused model has no field %q", key, path, f))
		}
	}
	for e, c := range sub.Expands {
		m, ok := model.Expands[e]
		if !ok {
			errs = append(errs, fmt.Sprintf("%s:%s: reused model has no expand %q", key, path, e))
			continue
		}
		errs = append(errs, coveredBy(key, join(path, e), c, m)...)
	}
	return errs
}

var splitName = regexp.MustCompile(`[_.]+`)
var camelBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// goName turns a JSON key into an exported Go name, spelling initialisms the Go way.
func goName(name string) string {
	var b strings.Builder
	for _, part := range splitName.Split(name, -1) {
		for _, p := range strings.Split(camelBoundary.ReplaceAllString(part, "$1 $2"), " ") {
			if p == "" {
				continue
			}
			if init, ok := initialisms[strings.ToLower(p)]; ok {
				b.WriteString(init)
				continue
			}
			b.WriteString(strings.ToUpper(p[:1]) + p[1:])
		}
	}
	return b.String()
}

func singular(s string) string {
	switch {
	case strings.HasSuffix(s, "ies"):
		return s[:len(s)-3] + "y"
	case strings.HasSuffix(s, "ses"), strings.HasSuffix(s, "ss"):
		return s
	case strings.HasSuffix(s, "s"):
		return s[:len(s)-1]
	}
	return s
}

// sig is a node's structure, so two expands with the same fields, types, and children share one Go type.
func sig(n *node) string {
	var b strings.Builder
	for _, f := range sortedKeys(n.Fields) {
		fmt.Fprintf(&b, "%s:%s;", f, n.Fields[f])
	}
	for _, e := range sortedKeys(n.Expands) {
		fmt.Fprintf(&b, "%s:%s{%s};", e, n.Expands[e].Kind, sig(n.Expands[e]))
	}
	return b.String()
}

func subset(n *node) string {
	if len(n.Expands) > 0 || len(n.Fields) == 0 || (n.LeafInto != "" && n.LeafInto != "code") {
		return ""
	}
	for _, st := range subsetTypes {
		fits := true
		for f, t := range n.Fields {
			if st.fields[f] != t {
				fits = false
				break
			}
		}
		if fits {
			return st.name
		}
	}
	return ""
}

func empty(n *node) bool { return len(n.Fields) == 0 && len(n.Expands) == 0 }

// skipped reports whether an expand reuses another model rather than getting a type of its own.
func skipped(key, path, name string, c *node) bool {
	_, reused := reuse[[2]string{key, path}]
	_, reusedByName := reuseAnyKey[name]
	return reused || reusedByName || subset(c) != "" || empty(c)
}

func (g *generator) collect(key string, n *node, path string) {
	for _, e := range sortedKeys(n.Expands) {
		c, p := n.Expands[e], join(path, e)
		if skipped(key, p, e, c) {
			continue
		}
		s := sig(c)
		if _, seen := g.occ[s]; !seen {
			g.sigOrd = append(g.sigOrd, s)
		}
		g.occ[s] = append(g.occ[s], [2]string{key, p})
		g.collect(key, c, p)
	}
}

// nameTypes names every distinct expand structure: a curated name when one of its paths has one, else one built from its first path.
func (g *generator) nameTypes() {
	for _, r := range records {
		g.collect(r.key, g.types[r.key], "")
	}
	seen := map[string]string{}
	for _, s := range g.sigOrd {
		lst := g.occ[s]
		name := ""
		for _, kp := range lst {
			if c, ok := curated[kp]; ok {
				name = c
			}
		}
		if name == "" {
			key, p := lst[0][0], lst[0][1]
			segs := strings.Split(p, ".")
			n := g.types[key]
			for _, seg := range segs[:len(segs)-1] {
				n = n.Expands[seg]
			}
			last := segs[len(segs)-1]
			if n.Expands[last].Kind == "list" {
				last = singular(last)
			}
			name = strings.TrimSuffix(g.recName[key], "Record")
			for _, seg := range segs[:len(segs)-1] {
				name += goName(seg)
			}
			name += goName(last)
		}
		if prev, dup := seen[name]; dup {
			must(fmt.Errorf("two structures both named %s (%s and %s)", name, prev, s))
		}
		seen[name] = s
		g.bySig[s] = name
	}
}

func (g *generator) expandType(key, path, name string, c *node) string {
	p := join(path, name)
	var base string
	switch {
	case reuse[[2]string{key, p}] != "":
		base = reuse[[2]string{key, p}]
	case reuseAnyKey[name] != "":
		base = reuseAnyKey[name]
	case subset(c) != "":
		base = subset(c)
	case empty(c):
		if c.Kind == "list" {
			return "[]map[string]any"
		}
		return "map[string]any"
	default:
		base = g.bySig[sig(c)]
	}
	if c.Kind == "list" {
		return "[]" + base
	}
	return "*" + base
}

func (g *generator) members(key string, n *node, path string) []member {
	var out []member
	for f, t := range n.Fields {
		if _, isExpand := n.Expands[f]; isExpand {
			continue
		}
		goType, ok := fieldOverride[[2]string{key, join(path, f)}]
		if !ok {
			goType, ok = scalarTypes[t]
		}
		if !ok {
			must(fmt.Errorf("%s:%s: unknown type %q", key, join(path, f), t))
		}
		out = append(out, member{json: f, goName: goName(f), goType: goType})
	}
	for e, c := range n.Expands {
		out = append(out, member{json: e, goName: goName(e), goType: g.expandType(key, path, e, c)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].json < out[j].json })
	for i := 1; i < len(out); i++ {
		if out[i].goName == out[i-1].goName || out[i].goName == "Extra" {
			must(fmt.Errorf("%s:%s: Go name %s collides", key, path, out[i].goName))
		}
	}
	return out
}

func (g *generator) define(key string, n *node, path, name string) {
	d, ok := g.defs[name]
	if !ok {
		d = &def{members: g.members(key, n, path), families: map[string]bool{}}
		g.defs[name] = d
	}
	d.families[g.family[key]] = true
	if rec := g.recName[key]; rec != name && !slices.Contains(d.usedBy, rec) {
		d.usedBy = append(d.usedBy, rec)
	}
	for _, e := range sortedKeys(n.Expands) {
		c, p := n.Expands[e], join(path, e)
		if skipped(key, p, e, c) {
			continue
		}
		cn := g.bySig[sig(c)]
		g.define(key, c, p, cn)
		if !slices.Contains(g.defs[cn].expands, e) {
			g.defs[cn].expands = append(g.defs[cn].expands, e)
		}
		if c.LeafInto != "" {
			if prev := g.defs[cn].leafInto; prev != "" && prev != c.LeafInto {
				must(fmt.Errorf("%s: bare leaf decodes into both %s and %s", cn, prev, c.LeafInto))
			}
			g.defs[cn].leafInto = c.LeafInto
		}
	}
}

func (g *generator) defineAll() {
	for _, r := range records {
		g.define(r.key, g.types[r.key], "", r.name)
	}
	for _, ls := range leafStructs {
		d := &def{families: map[string]bool{}, leafInto: ls.leafInto}
		for f, t := range ls.fields {
			goType, ok := scalarTypes[t]
			if !ok {
				goType = t
			}
			d.members = append(d.members, member{json: f, goName: goName(f), goType: goType})
		}
		sort.Slice(d.members, func(i, j int) bool { return d.members[i].json < d.members[j].json })
		g.defs[ls.name] = d
	}
	for k, goType := range fieldOverride {
		name := strings.TrimLeft(goType, "*[]")
		if d, ok := g.defs[name]; ok && !slices.Contains(d.usedBy, g.recName[k[0]]) {
			d.usedBy = append(d.usedBy, g.recName[k[0]])
			d.families[g.family[k[0]]] = true
		}
	}
	for _, ls := range leafStructs {
		for _, m := range g.defs[ls.name].members {
			if inner, ok := g.defs[strings.TrimLeft(m.goType, "*[]")]; ok {
				for f := range g.defs[ls.name].families {
					inner.families[f] = true
				}
				inner.usedBy = append(inner.usedBy, g.defs[ls.name].usedBy...)
			}
		}
	}
}

func oxford(xs []string) string {
	switch len(xs) {
	case 0:
		return ""
	case 1:
		return xs[0]
	case 2:
		return xs[0] + " and " + xs[1]
	}
	return strings.Join(xs[:len(xs)-1], ", ") + ", and " + xs[len(xs)-1]
}

func (g *generator) typeDoc(name string, d *def) string {
	for _, r := range records {
		if r.name == name {
			return fmt.Sprintf("// %s is %s\n// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.\n", name, r.doc)
		}
	}
	for _, ls := range leafStructs {
		if ls.name == name {
			return fmt.Sprintf("// %s is %s\n", name, ls.doc)
		}
	}
	exps := make([]string, len(d.expands))
	for i, e := range slices.Sorted(slices.Values(d.expands)) {
		exps[i] = "`" + e + "`"
	}
	noun := "expand"
	if len(exps) > 1 {
		noun = "expands"
	}
	doc := fmt.Sprintf("// %s is the %s %s of %s.\n", name, oxford(exps), noun, oxford(d.usedBy))
	if routes, ok := alsoReturnedBy[name]; ok {
		verb := "return"
		if len(routes) == 1 {
			verb = "returns"
		}
		doc += fmt.Sprintf("// %s %s it too.\n", oxford(routes), verb)
	}
	if note, ok := typeNotes[name]; ok {
		doc += "// " + note + "\n"
	}
	return doc
}

func (g *generator) emitType(b *bytes.Buffer, name string, d *def) {
	b.WriteString(g.typeDoc(name, d))
	fmt.Fprintf(b, "type %s struct {\n", name)
	for _, m := range d.members {
		fmt.Fprintf(b, "\t%s %s `json:\"%s,omitempty\"`\n", m.goName, m.goType, m.json)
	}
	b.WriteString("\n\tExtra map[string]any `json:\"-\"`\n}\n\n")
	recv := strings.ToLower(name[:1])
	if d.leafInto != "" {
		field := ""
		for _, m := range d.members {
			if m.json == d.leafInto {
				field = m.goName
			}
		}
		why := "the bare string a shape naming the field without parentheses returns"
		if isLeafStruct(name) {
			why = "a bare string"
		}
		fmt.Fprintf(b, "// UnmarshalJSON also accepts %s, into %s.\n", why, field)
		fmt.Fprintf(b, "func (%s *%s) UnmarshalJSON(data []byte) error {\n\tif bare, ok := bareString(data); ok {\n\t\t%s.%s = &bare\n\t\treturn nil\n\t}\n\treturn unmarshalShaped(data, %s)\n}\n\n", recv, name, recv, field, recv)
	} else {
		fmt.Fprintf(b, "// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.\nfunc (%s *%s) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, %s) }\n\n", recv, name, recv)
	}
	fmt.Fprintf(b, "// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.\nfunc (%s %s) MarshalJSON() ([]byte, error) { return marshalShaped(%s) }\n\n", recv, name, recv)
}

func isLeafStruct(name string) bool {
	return slices.ContainsFunc(leafStructs, func(ls leafStruct) bool { return ls.name == name })
}

// emitFiles renders every generated file: records in their listed order, then nested types by name.
func (g *generator) emitFiles() map[string][]byte {
	var order []string
	isRecord := map[string]bool{}
	for _, r := range records {
		order = append(order, r.name)
		isRecord[r.name] = true
	}
	var nested []string
	for name := range g.defs {
		if !isRecord[name] {
			nested = append(nested, name)
		}
	}
	sort.Strings(nested)
	bodies := map[string]*bytes.Buffer{}
	for _, name := range append(order, nested...) {
		d := g.defs[name]
		if handwritten[name] {
			continue
		}
		fam := "shared"
		if len(d.families) == 1 {
			for f := range d.families {
				fam = f
			}
		}
		file := familyFiles[fam]
		if bodies[file] == nil {
			bodies[file] = &bytes.Buffer{}
		}
		g.emitType(bodies[file], name, d)
	}
	out := map[string][]byte{}
	for file, body := range bodies {
		imports := ""
		if strings.Contains(body.String(), "time.Time") {
			imports = "import \"time\"\n\n"
		}
		src := "// Code generated by go run ./internal/gen/models; DO NOT EDIT.\n\npackage tango\n\n" + imports + body.String()
		formatted, err := format.Source([]byte(src))
		must(err)
		out[file] = formatted
	}
	return out
}
