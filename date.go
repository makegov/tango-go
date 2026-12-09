package tango

import (
	"encoding/json"
	"fmt"
	"time"
)

// Date is a calendar date with no time of day, such as an award date or a period of performance's end.
// It decodes from the API's YYYY-MM-DD and from the compact YYYYMMDD some sources send, and encodes as YYYY-MM-DD, so a model that holds one re-encodes it in the API's form.
type Date struct {
	t time.Time
}

// Time returns the date as a time.Time at midnight UTC.
func (d Date) Time() time.Time { return d.t }

// String returns the date as YYYY-MM-DD.
func (d Date) String() string { return d.t.Format(time.DateOnly) }

// MarshalJSON encodes the date as a YYYY-MM-DD string.
func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(d.String()) }

// UnmarshalJSON reads a YYYY-MM-DD or YYYYMMDD string and fails on anything else, so a value that isn't a date stays in the model's Extra instead of reading as nil.
func (d *Date) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("tango: a date must be a JSON string, got %s", data)
	}
	for _, layout := range []string{time.DateOnly, "20060102"} {
		if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
			d.t = t
			return nil
		}
	}
	return fmt.Errorf("tango: %q is not a YYYY-MM-DD or YYYYMMDD date", s)
}
