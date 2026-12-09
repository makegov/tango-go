package tango

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// The API passes many values through as its sources carry them, so one field can arrive as more than one JSON type.
// decodeField reads each such form into the field's one type:
//   - a string field (a code or identifier) takes a JSON number as its decimal text, so a NAICS code sent as 541512 reads "541512";
//   - an integer field (a count, rank, year, or index) takes a string of digits;
//   - a float field (an amount, ratio, or fee range) takes a decimal string such as "0", "0.00", or "699912.00";
//   - a bool field (a flag) takes "Y", "N", "true", or "false", in any case;
//   - a list of any of these takes its elements in the same forms.
//
// A field tagged `tango:"date"` or `tango:"datetime"` is also normalized after it decodes:
//   - a date sent in compact YYYYMMDD form reads as YYYY-MM-DD;
//   - a datetime sent without a UTC offset is UTC and reads with a trailing "Z", so every datetime parses with time.RFC3339.
//
// A value that fits none of these forms leaves the field unset, and unmarshalShaped keeps it in Extra.
func decodeField(msg json.RawMessage, f reflect.StructField) (reflect.Value, bool) {
	target := reflect.New(f.Type).Elem()
	if json.Unmarshal(msg, target.Addr().Interface()) != nil && !coerce(msg, target) {
		return reflect.Value{}, false
	}
	switch f.Tag.Get("tango") {
	case "date":
		normalizeString(target, compactDate)
	case "datetime":
		normalizeString(target, naiveDatetime)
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

var (
	compactDatePattern   = regexp.MustCompile(`^([0-9]{4})([0-9]{2})([0-9]{2})$`)
	naiveDatetimePattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}(:[0-9]{2}(\.[0-9]+)?)?$`)
)

func compactDate(s string) string { return compactDatePattern.ReplaceAllString(s, "$1-$2-$3") }

func naiveDatetime(s string) string {
	if naiveDatetimePattern.MatchString(s) {
		return s + "Z"
	}
	return s
}

// normalizeString rewrites the string a *string field holds.
func normalizeString(v reflect.Value, fn func(string) string) {
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.String {
		return
	}
	v.Elem().SetString(fn(v.Elem().String()))
}
