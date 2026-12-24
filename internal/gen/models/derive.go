package main

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// observedPath is one path's entry in observed-types.json: the JSON types prod sent there and, for strings, what they looked like.
type observedPath struct {
	Types        []string            `json:"types"`
	StringKind   any                 `json:"string_kind"`
	TypesByShape map[string][]string `json:"types_by_shape"`
}

type observedTypes struct {
	Resources map[string]map[string]observedPath `json:"resources"`
}

// deriver builds types.json: each field's type comes from the response type the contract publishes for it, and where the contract says unknown or nothing, from the JSON types prod sent for it (observed-types.json), read through the concept rules in config.go, and from the API's model field type (unobserved.json) where prod never sent a value.
type deriver struct {
	con      contract
	obs      observedTypes
	fallback map[string]map[string]string
	used     map[[2]string]bool
	errs     []string
}

// seen is what every location of a path sent: its JSON types, its string kinds, and whether the default shape sent a bare string where the full shape sent an object.
type seen struct {
	types        map[string]bool
	kinds        map[string]bool
	bareOrObject bool
}

func (s seen) only(types ...string) bool {
	if len(s.types) == 0 {
		return false
	}
	for t := range s.types {
		if !slices.Contains(types, t) {
			return false
		}
	}
	return true
}

func deriveTypes(con contract, obs observedTypes, fallback map[string]map[string]string) (map[string]*node, []string) {
	d := &deriver{con: con, obs: obs, fallback: fallback, used: map[[2]string]bool{}}
	out := map[string]*node{}
	for _, r := range records {
		if _, ok := synthetic[r.key]; ok {
			continue
		}
		s := con.Resources[r.key]
		if s == nil {
			d.errs = append(d.errs, fmt.Sprintf("%s: not in contract.json", r.key))
			continue
		}
		out[r.key] = d.build(r.key, s, "", "")
	}
	for key, syn := range synthetic {
		out[key] = d.buildSynthetic(key, syn.base, con.Resources[syn.contractKey].Expands[syn.contractPath], syn.routeOnly)
	}
	for key, paths := range fallback {
		for path := range paths {
			if !d.used[[2]string{key, path}] {
				d.errs = append(d.errs, fmt.Sprintf("%s:%s: unobserved.json types a path the derivation never reads", key, path))
			}
		}
	}
	for k := range flagFields {
		if !d.used[k] {
			d.errs = append(d.errs, fmt.Sprintf("%s:%s: flagFields names a field the derivation never reads", k[0], k[1]))
		}
	}
	unifyChoiceCodes(out)
	d.errs = append(d.errs, d.checkLeafStructs(out)...)
	sort.Strings(d.errs)
	return out, d.errs
}

// unifyChoiceCodes types as codedesc every string field of a choiceCodeRecords record whose name is a {code, description} object on any of them.
func unifyChoiceCodes(types map[string]*node) {
	names := map[string]bool{}
	var collect func(n *node)
	collect = func(n *node) {
		for f, t := range n.Fields {
			if t == "codedesc" {
				names[f] = true
			}
		}
		for e, c := range n.Expands {
			if len(c.Expands) == 0 && len(c.Fields) > 0 && !slices.ContainsFunc(sortedKeys(c.Fields), func(f string) bool { return f != "code" && f != "description" }) {
				names[e] = true
			}
			collect(c)
		}
	}
	var retype func(n *node)
	retype = func(n *node) {
		for f, t := range n.Fields {
			if t == "string" && names[f] {
				n.Fields[f] = "codedesc"
			}
		}
		for _, c := range n.Expands {
			retype(c)
		}
	}
	for _, k := range choiceCodeRecords {
		collect(types[k])
	}
	for _, k := range choiceCodeRecords {
		retype(types[k])
	}
}

// locations lists every observed resource and path that carries key's opath: the record's own sources, and, inside an expand listed in payloads, every other expand and route that returns the same payload.
func locations(key, opath string) []source {
	var out []source
	add := func(src source, path string) {
		if src.prefix != "" {
			path = src.prefix + "." + path
		}
		out = append(out, source{src.resource, path})
	}
	for _, src := range observedSourcesOf(key) {
		add(src, opath)
	}
	for _, p := range payloads {
		for _, at := range p.expands {
			rest, ok := strings.CutPrefix(opath, at[1]+"[].")
			if at[0] != key || !ok {
				continue
			}
			for _, other := range p.expands {
				if other == at {
					continue
				}
				for _, src := range observedSourcesOf(other[0]) {
					add(src, other[1]+"[]."+rest)
				}
			}
			for _, route := range p.routes {
				add(source{route, ""}, rest)
			}
		}
	}
	return out
}

// look merges what every location of key's opath sent, opath being an observed path with [] after each list.
func (d *deriver) look(key, opath string) seen {
	s := seen{types: map[string]bool{}, kinds: map[string]bool{}}
	for _, loc := range locations(key, opath) {
		for _, p := range d.observedAt(loc.resource, loc.prefix) {
			s.add(p)
		}
	}
	return s
}

func (s *seen) add(p observedPath) {
	if slices.Contains(p.TypesByShape["default"], "string") && slices.Contains(p.TypesByShape["full"], "object") {
		s.bareOrObject = true
	}
	for _, t := range p.Types {
		if t != "null" {
			s.types[t] = true
		}
	}
	switch k := p.StringKind.(type) {
	case string:
		s.kinds[k] = true
	case []any:
		for _, x := range k {
			s.kinds[x.(string)] = true
		}
	}
}

// observedAt returns what a resource sent at path, or, when the path sits inside a map observed-types.json collapses to `*` because its keys are data, what the map's values held.
func (d *deriver) observedAt(resource, path string) []observedPath {
	res := d.obs.Resources[resource]
	if p, ok := res[path]; ok {
		return []observedPath{p}
	}
	segs := strings.Split(path, ".")
	var out []observedPath
	for _, wild := range sortedKeys(res) {
		if !strings.Contains(wild, "*") {
			continue
		}
		w := strings.Split(wild, ".")
		if len(w) != len(segs) {
			continue
		}
		match := true
		for i := range w {
			list := strings.HasSuffix(segs[i], "[]")
			if w[i] != segs[i] && !(w[i] == "*" && !list) && !(w[i] == "*[]" && list) {
				match = false
				break
			}
		}
		if match {
			out = append(out, res[wild])
		}
	}
	return out
}

var segmentEnd = regexp.MustCompile(`[.\[]`)

// children lists the keys every location of key's opath sent under the object there.
func (d *deriver) children(key, opath string) map[string]bool {
	out := map[string]bool{}
	for _, loc := range locations(key, opath) {
		for p := range d.obs.Resources[loc.resource] {
			if rest, ok := strings.CutPrefix(p, loc.prefix+"."); ok {
				out[segmentEnd.Split(rest, 2)[0]] = true
			}
		}
	}
	return out
}

func (d *deriver) build(key string, s *shape, cpath, opath string) *node {
	n := &node{Fields: map[string]string{}, Expands: map[string]*node{}}
	fields := append(slices.Clone(s.Fields), extraKeys(key, strings.TrimSuffix(cpath, "."))...)
	for _, f := range fields {
		switch {
		case f == "*":
		case s.Expands[f] != nil:
			n.Fields[f] = "same"
		default:
			n.Fields[f] = d.typedLeaf(key, cpath+f, opath+f, f, s.FieldTypes[f])
		}
	}
	for _, e := range sortedKeys(s.Expands) {
		n.Expands[e] = d.expand(key, s.Expands[e], cpath+e, opath+e)
	}
	return n
}

func (d *deriver) expand(key string, s *shape, cpath, opath string) *node {
	at := d.look(key, opath)
	var kind string
	switch {
	case s.Many != nil:
		d.markFallback(key, cpath)
		kind = "object"
		if *s.Many {
			kind = "list"
		}
		if len(at.types) > 0 && at.types["array"] != *s.Many {
			d.errs = append(d.errs, fmt.Sprintf("%s:%s: the contract's many is %t, but prod sent %v", key, cpath, *s.Many, sortedKeys(at.types)))
		}
	case at.types["array"]:
		kind = "list"
	case at.types["object"]:
		kind = "object"
	default:
		switch t := d.fromModel(key, cpath); t {
		case "list", "object":
			kind = t
		default:
			d.errs = append(d.errs, fmt.Sprintf("%s:%s: prod never sent this expand; unobserved.json must name its model field as object or list, not %q", key, cpath, t))
			kind = "object"
		}
	}
	var c *node
	if _, ok := reuseRecord[reuse[[2]string{key, cpath}]]; ok {
		c = &node{Fields: map[string]string{}, Expands: map[string]*node{}}
	} else {
		sub := opath
		if kind == "list" {
			sub += "[]"
		}
		c = d.build(key, s, cpath+".", sub+".")
	}
	c.Kind = kind
	if label, ok := bareLeaf[[2]string{key, cpath}]; ok {
		c.LeafInto = label
	} else if at.bareOrObject {
		c.LeafInto = "code"
	}
	return c
}

// flag returns the flagFields entry that covers a field, its own or a payload sibling's.
func (d *deriver) flag(key, cpath string) ([2]string, bool) {
	for _, at := range payloadSiblings(key, cpath) {
		if flagFields[at] {
			return at, true
		}
	}
	return [2]string{}, false
}

// contractScalars maps the contract's scalar response types to the type map's; a uuid and a time of day have no Go type of their own and stay strings, and a decimal is an amount the API sends as a decimal string.
var contractScalars = map[string]string{
	"string": "string", "uuid": "string", "time": "string", "integer": "int", "number": "float", "decimal": "float", "boolean": "bool", "date": "date", "datetime": "datetime",
}

// contractItems maps an array's item type to the type map's list types; a list of dates stays a []string, as the derivation types one.
var contractItems = map[string]string{
	"string": "[]string", "uuid": "[]string", "time": "[]string", "date": "[]string", "datetime": "[]string", "integer": "[]int", "number": "[]float", "decimal": "[]float", "object": "[]map",
}

// typedLeaf types one field from the response type the contract publishes for it, and from the derivation when the contract says unknown or nothing.
// A flagFields entry still wins, and the concept rules still apply, so a code stays a string whatever the contract calls it.
// A type coarser than the type map's takes the derivation's finer one when the two agree: a string every sampled value of which was a date or datetime, an object prod sent as {code, description}, an array or json value whose items prod sent.
// A contract type that contradicts the JSON prod sent fails the run rather than typing a field its values can't decode into, or retyping a field the SDK already publishes: a scalar or an array's items whose final type is outside the family of what prod sent, or a scalar where prod sent an object or a list or the reverse.
func (d *deriver) typedLeaf(key, cpath, opath, name string, ft fieldType) string {
	if _, flagged := d.flag(key, cpath); flagged || ft.Type == "" || ft.Type == "unknown" {
		return d.leaf(key, cpath, opath, name)
	}
	d.markFallback(key, cpath)
	sent := d.look(key, opath).types
	derived, ok := d.tryLeaf(key, cpath, opath, name)
	contradicts := func(fits bool) {
		if len(sent) > 0 && !fits {
			d.errs = append(d.errs, fmt.Sprintf("%s:%s: the contract types it %s, but prod sent %v", key, cpath, ft.Type, sortedKeys(sent)))
		}
	}
	if t, isScalar := contractScalars[ft.Type]; isScalar {
		t = d.concept(key, cpath, name, t)
		if t == "string" && ok && (derived == "date" || derived == "datetime") {
			t = derived
		}
		contradicts(fitsSent(t, derived, ok, sent))
		return t
	}
	switch ft.Type {
	case "object":
		contradicts(sent["object"] || derived == "map" || derived == "codedesc")
		if ok && (derived == "map" || derived == "codedesc") {
			return derived
		}
		return "map"
	case "array":
		contradicts(sent["array"] || strings.HasPrefix(derived, "[]"))
		if t, known := contractItems[ft.Items]; known {
			t = d.concept(key, cpath, name, t)
			items := d.look(key, opath+"[]").types
			derivedItem, itemOK := strings.CutPrefix(derived, "[]")
			if len(items) > 0 && !fitsSent(strings.TrimPrefix(t, "[]"), derivedItem, ok && itemOK, items) {
				d.errs = append(d.errs, fmt.Sprintf("%s:%s: the contract types its items %s, but prod sent items %v", key, cpath, ft.Items, sortedKeys(items)))
			}
			return t
		}
		if ok && strings.HasPrefix(derived, "[]") {
			return derived
		}
		return "[]any"
	case "json":
		if ok {
			return derived
		}
		return "any"
	}
	d.errs = append(d.errs, fmt.Sprintf("%s:%s: the contract types it %q, which no rule maps", key, cpath, ft.Type))
	return d.leaf(key, cpath, opath, name)
}

// sentFamilies lists the JSON types each type map scalar holds without a convention.
var sentFamilies = map[string][]string{
	"string": {"string"}, "date": {"string"}, "datetime": {"string"}, "int": {"integer"}, "float": {"integer", "number"}, "bool": {"boolean"}, "map": {"object"},
}

// fitsSent reports whether chosen, a field's or an array item's final type, holds every JSON type prod sent there.
// The derivation's own type stands for the conventions (a code as a string, an amount as a float, a count as an integer): chosen fits when it matches the derivation, or when it is a float the derivation typed an integer.
// A date or datetime that differs from the derivation never fits: prod's strings weren't that kind, and a datetime can't parse a date-only value nor a Date free text.
func fitsSent(chosen, derived string, derivedOK bool, sent map[string]bool) bool {
	if chosen == "any" || derivedOK && (chosen == derived || chosen == "float" && derived == "int") {
		return true
	}
	if derivedOK && (chosen == "date" || chosen == "datetime") {
		return false
	}
	for t := range sent {
		if !slices.Contains(sentFamilies[chosen], t) {
			return false
		}
	}
	return true
}

// tryLeaf returns the derivation's type for a field, and false, recording nothing, when the derivation can't type it.
func (d *deriver) tryLeaf(key, cpath, opath, name string) (string, bool) {
	before := len(d.errs)
	t := d.leaf(key, cpath, opath, name)
	ok := len(d.errs) == before
	d.errs = d.errs[:before]
	return t, ok
}

// markFallback counts a field's unobserved.json entry as read when the contract types the field, so the entry can stay as the fallback for a contract that doesn't.
func (d *deriver) markFallback(key, cpath string) {
	for _, at := range payloadSiblings(key, cpath) {
		if _, ok := d.fallback[at[0]][at[1]]; ok {
			d.used[at] = true
		}
	}
}

// leaf types one field: from what prod sent when it sent a value, else from the API's model field type.
func (d *deriver) leaf(key, cpath, opath, name string) string {
	at := d.look(key, opath)
	if flag, ok := d.flag(key, cpath); ok {
		d.used[flag] = true
		if len(at.types) > 0 && !at.only("string", "boolean") {
			d.errs = append(d.errs, fmt.Sprintf("%s:%s: flagFields types it a bool, but prod sent %v", key, cpath, sortedKeys(at.types)))
		}
		return "bool"
	}
	if len(at.types) == 0 {
		return d.concept(key, cpath, name, d.fromModel(key, cpath))
	}
	switch {
	case at.types["array"]:
		return d.list(key, cpath, opath, name)
	case at.types["object"] || at.kinds["json_object"]:
		if ch := d.children(key, opath); len(ch) > 0 && !slices.ContainsFunc(sortedKeys(ch), func(c string) bool { return c != "code" && c != "description" }) {
			return "codedesc"
		}
		return "map"
	case at.only("boolean"):
		return "bool"
	case at.only("integer"):
		return d.concept(key, cpath, name, "int")
	case at.only("integer", "number"):
		return d.concept(key, cpath, name, "float")
	case at.only("string"):
		return d.concept(key, cpath, name, stringKind(at.kinds))
	case at.only("string", "integer", "number"):
		return d.concept(key, cpath, name, "string")
	}
	d.errs = append(d.errs, fmt.Sprintf("%s:%s: prod sent %v, which no rule types", key, cpath, sortedKeys(at.types)))
	return "any"
}

func (d *deriver) list(key, cpath, opath, name string) string {
	el := d.look(key, opath+"[]")
	switch {
	case len(el.types) == 0:
		return d.concept(key, cpath, name, d.fromModel(key, cpath))
	case el.only("object"):
		return "[]map"
	case el.types["object"] || el.types["array"]:
		return "[]any"
	case el.only("string"):
		return d.concept(key, cpath, name, "[]string")
	case el.only("integer"):
		return d.concept(key, cpath, name, "[]int")
	case el.only("integer", "number"):
		return d.concept(key, cpath, name, "[]float")
	}
	return d.concept(key, cpath, name, "[]string")
}

// stringKind types a string field by what its values looked like: a date, a datetime, or text.
func stringKind(kinds map[string]bool) string {
	switch {
	case len(kinds) == 1 && kinds["datetime"]:
		return "datetime"
	case len(kinds) > 0 && !slices.ContainsFunc(sortedKeys(kinds), func(k string) bool { return k != "date" && k != "compact_date" }):
		return "date"
	}
	return "string"
}

// concept applies config.go's concept rules to a field's type: a code is a string, an amount a float, a count an integer, whatever JSON type a source sent.
func (d *deriver) concept(key, cpath, name, t string) string {
	list := strings.HasPrefix(t, "[]")
	base := strings.TrimPrefix(t, "[]")
	if !slices.Contains([]string{"string", "date", "datetime", "int", "float"}, base) {
		return t
	}
	switch {
	case isCode(key, cpath, name):
		base = "string"
	case moneyNames[name]:
		base = "float"
	case countFields[[2]string{key, cpath}]:
		base = "int"
	}
	if list {
		return "[]" + base
	}
	return base
}

// djangoTypes maps an API model field class to its JSON type; the class names in unobserved.json that aren't model fields name what a serializer or shaping builder writes.
var djangoTypes = map[string]string{
	"CharField": "string", "SingleByteCharField": "string", "TextField": "string", "URLField": "string", "UUIDField": "string", "EmailField": "string", "SlugField": "string",
	"IntegerField": "int", "SmallIntegerField": "int", "BigIntegerField": "int", "PositiveIntegerField": "int", "PositiveSmallIntegerField": "int",
	"FloatField": "float", "DecimalField": "float",
	"DateField": "date", "DateTimeField": "datetime", "BooleanField": "bool",
	"JSONField": "map", "ArrayField[CharField]": "[]string", "ArrayField[TextField]": "[]string",
	"ForeignKey": "object", "OneToOneField": "object",
	"object": "object", "list": "list", "codedesc": "codedesc", "map": "map", "[]map": "[]map", "[]string": "[]string",
	"string": "string", "int": "int", "float": "float", "bool": "bool", "date": "date", "datetime": "datetime",
}

// fromModel reads the type unobserved.json records for a path prod never sent a value at.
func (d *deriver) fromModel(key, cpath string) string {
	var entry string
	found := false
	for _, at := range payloadSiblings(key, cpath) {
		if e, ok := d.fallback[at[0]][at[1]]; ok {
			d.used[at] = true
			entry, found = e, true
			break
		}
	}
	if !found {
		d.errs = append(d.errs, fmt.Sprintf("%s:%s: prod never sent a value here; add the API's model field type to unobserved.json", key, cpath))
		return "string"
	}
	t, ok := djangoTypes[entry]
	if !ok {
		d.errs = append(d.errs, fmt.Sprintf("%s:%s: unobserved.json entry %q is not a known class", key, cpath, entry))
		return "string"
	}
	return t
}

// buildSynthetic types only the keys a synthetic record adds to its base record: the fields and expands its contract subtree has and the base's lacks, and the route-only fields.
func (d *deriver) buildSynthetic(key, base string, s *shape, routeOnly []string) *node {
	n := &node{Fields: map[string]string{}, Expands: map[string]*node{}}
	for _, f := range append(slices.Clone(s.Fields), routeOnly...) {
		if !slices.Contains(d.con.Resources[base].Fields, f) && s.Expands[f] == nil {
			n.Fields[f] = d.typedLeaf(key, f, f, f, s.FieldTypes[f])
		}
	}
	for _, e := range sortedKeys(s.Expands) {
		if d.con.Resources[base].Expands[e] == nil {
			n.Expands[e] = d.expand(key, s.Expands[e], e, e)
		}
	}
	return n
}

// checkLeafStructs compares every leafStruct field prod sent a value for with the type the derivation gives it there, so a hand-kept leaf type can't drift from observed-types.json.
func (d *deriver) checkLeafStructs(types map[string]*node) []string {
	var errs []string
	for _, k := range sortedFieldOverrides() {
		ls, ok := leafStructNamed(strings.TrimLeft(fieldOverride[k], "*[]"))
		if !ok {
			continue
		}
		key, cpath := k[0], k[1]
		opath, ok := toObservedPath(types[key], cpath)
		if !ok {
			errs = append(errs, fmt.Sprintf("%s:%s: fieldOverride path isn't in types.json", key, cpath))
			continue
		}
		if d.look(key, opath).types["array"] {
			opath += "[]"
		}
		errs = append(errs, d.compareLeaf(key, cpath, opath, ls)...)
	}
	return errs
}

func (d *deriver) compareLeaf(key, cpath, opath string, ls leafStruct) []string {
	var errs []string
	for _, f := range sortedKeys(ls.fields) {
		t := ls.fields[f]
		if inner, ok := leafStructNamed(strings.TrimPrefix(t, "[]")); ok {
			errs = append(errs, d.compareLeaf(key, cpath+"."+f, opath+"."+f+"[]", inner)...)
			continue
		}
		if len(d.look(key, opath+"."+f).types) == 0 {
			continue
		}
		before := len(d.errs)
		got := d.leaf(key, cpath+"."+f, opath+"."+f, f)
		d.errs = d.errs[:before]
		if t != "any" && got != t {
			errs = append(errs, fmt.Sprintf("%s:%s.%s: leafStruct %s types it %s, but prod's values make it %s", key, cpath, f, ls.name, t, got))
		}
	}
	return errs
}

// toObservedPath turns a types.json path into its observed-types.json path, adding [] after each list expand.
func toObservedPath(n *node, cpath string) (string, bool) {
	segs := strings.Split(cpath, ".")
	var out []string
	for _, s := range segs[:len(segs)-1] {
		c, ok := n.Expands[s]
		if !ok {
			return "", false
		}
		if c.Kind == "list" {
			s += "[]"
		}
		out = append(out, s)
		n = c
	}
	return strings.Join(append(out, segs[len(segs)-1]), "."), true
}

func leafStructNamed(name string) (leafStruct, bool) {
	for _, ls := range leafStructs {
		if ls.name == name {
			return ls, true
		}
	}
	return leafStruct{}, false
}

func sortedFieldOverrides() [][2]string {
	keys := make([][2]string, 0, len(fieldOverride))
	for k := range fieldOverride {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i][0]+keys[i][1] < keys[j][0]+keys[j][1] })
	return keys
}
