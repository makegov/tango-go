package tango

import (
	"context"
	"net/url"
)

// ListAgenciesOptions filters /api/agencies/. The route pages by page number and is shaped, so ListOptions carries Page, Limit, and the shaping fields.
type ListAgenciesOptions struct {
	ListOptions

	// Search matches agency names and abbreviations; several match any of them.
	Search []string
}

// ListAgencies queries /api/agencies/.
// Limit is sent as given (25 when unset); the server clamps an oversized page.
func (c *Client) ListAgencies(ctx context.Context, opts *ListAgenciesOptions) (*PaginatedResponse[AgencyRecord], error) {
	if opts == nil {
		opts = &ListAgenciesOptions{}
	}
	q := url.Values{}
	preset, err := opts.ListOptions.applyTo(q, pageRoute(""))
	if err != nil {
		return nil, err
	}
	setPipe(q, "search", opts.Search)
	return listGeneric[AgencyRecord](ctx, c, "/api/agencies/", q, preset)
}

// IterateAgencies walks every agency matching opts.
func (c *Client) IterateAgencies(ctx context.Context, opts *ListAgenciesOptions) *Iterator[AgencyRecord] {
	return iterate(ctx, opts, c.ListAgencies)
}

// GetAgency fetches a single agency by code (e.g. "9700" for DoD).
//
// Use the named fields when present, or AgencyRecord.Extra for fields the server adds that aren't in the typed surface yet.
func (c *Client) GetAgency(ctx context.Context, code string, opts *GetEntityOptions) (*AgencyRecord, error) {
	if code == "" {
		return nil, &ValidationError{&APIError{Message: "agency code is required"}}
	}
	return getShaped[*AgencyRecord](ctx, c, "/api/agencies/"+pathEscape(code)+"/", opts, "")
}

// ListOrganizationsOptions filters /api/organizations/.
type ListOrganizationsOptions struct {
	ListOptions
	Search []string
	// Type keeps organizations of any of these types (for example "AGENCY", "OFFICE"), each sent as its own type= key, as the API reads several.
	// The API ignores a value it doesn't recognize.
	Type            []string
	Level           string
	CGAC            string
	Parent          string
	IncludeInactive *bool
}

// ListOrganizations queries /api/organizations/.
func (c *Client) ListOrganizations(ctx context.Context, opts *ListOrganizationsOptions) (*PaginatedResponse[OrganizationRecord], error) {
	if opts == nil {
		opts = &ListOrganizationsOptions{}
	}
	q := url.Values{}
	preset, err := opts.ListOptions.applyTo(q, pageRoute(ShapeOrganizationsMinimal))
	if err != nil {
		return nil, err
	}
	setPipe(q, "search", opts.Search)
	for _, t := range opts.Type {
		if t != "" {
			q.Add("type", t)
		}
	}
	setIfNotEmpty(q, "level", opts.Level)
	setIfNotEmpty(q, "cgac", opts.CGAC)
	setIfNotEmpty(q, "parent", opts.Parent)
	setIfNotNilBool(q, "include_inactive", opts.IncludeInactive)
	return listGeneric[OrganizationRecord](ctx, c, "/api/organizations/", q, preset)
}

// IterateOrganizations walks every organization matching opts.
func (c *Client) IterateOrganizations(ctx context.Context, opts *ListOrganizationsOptions) *Iterator[OrganizationRecord] {
	return iterate(ctx, opts, c.ListOrganizations)
}

// GetOrganization fetches a single organization by key.
func (c *Client) GetOrganization(ctx context.Context, key string, opts *GetEntityOptions) (*OrganizationRecord, error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "organization key is required"}}
	}
	return getShaped[*OrganizationRecord](ctx, c, "/api/organizations/"+pathEscape(key)+"/", opts, ShapeOrganizationsMinimal)
}

// ListNAICSOptions filters /api/naics/.
type ListNAICSOptions struct {
	ListOptions
	Search           string
	RevenueLimit     string
	EmployeeLimit    string
	RevenueLimitGte  string
	RevenueLimitLte  string
	EmployeeLimitGte string
	EmployeeLimitLte string
}

// ListNAICS queries /api/naics/.
func (c *Client) ListNAICS(ctx context.Context, opts *ListNAICSOptions) (*PaginatedResponse[NAICSRecord], error) {
	if opts == nil {
		opts = &ListNAICSOptions{}
	}
	q := url.Values{}
	preset, err := opts.ListOptions.applyTo(q, pageRoute(""))
	if err != nil {
		return nil, err
	}
	setIfNotEmpty(q, "search", opts.Search)
	setIfNotEmpty(q, "revenue_limit", opts.RevenueLimit)
	setIfNotEmpty(q, "employee_limit", opts.EmployeeLimit)
	setIfNotEmpty(q, "revenue_limit_gte", opts.RevenueLimitGte)
	setIfNotEmpty(q, "revenue_limit_lte", opts.RevenueLimitLte)
	setIfNotEmpty(q, "employee_limit_gte", opts.EmployeeLimitGte)
	setIfNotEmpty(q, "employee_limit_lte", opts.EmployeeLimitLte)
	return listGeneric[NAICSRecord](ctx, c, "/api/naics/", q, preset)
}

// IterateNAICS walks every NAICS code matching opts.
func (c *Client) IterateNAICS(ctx context.Context, opts *ListNAICSOptions) *Iterator[NAICSRecord] {
	return iterate(ctx, opts, c.ListNAICS)
}

// GetNAICS fetches a single NAICS by code.
func (c *Client) GetNAICS(ctx context.Context, code string, opts *GetEntityOptions) (*NAICSRecord, error) {
	if code == "" {
		return nil, &ValidationError{&APIError{Message: "NAICS code is required"}}
	}
	return getShaped[*NAICSRecord](ctx, c, "/api/naics/"+pathEscape(code)+"/", opts, "")
}

// ListPSCOptions filters /api/psc/.
type ListPSCOptions struct {
	ListOptions

	// HasAwards, when true, keeps only codes with contract award history. It is a pointer so that false reaches the server as a filter value.
	HasAwards *bool
}

// ListPSC queries /api/psc/.
func (c *Client) ListPSC(ctx context.Context, opts *ListPSCOptions) (*PaginatedResponse[PSCRecord], error) {
	if opts == nil {
		opts = &ListPSCOptions{}
	}
	q := url.Values{}
	preset, err := opts.ListOptions.applyTo(q, pageRoute(""))
	if err != nil {
		return nil, err
	}
	setIfNotNilBool(q, "has_awards", opts.HasAwards)
	return listGeneric[PSCRecord](ctx, c, "/api/psc/", q, preset)
}

// IteratePSC walks every PSC code matching opts.
func (c *Client) IteratePSC(ctx context.Context, opts *ListPSCOptions) *Iterator[PSCRecord] {
	return iterate(ctx, opts, c.ListPSC)
}

// GetPSC fetches a single PSC by code.
func (c *Client) GetPSC(ctx context.Context, code string, opts *GetEntityOptions) (*PSCRecord, error) {
	if code == "" {
		return nil, &ValidationError{&APIError{Message: "PSC code is required"}}
	}
	return getShaped[*PSCRecord](ctx, c, "/api/psc/"+pathEscape(code)+"/", opts, "")
}

// ListSubawardsOptions filters /api/subawards/.
type ListSubawardsOptions struct {
	ListOptions
	AwardKey       string
	PrimeUEI       string
	SubUEI         string
	AwardingAgency []string
	FundingAgency  []string
	FiscalYear     string
	FiscalYearGte  string
	FiscalYearLte  string
	Recipient      []string
	// Ordering must be "last_modified_date" or "-last_modified_date";
	// the server rejects others.
	Ordering []string
}

// ListSubawards queries /api/subawards/.
func (c *Client) ListSubawards(ctx context.Context, opts *ListSubawardsOptions) (*PaginatedResponse[SubawardRecord], error) {
	if opts == nil {
		opts = &ListSubawardsOptions{}
	}
	q := url.Values{}
	preset, err := opts.ListOptions.applyTo(q, pageRoute(ShapeSubawardsMinimal))
	if err != nil {
		return nil, err
	}
	setIfNotEmpty(q, "award_key", opts.AwardKey)
	setIfNotEmpty(q, "prime_uei", opts.PrimeUEI)
	setIfNotEmpty(q, "sub_uei", opts.SubUEI)
	setPipe(q, "awarding_agency", opts.AwardingAgency)
	setPipe(q, "funding_agency", opts.FundingAgency)
	setIfNotEmpty(q, "fiscal_year", opts.FiscalYear)
	setIfNotEmpty(q, "fiscal_year_gte", opts.FiscalYearGte)
	setIfNotEmpty(q, "fiscal_year_lte", opts.FiscalYearLte)
	setPipe(q, "recipient", opts.Recipient)
	setComma(q, "ordering", opts.Ordering)
	return listGeneric[SubawardRecord](ctx, c, "/api/subawards/", q, preset)
}

// IterateSubawards walks every subaward matching opts.
func (c *Client) IterateSubawards(ctx context.Context, opts *ListSubawardsOptions) *Iterator[SubawardRecord] {
	return iterate(ctx, opts, c.ListSubawards)
}

// GetSubaward fetches a single subaward record by its key
// (/api/subawards/{key}/).
func (c *Client) GetSubaward(ctx context.Context, key string, opts *GetEntityOptions) (*SubawardRecord, error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "subaward key is required"}}
	}
	return getShaped[*SubawardRecord](ctx, c, "/api/subawards/"+pathEscape(key)+"/", opts, ShapeSubawardsMinimal)
}

// APIVersion is the API's contract version and the date of its build, as GetVersion returns them.
type APIVersion struct {
	// Version is the API's SemVer contract version, such as "5.20.0".
	Version *string `json:"version,omitempty"`
	// Date is when the running build was made, in HTTP date form ("Fri, 27 Nov 2026 16:02:34 GMT"); it is empty when the build recorded none.
	Date *string `json:"date,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *APIVersion) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a APIVersion) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// GetVersion returns the API version metadata.
func (c *Client) GetVersion(ctx context.Context) (*APIVersion, error) {
	return getGeneric[*APIVersion](ctx, c, "/api/version/", nil, "")
}
