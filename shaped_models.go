package tango

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"sync"
)

// shapedFieldIndex caches, per struct type, the json name of each named field and its index.
var shapedFieldIndex sync.Map

// unmarshalShaped decodes a JSON object into the shaped model dst points at, one field at a time, accepting the other forms decodeField lists.
// A key no field names, or whose value doesn't fit its field's type in any of those forms, lands in Extra rather than failing the decode: a custom shape can return any payload.
func unmarshalShaped(data []byte, dst any) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := reflect.ValueOf(dst).Elem()
	fields := shapedFields(v.Type())
	var extra map[string]any
	for key, msg := range raw {
		if i, ok := fields[key]; ok {
			if val, ok := decodeField(msg, v.Type().Field(i)); ok {
				v.Field(i).Set(val)
				continue
			}
		}
		var val any
		if json.Unmarshal(msg, &val) != nil {
			continue
		}
		if extra == nil {
			extra = map[string]any{}
		}
		extra[key] = val
	}
	if extra != nil {
		v.FieldByName("Extra").Set(reflect.ValueOf(extra))
	}
	return nil
}

// marshalShaped encodes the shaped model src as its typed fields plus every Extra key, the typed field winning when both name a key.
// It omits only an absent field, so a non-nil empty list or map, such as a clean row's source_anomalies, re-encodes as [] or {}.
// Models call it from a value-receiver MarshalJSON, so json.Marshal uses it on a record passed by value too.
func marshalShaped(src any) ([]byte, error) {
	v := reflect.ValueOf(src)
	t := v.Type()
	out := map[string]json.RawMessage{}
	for name, i := range shapedFields(t) {
		f := v.Field(i)
		opts := strings.Split(t.Field(i).Tag.Get("json"), ",")[1:]
		if slices.Contains(opts, "omitempty") && absent(f) {
			continue
		}
		b, err := json.Marshal(f.Interface())
		if err != nil {
			return nil, err
		}
		out[name] = b
	}
	for key, val := range v.FieldByName("Extra").Interface().(map[string]any) {
		if _, typed := out[key]; typed {
			continue
		}
		b, err := json.Marshal(val)
		if err != nil {
			return nil, err
		}
		out[key] = b
	}
	return json.Marshal(out)
}

// absent reports whether a field holds nothing the response sent: a nil pointer, slice, map, or interface, or a scalar's zero value.
func absent(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface:
		return v.IsNil()
	}
	return v.IsZero()
}

func shapedFields(t reflect.Type) map[string]int {
	if cached, ok := shapedFieldIndex.Load(t); ok {
		return cached.(map[string]int)
	}
	fields := make(map[string]int, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if !f.IsExported() || name == "" || name == "-" {
			continue
		}
		fields[name] = i
	}
	shapedFieldIndex.Store(t, fields)
	return fields
}

// bareString reports whether data is a JSON string, and its value.
func bareString(data []byte) (string, bool) {
	var s string
	if len(data) == 0 || data[0] != '"' || json.Unmarshal(data, &s) != nil {
		return "", false
	}
	return s, true
}

// CodeDescription is a coded value and its description, such as an award's set-aside, award type, or PSC.
// A shape that names the field without parentheses returns the bare code, which lands in Code.
type CodeDescription struct {
	Code        *string `json:"code,omitempty"`
	Description *string `json:"description,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON accepts the expand's object or the bare code string.
func (c *CodeDescription) UnmarshalJSON(data []byte) error {
	if s, ok := bareString(data); ok {
		c.Code = &s
		return nil
	}
	return unmarshalShaped(data, c)
}

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (c CodeDescription) MarshalJSON() ([]byte, error) { return marshalShaped(c) }
