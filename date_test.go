package tango

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDateReadsBothFormsAndWritesTheDashedOne(t *testing.T) {
	for _, in := range []string{`"2001-05-01"`, `"20010501"`} {
		var d Date
		if err := json.Unmarshal([]byte(in), &d); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if !d.Time().Equal(time.Date(2001, 5, 1, 0, 0, 0, 0, time.UTC)) || d.Time().Location() != time.UTC || d.String() != "2001-05-01" {
			t.Errorf("%s: Time() = %v, String() = %q", in, d.Time(), d.String())
		}
		out, err := json.Marshal(d)
		if err != nil || string(out) != `"2001-05-01"` {
			t.Errorf("%s: marshal = %s, %v", in, out, err)
		}
	}
}

func TestDateRefusesWhatIsNotADate(t *testing.T) {
	for _, in := range []string{`"2001-02-30"`, `"05/01/2001"`, `"2001-05-01T00:00:00Z"`, `""`, `20010501`, `{"date":"2001-05-01"}`} {
		var d Date
		if err := json.Unmarshal([]byte(in), &d); err == nil {
			t.Errorf("%s: want an error, got %v", in, d)
		}
	}
}

func TestDateLeavesNullAlone(t *testing.T) {
	var p *Date
	if err := json.Unmarshal([]byte(`null`), &p); err != nil || p != nil {
		t.Errorf("pointer: %v, %v", p, err)
	}
	d := Date{t: time.Date(2001, 5, 1, 0, 0, 0, 0, time.UTC)}
	if err := json.Unmarshal([]byte(`null`), &d); err != nil || d.String() != "2001-05-01" {
		t.Errorf("value: %v, %v", d, err)
	}
}
