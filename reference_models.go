package tango

// NAICSRecord is one NAICS code, as ListNAICS and GetNAICS return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type NAICSRecord struct {
	Code               *int                `json:"code,omitempty"`
	Description        *string             `json:"description,omitempty"`
	FederalObligations *FederalObligations `json:"federal_obligations,omitempty"`
	SizeStandards      *NAICSSizeStandards `json:"size_standards,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (n *NAICSRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, n) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (n NAICSRecord) MarshalJSON() ([]byte, error) { return marshalShaped(n) }

// PSCRecord is one product or service code, as ListPSC and GetPSC return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type PSCRecord struct {
	Category           *string          `json:"category,omitempty"`
	Code               *string          `json:"code,omitempty"`
	Current            *PSCDescription  `json:"current,omitempty"`
	Historical         []PSCDescription `json:"historical,omitempty"`
	Level1Category     *string          `json:"level_1_category,omitempty"`
	Level1CategoryCode *int             `json:"level_1_category_code,omitempty"`
	Level2Category     *string          `json:"level_2_category,omitempty"`
	Level2CategoryCode *string          `json:"level_2_category_code,omitempty"`
	Parent             *string          `json:"parent,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (p *PSCRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, p) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (p PSCRecord) MarshalJSON() ([]byte, error) { return marshalShaped(p) }

// MasSinRecord is one GSA MAS special item number, as ListMasSins and GetMasSin return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type MasSinRecord struct {
	Description       *string `json:"description,omitempty"`
	ExpirationDate    *string `json:"expiration_date,omitempty"`
	LargeCategoryCode *string `json:"large_category_code,omitempty"`
	LargeCategoryName *string `json:"large_category_name,omitempty"`
	NAICSCodes        []int   `json:"naics_codes,omitempty"`
	Olm               *bool   `json:"olm,omitempty"`
	PSCCode           *string `json:"psc_code,omitempty"`
	ServiceCommCode   *string `json:"service_comm_code,omitempty"`
	SetAsideCode      *string `json:"set_aside_code,omitempty"`
	SIN               *string `json:"sin,omitempty"`
	StateLocal        *bool   `json:"state_local,omitempty"`
	SubCategoryCode   *string `json:"sub_category_code,omitempty"`
	SubCategoryName   *string `json:"sub_category_name,omitempty"`
	Tdr               *bool   `json:"tdr,omitempty"`
	Title             *string `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (m *MasSinRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, m) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (m MasSinRecord) MarshalJSON() ([]byte, error) { return marshalShaped(m) }

// BusinessTypeRecord is one SAM.gov business type, as ListBusinessTypes and GetBusinessType return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type BusinessTypeRecord struct {
	Code *string `json:"code,omitempty"`
	Name *string `json:"name,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (b *BusinessTypeRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, b) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (b BusinessTypeRecord) MarshalJSON() ([]byte, error) { return marshalShaped(b) }

// AssistanceListingRecord is one assistance listing (CFDA program), as ListAssistanceListings and GetAssistanceListing return it.
// A field stays nil when the shape leaves it out, and Extra keeps every key the struct doesn't name.
type AssistanceListingRecord struct {
	ApplicantEligibility *string `json:"applicant_eligibility,omitempty"`
	ArchivedDate         *string `json:"archived_date,omitempty"`
	BenefitEligibility   *string `json:"benefit_eligibility,omitempty"`
	Number               *string `json:"number,omitempty"`
	Objectives           *string `json:"objectives,omitempty"`
	PopularName          *string `json:"popular_name,omitempty"`
	PublishedDate        *string `json:"published_date,omitempty"`
	Title                *string `json:"title,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (a *AssistanceListingRecord) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, a) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (a AssistanceListingRecord) MarshalJSON() ([]byte, error) { return marshalShaped(a) }

// NAICSSizeStandards is the `size_standards` expand of NAICSRecord.
type NAICSSizeStandards struct {
	EmployeeLimit *int `json:"employee_limit,omitempty"`
	RevenueLimit  *int `json:"revenue_limit,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (n *NAICSSizeStandards) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, n) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (n NAICSSizeStandards) MarshalJSON() ([]byte, error) { return marshalShaped(n) }

// PSCDescription is the `current` and `historical` expands of PSCRecord.
type PSCDescription struct {
	Active      *bool   `json:"active,omitempty"`
	Description *string `json:"description,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
	Excludes    *string `json:"excludes,omitempty"`
	Includes    *string `json:"includes,omitempty"`
	Name        *string `json:"name,omitempty"`
	StartDate   *string `json:"start_date,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (p *PSCDescription) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, p) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (p PSCDescription) MarshalJSON() ([]byte, error) { return marshalShaped(p) }
