package tango

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

type lenientRow struct {
	Code    *string    `json:"code,omitempty"`
	Codes   []string   `json:"codes,omitempty"`
	Count   *int       `json:"count,omitempty"`
	Counts  []int      `json:"counts,omitempty"`
	Amount  *float64   `json:"amount,omitempty"`
	Flag    *bool      `json:"flag,omitempty"`
	Date    *Date      `json:"date,omitempty"`
	Updated *time.Time `json:"updated,omitempty"`

	Extra map[string]any `json:"-"`
}

func (r *lenientRow) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, r) }

func (r lenientRow) MarshalJSON() ([]byte, error) { return marshalShaped(r) }

func TestDecodeFieldReadsEveryFormIntoOneType(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"code as an integer", `{"code":541512}`, `{"code":"541512"}`},
		{"code as a string", `{"code":"0541"}`, `{"code":"0541"}`},
		{"codes as integers", `{"codes":[541512,"D302"]}`, `{"codes":["541512","D302"]}`},
		{"count as digits", `{"count":"12"}`, `{"count":12}`},
		{"counts as digits", `{"counts":["1",2]}`, `{"counts":[1,2]}`},
		{"amount as a whole decimal string", `{"amount":"0"}`, `{"amount":0}`},
		{"amount as a decimal string", `{"amount":"699912.00"}`, `{"amount":699912}`},
		{"amount as an integer", `{"amount":16000000}`, `{"amount":16000000}`},
		{"amount as a fraction", `{"amount":0.25}`, `{"amount":0.25}`},
		{"flag as Y", `{"flag":"Y"}`, `{"flag":true}`},
		{"flag as lowercase n", `{"flag":"n"}`, `{"flag":false}`},
		{"flag as TRUE", `{"flag":"TRUE"}`, `{"flag":true}`},
		{"flag as false text", `{"flag":"false"}`, `{"flag":false}`},
		{"compact date", `{"date":"19980701"}`, `{"date":"1998-07-01"}`},
		{"dashed date", `{"date":"2001-05-01"}`, `{"date":"2001-05-01"}`},
		{"naive datetime", `{"updated":"2026-12-07T00:00:00"}`, `{"updated":"2026-12-07T00:00:00Z"}`},
		{"naive datetime with fraction", `{"updated":"2026-05-13T15:32:03.770077"}`, `{"updated":"2026-05-13T15:32:03.770077Z"}`},
		{"datetime with a zero offset", `{"updated":"2026-12-09T11:58:28+00:00"}`, `{"updated":"2026-12-09T11:58:28Z"}`},
		{"datetime with an offset", `{"updated":"2024-11-14T10:01:50-05:00"}`, `{"updated":"2024-11-14T10:01:50-05:00"}`},
		{"datetime with a colonless offset", `{"updated":"2024-11-14T10:01:50-0500"}`, `{"updated":"2024-11-14T10:01:50-05:00"}`},
		{"datetime with an hours-only offset", `{"updated":"2026-12-09T02:31:09.085+00"}`, `{"updated":"2026-12-09T02:31:09.085Z"}`},
		{"datetime with a nonzero hours-only offset", `{"updated":"2026-12-09T02:31:09-05"}`, `{"updated":"2026-12-09T02:31:09-05:00"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var r lenientRow
			if err := json.Unmarshal([]byte(tc.in), &r); err != nil {
				t.Fatal(err)
			}
			if r.Extra != nil {
				t.Fatalf("Extra = %v", r.Extra)
			}
			got, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestDecodeFieldKeepsOtherFormsInExtra(t *testing.T) {
	cases := []struct {
		name, in string
		want     any
	}{
		{"code as an object", `{"code":{"code":"D"}}`, map[string]any{"code": "D"}},
		{"code as a bool", `{"code":true}`, true},
		{"count with a fraction", `{"count":"12.5"}`, "12.5"},
		{"count as words", `{"count":"FY2024"}`, "FY2024"},
		{"amount in exponent form", `{"amount":"1e5"}`, "1e5"},
		{"amount with a currency sign", `{"amount":"$5"}`, "$5"},
		{"empty amount", `{"amount":""}`, ""},
		{"flag outside Y, N, true, and false", `{"flag":"E"}`, "E"},
		{"codes holding an object", `{"codes":["D302",{"code":"D"}]}`, []any{"D302", map[string]any{"code": "D"}}},
		{"date that isn't one", `{"date":"03/14/2025"}`, "03/14/2025"},
		{"date out of range", `{"date":"2025-02-30"}`, "2025-02-30"},
		{"date as a number", `{"date":20250314}`, float64(20250314)},
		{"datetime that isn't one", `{"updated":"12/18/2026 05:00:00 PM"}`, "12/18/2026 05:00:00 PM"},
		{"datetime as a bare date", `{"updated":"2026-12-07"}`, "2026-12-07"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var r lenientRow
			if err := json.Unmarshal([]byte(tc.in), &r); err != nil {
				t.Fatal(err)
			}
			var key string
			for k := range r.Extra {
				key = k
			}
			if len(r.Extra) != 1 || !reflect.DeepEqual(r.Extra[key], tc.want) {
				t.Errorf("Extra = %v, want one key holding %v", r.Extra, tc.want)
			}
			if !reflect.DeepEqual(r, lenientRow{Extra: r.Extra}) {
				t.Errorf("a typed field was set: %+v", r)
			}
		})
	}
}
