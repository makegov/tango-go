package tango

import (
	"context"
	"net/url"
)

// ListVehicleAwardeesOptions controls ListVehicleAwardees.
type ListVehicleAwardeesOptions struct {
	ListOptions

	// Search keeps the awardee IDVs whose identifiers, description, or awardee entity match (at least the API's minimum search length).
	Search string
}

func (o *ListVehicleAwardeesOptions) toQuery(r route) url.Values {
	if o == nil {
		o = &ListVehicleAwardeesOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	setIfNotEmpty(q, "search", o.Search)
	return q
}

// ListVehicleAwardees lists the awardees (entities holding child IDVs)
// under a contracting vehicle (/api/vehicles/{uuid}/awardees/).
func (c *Client) ListVehicleAwardees(ctx context.Context, uuid string, opts *ListVehicleAwardeesOptions) (*PaginatedResponse[VehicleAwardeeRecord], error) {
	if uuid == "" {
		return nil, &ValidationError{&APIError{Message: "vehicle uuid is required"}}
	}
	return listGeneric[VehicleAwardeeRecord](ctx, c, "/api/vehicles/"+pathEscape(uuid)+"/awardees/", opts.toQuery(pageRoute(ShapeVehicleAwardeesMinimal)))
}

// IterateVehicleAwardees walks every awardee under the vehicle.
func (c *Client) IterateVehicleAwardees(ctx context.Context, uuid string, opts *ListVehicleAwardeesOptions) *Iterator[VehicleAwardeeRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *ListVehicleAwardeesOptions) (*PaginatedResponse[VehicleAwardeeRecord], error) {
		return c.ListVehicleAwardees(ctx, uuid, o)
	})
}

// ListVehicleOrdersOptions controls ListVehicleOrders.
type ListVehicleOrdersOptions struct {
	ListOptions

	// Ordering is one of award_date, obligated, or total_contract_value; prefix "-" for descending.
	Ordering string
}

func (o *ListVehicleOrdersOptions) toQuery(r route) url.Values {
	if o == nil {
		o = &ListVehicleOrdersOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	setIfNotEmpty(q, "ordering", o.Ordering)
	return q
}

// ListVehicleOrders lists task orders placed under a contracting
// vehicle's child IDVs (/api/vehicles/{uuid}/orders/).
func (c *Client) ListVehicleOrders(ctx context.Context, uuid string, opts *ListVehicleOrdersOptions) (*PaginatedResponse[ContractRecord], error) {
	if uuid == "" {
		return nil, &ValidationError{&APIError{Message: "vehicle uuid is required"}}
	}
	return listGeneric[ContractRecord](ctx, c, "/api/vehicles/"+pathEscape(uuid)+"/orders/", opts.toQuery(pageRoute(ShapeVehicleOrdersMinimal)))
}

// IterateVehicleOrders walks every task order under the vehicle.
func (c *Client) IterateVehicleOrders(ctx context.Context, uuid string, opts *ListVehicleOrdersOptions) *Iterator[ContractRecord] {
	return iterate(ctx, opts, func(ctx context.Context, o *ListVehicleOrdersOptions) (*PaginatedResponse[ContractRecord], error) {
		return c.ListVehicleOrders(ctx, uuid, o)
	})
}
