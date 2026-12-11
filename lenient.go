package tango

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The API passes many values through as its sources carry them, so one field can arrive as more than one JSON type.
// decodeField reads each such form into the field's one type:
//   - a string field (a code or identifier) takes a JSON number as its decimal text, so a NAICS code sent as 541512 reads "541512";
//   - an integer field (a count, rank, year, or index) takes a string of digits;
//   - a float field (an amount, ratio, or fee range) takes a decimal string such as "0", "0.00", or "699912.00";
//   - a bool field (a flag) takes "Y", "N", "true", or "false", in any case;
//   - a time.Time field (a datetime) takes ISO 8601 with an offset as Z, +HH:MM, +HHMM, or +HH, or with none, reading one without as UTC;
//   - a list of any of these takes its elements in the same forms.
//
// A Date field reads YYYY-MM-DD and YYYYMMDD itself.
// A value that fits none of a field's forms, such as a datetime that doesn't parse, leaves the field unset, and unmarshalShaped keeps the value in Extra.
func decodeField(msg json.RawMessage, typ reflect.Type) (reflect.Value, bool) {
	target := reflect.New(typ).Elem()
	if json.Unmarshal(msg, target.Addr().Interface()) != nil && !coerce(msg, target) {
		return reflect.Value{}, false
	}
	return target, true
}

// coerce decodes msg into dst, a pointer to a scalar or a list of scalars, from one of the other forms decodeField lists.
func coerce(msg json.RawMessage, dst reflect.Value) bool {
	switch dst.Kind() {
	case reflect.Pointer:
		elem := reflect.New(dst.Type().Elem())
		if !coerceScalar(msg, elem.Elem()) {
			return false
		}
		dst.Set(elem)
		return true
	case reflect.Slice:
		var items []json.RawMessage
		if json.Unmarshal(msg, &items) != nil {
			return false
		}
		out := reflect.MakeSlice(dst.Type(), len(items), len(items))
		for i, item := range items {
			el := out.Index(i)
			if json.Unmarshal(item, el.Addr().Interface()) != nil && !coerceScalar(item, el) {
				return false
			}
		}
		dst.Set(out)
		return true
	}
	return false
}

var (
	digitsPattern  = regexp.MustCompile(`^-?[0-9]+$`)
	decimalPattern = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)
)

func coerceScalar(msg json.RawMessage, dst reflect.Value) bool {
	if len(msg) == 0 {
		return false
	}
	if msg[0] != '"' {
		if dst.Kind() != reflect.String {
			return false
		}
		var n json.Number
		if json.Unmarshal(msg, &n) != nil {
			return false
		}
		dst.SetString(n.String())
		return true
	}
	var s string
	if json.Unmarshal(msg, &s) != nil {
		return false
	}
	if dst.Type() == timeType {
		t, ok := parseDatetime(s)
		if ok {
			dst.Set(reflect.ValueOf(t))
		}
		return ok
	}
	switch dst.Kind() {
	case reflect.Int:
		if !digitsPattern.MatchString(s) {
			return false
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return false
		}
		dst.SetInt(int64(n))
		return true
	case reflect.Float64:
		if !decimalPattern.MatchString(s) {
			return false
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return false
		}
		dst.SetFloat(f)
		return true
	case reflect.Bool:
		switch strings.ToLower(s) {
		case "y", "true":
			dst.SetBool(true)
			return true
		case "n", "false":
			dst.SetBool(false)
			return true
		}
	}
	return false
}

var timeType = reflect.TypeOf(time.Time{})

// datetimeLayouts are the ISO 8601 forms the API's datetimes take: RFC 3339 (Z or +HH:MM), an offset as +HHMM or +HH, and no offset at all, which is UTC.
var datetimeLayouts = []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999Z0700", "2006-01-02T15:04:05.999999999Z07", "2006-01-02T15:04:05.999999999", "2006-01-02T15:04"}

func parseDatetime(s string) (time.Time, bool) {
	for _, layout := range datetimeLayouts {
		if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
