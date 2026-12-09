package tango

import (
	"encoding/json"
	"reflect"
	"strings"
	"sync"
)

// shapedFieldIndex caches, per struct type, the json name of each named field and its index.
var shapedFieldIndex sync.Map

// unmarshalShaped decodes a JSON object into the shaped model dst points at, one field at a time.
// A key no field names, or whose value doesn't fit its field's type, lands in Extra rather than failing the decode: a custom shape can return any payload.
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
			target := reflect.New(v.Field(i).Type())
			if json.Unmarshal(msg, target.Interface()) == nil {
				v.Field(i).Set(target.Elem())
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

// AgencyRef is the `agency` and `department` expands of OpportunityRecord, OrganizationRecord, and OfficeRecord.
type AgencyRef struct {
	Abbreviation *string `json:"abbreviation,omitempty"`
	Code         *string `json:"code,omitempty"`
	Name         *string `json:"name,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AgencyRef) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// AwardOfficers is the `officers` expand of ContractRecord, IDVRecord, VehicleAwardeeRecord, and AssistanceAwardRecord.
type AwardOfficers struct {
	HighlyCompensatedOfficer1Amount *float64 `json:"highly_compensated_officer_1_amount,omitempty"`
	HighlyCompensatedOfficer1Name   *string  `json:"highly_compensated_officer_1_name,omitempty"`
	HighlyCompensatedOfficer2Amount *float64 `json:"highly_compensated_officer_2_amount,omitempty"`
	HighlyCompensatedOfficer2Name   *string  `json:"highly_compensated_officer_2_name,omitempty"`
	HighlyCompensatedOfficer3Amount *float64 `json:"highly_compensated_officer_3_amount,omitempty"`
	HighlyCompensatedOfficer3Name   *string  `json:"highly_compensated_officer_3_name,omitempty"`
	HighlyCompensatedOfficer4Amount *float64 `json:"highly_compensated_officer_4_amount,omitempty"`
	HighlyCompensatedOfficer4Name   *string  `json:"highly_compensated_officer_4_name,omitempty"`
	HighlyCompensatedOfficer5Amount *float64 `json:"highly_compensated_officer_5_amount,omitempty"`
	HighlyCompensatedOfficer5Name   *string  `json:"highly_compensated_officer_5_name,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AwardOfficers) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// EntityRef is the `awardee`, `highest_owner`, and `immediate_owner` expands of DibbsAwardRecord and EntityRecord.
type EntityRef struct {
	CAGECode          *string `json:"cage_code,omitempty"`
	LegalBusinessName *string `json:"legal_business_name,omitempty"`
	UEI               *string `json:"uei,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (e *EntityRef) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, e) }

// FederalObligations is the `federal_obligations` expand of EntityRecord and NAICSRecord.
type FederalObligations struct {
	Active map[string]any `json:"active,omitempty"`
	Total  map[string]any `json:"total,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (f *FederalObligations) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, f) }
