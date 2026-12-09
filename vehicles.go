package tango

import (
	"context"
	"net/url"
)

// ListVehiclesOptions filters /api/vehicles/ (contracting vehicles).
type ListVehiclesOptions struct {
	ListOptions

	// Joiner is the separator between nested keys when Flat is true; it overrides ListOptions.Joiner and is sent only with Flat.
	Joiner                string
	Search                string
	VehicleType           string
	TypeOfIDC             string
	ContractType          string
	SetAside              string
	WhoCanUse             string
	NAICSCode             string
	PSCCode               string
	ProgramAcronym        string
	Agency                string
	OrganizationID        string
	TotalObligatedMin     string
	TotalObligatedMax     string
	IDVCountMin           int
	IDVCountMax           int
	OrderCountMin         int
	OrderCountMax         int
	FiscalYear            string
	AwardDateAfter        string
	AwardDateBefore       string
	LastDateToOrderAfter  string
	LastDateToOrderBefore string
	// Server enforces a strict ordering allowlist; other values 400.
	Ordering string

	Extra map[string]any
}

func (o *ListVehiclesOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListVehiclesOptions{}
	}
	q := url.Values{}
	lo := o.ListOptions
	if o.Joiner != "" {
		lo.Joiner = o.Joiner
	}
	lo.applyTo(q, r)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "vehicle_type", o.VehicleType)
	setIfNotEmpty(q, "type_of_idc", o.TypeOfIDC)
	setIfNotEmpty(q, "contract_type", o.ContractType)
	setIfNotEmpty(q, "set_aside", o.SetAside)
	setIfNotEmpty(q, "who_can_use", o.WhoCanUse)
	setIfNotEmpty(q, "naics_code", o.NAICSCode)
	setIfNotEmpty(q, "psc_code", o.PSCCode)
	setIfNotEmpty(q, "program_acronym", o.ProgramAcronym)
	setIfNotEmpty(q, "agency", o.Agency)
	setIfNotEmpty(q, "organization_id", o.OrganizationID)
	setIfNotEmpty(q, "total_obligated_min", o.TotalObligatedMin)
	setIfNotEmpty(q, "total_obligated_max", o.TotalObligatedMax)
	setIfNonZeroInt(q, "idv_count_min", o.IDVCountMin)
	setIfNonZeroInt(q, "idv_count_max", o.IDVCountMax)
	setIfNonZeroInt(q, "order_count_min", o.OrderCountMin)
	setIfNonZeroInt(q, "order_count_max", o.OrderCountMax)
	setIfNotEmpty(q, "fiscal_year", o.FiscalYear)
	setIfNotEmpty(q, "award_date_after", o.AwardDateAfter)
	setIfNotEmpty(q, "award_date_before", o.AwardDateBefore)
	setIfNotEmpty(q, "last_date_to_order_after", o.LastDateToOrderAfter)
	setIfNotEmpty(q, "last_date_to_order_before", o.LastDateToOrderBefore)
	setIfNotEmpty(q, "ordering", o.Ordering)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListVehicles queries /api/vehicles/.
func (c *Client) ListVehicles(ctx context.Context, opts *ListVehiclesOptions) (*PaginatedResponse[VehicleRecord], error) {
	q, err := opts.toQuery(pageRoute(ShapeVehiclesMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[VehicleRecord](ctx, c, "/api/vehicles/", q)
}

// GetVehicleOptions controls GetVehicle: the shaping fields plus Search.
type GetVehicleOptions struct {
	GetEntityOptions

	// Search narrows an awardees(...) expand to IDVs whose identifiers, description, or awardee match; it needs Shape to name awardees(...).
	Search string
}

func (o *GetVehicleOptions) toQuery(defaultShape string) url.Values {
	if o == nil {
		o = &GetVehicleOptions{}
	}
	q := o.GetEntityOptions.toQuery(defaultShape)
	setIfNotEmpty(q, "search", o.Search)
	return q
}

// GetVehicle fetches a single vehicle by UUID.
func (c *Client) GetVehicle(ctx context.Context, uuid string, opts *GetVehicleOptions) (*VehicleRecord, error) {
	if uuid == "" {
		return nil, &ValidationError{&APIError{Message: "vehicle uuid is required"}}
	}
	return getGeneric[*VehicleRecord](ctx, c, "/api/vehicles/"+pathEscape(uuid)+"/", opts.toQuery(ShapeVehiclesComprehensive))
}

// IterateVehicles walks every vehicle matching opts.
func (c *Client) IterateVehicles(ctx context.Context, opts *ListVehiclesOptions) *Iterator[VehicleRecord] {
	if opts == nil {
		opts = &ListVehiclesOptions{}
	}
	return &Iterator[VehicleRecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[VehicleRecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListVehicles(ctx, &next)
		},
	}
}
