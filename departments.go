package tango

import (
	"context"
	"net/url"
)

// ListDepartments queries /api/departments/ — the legacy standalone
// departments endpoint. Mirrors Node `listDepartments` (marked
// @deprecated in the Node SDK — see comment below) and Python
// `list_departments`.
//
// Deprecated: prefer ListOrganizations with Level=1 for new code.
// The standalone /api/departments/ endpoint is retained for backward compatibility and will be removed in a future API version.
func (c *Client) ListDepartments(ctx context.Context, opts *ListOptions) (*PaginatedResponse[DepartmentRecord], error) {
	q := url.Values{}
	preset, err := opts.applyTo(q, pageRoute(""))
	if err != nil {
		return nil, err
	}
	return listGeneric[DepartmentRecord](ctx, c, "/api/departments/", q, preset)
}

// IterateDepartments walks every department.
func (c *Client) IterateDepartments(ctx context.Context, opts *ListOptions) *Iterator[DepartmentRecord] {
	return iterate(ctx, opts, c.ListDepartments)
}

// DepartmentRecord is one department, as ListDepartments and GetDepartment return it, and the `department` expand of AgencyRecord and OfficeRecord.
//
// Code is an integer on the wire (DoD is 97), not a zero-padded CGAC string, so it decodes into *int; CGAC carries the string form.
// Fields are pointers so the zero value means "absent"; unknown wire fields land in Extra.
type DepartmentRecord struct {
	Code                       *int    `json:"code,omitempty"`
	Name                       *string `json:"name,omitempty"`
	Abbreviation               *string `json:"abbreviation,omitempty"`
	CGAC                       *string `json:"cgac,omitempty"`
	CongressionalJustification *string `json:"congressional_justification,omitempty"`
	Description                *string `json:"description,omitempty"`
	Website                    *string `json:"website,omitempty"`

	// Extra captures any forward-compatible fields the server adds that aren't in the typed surface yet.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (d *DepartmentRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, d) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (d DepartmentRecord) MarshalJSON() ([]byte, error) { return marshalShaped(d) }

// GetDepartment fetches a single department by its integer code (/api/departments/{code}/); opts shapes the response, and nil sends the API's default shape.
//
// The code is passed as a string for the path; "97" and "097" both resolve to the Department of Defense.
// Returns a typed *DepartmentRecord whose Code is an *int, matching the API.
func (c *Client) GetDepartment(ctx context.Context, code string, opts *GetEntityOptions) (*DepartmentRecord, error) {
	if code == "" {
		return nil, &ValidationError{&APIError{Message: "department code is required"}}
	}
	return getShaped[*DepartmentRecord](ctx, c, "/api/departments/"+pathEscape(code)+"/", opts, "")
}
