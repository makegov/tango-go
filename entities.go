package tango

import (
	"context"
	"net/url"
)

// ListEntitiesOptions filters /api/entities/ (federal vendors / recipients).
type ListEntitiesOptions struct {
	ListOptions

	Search   string
	CageCode string
	// Cage is the API's alias for CageCode and filters the same field.
	// The server rejects a request that sets both.
	Cage                      string
	NAICS                     string
	Name                      string
	PSC                       string
	PurposeOfRegistrationCode string
	Socioeconomic             string
	State                     string
	TotalAwardsObligatedGte   string
	TotalAwardsObligatedLte   string
	UEI                       string
	ZipCode                   string

	Extra map[string]any
}

func (o *ListEntitiesOptions) toQuery(r route) (url.Values, error) {
	if o == nil {
		o = &ListEntitiesOptions{}
	}
	q := url.Values{}
	o.ListOptions.applyTo(q, r)
	setIfNotEmpty(q, "search", o.Search)
	setIfNotEmpty(q, "cage_code", o.CageCode)
	setIfNotEmpty(q, "cage", o.Cage)
	setIfNotEmpty(q, "naics", o.NAICS)
	setIfNotEmpty(q, "name", o.Name)
	setIfNotEmpty(q, "psc", o.PSC)
	setIfNotEmpty(q, "purpose_of_registration_code", o.PurposeOfRegistrationCode)
	setIfNotEmpty(q, "socioeconomic", o.Socioeconomic)
	setIfNotEmpty(q, "state", o.State)
	setIfNotEmpty(q, "total_awards_obligated_gte", o.TotalAwardsObligatedGte)
	setIfNotEmpty(q, "total_awards_obligated_lte", o.TotalAwardsObligatedLte)
	setIfNotEmpty(q, "uei", o.UEI)
	setIfNotEmpty(q, "zip_code", o.ZipCode)
	if err := applyExtra(q, o.Extra); err != nil {
		return nil, err
	}
	return q, nil
}

// ListEntities queries /api/entities/.
func (c *Client) ListEntities(ctx context.Context, opts *ListEntitiesOptions) (*PaginatedResponse[EntityRecord], error) {
	q, err := opts.toQuery(pageRoute(ShapeEntitiesMinimal))
	if err != nil {
		return nil, err
	}
	return listGeneric[EntityRecord](ctx, c, "/api/entities/", q)
}

// GetEntity fetches a single entity by UEI or CAGE code.
//
// With no Shape it sends ShapeEntitiesComprehensive (under the default DefaultShapeModeMinimal); pass ShapeEntitiesMinimal (or your own) for a slimmer payload.
func (c *Client) GetEntity(ctx context.Context, key string, opts *GetEntityOptions) (*EntityRecord, error) {
	if key == "" {
		return nil, &ValidationError{&APIError{Message: "entity key is required"}}
	}
	return getGeneric[*EntityRecord](ctx, c, "/api/entities/"+pathEscape(key)+"/", opts.toQuery(ShapeEntitiesComprehensive))
}

// GetEntityOptions controls shaping for GetEntity and every other shaped detail GET.
type GetEntityOptions struct {
	// Shape is the field selector. Empty sends what the client's DefaultShapeMode picks, the route's preset unless set otherwise; ShapeServerDefault sends none, so the API applies its own default.
	Shape string
	// Flat collapses nested objects into joined keys.
	Flat bool
	// FlatLists flattens list-valued nested fields as well; only meaningful with Flat.
	FlatLists bool
	// Joiner is the separator between nested keys when Flat is true (the API's default is "."); sent only with Flat.
	Joiner string
}

// IterateEntities walks every entity matching opts.
func (c *Client) IterateEntities(ctx context.Context, opts *ListEntitiesOptions) *Iterator[EntityRecord] {
	if opts == nil {
		opts = &ListEntitiesOptions{}
	}
	return &Iterator[EntityRecord]{
		ctx: ctx,
		fetch: func(ctx context.Context, page int, cursor string) (*PaginatedResponse[EntityRecord], error) {
			next := *opts
			next.Page = page
			next.Cursor = cursor
			return c.ListEntities(ctx, &next)
		},
	}
}

// toQuery writes the shaping fields a detail GET accepts, with defaultShape as the route's preset for a caller who set no Shape.
func (o *GetEntityOptions) toQuery(defaultShape string) url.Values {
	if o == nil {
		o = &GetEntityOptions{}
	}
	q := url.Values{}
	applyShaping(q, o.Shape, defaultShape, o.Flat, o.FlatLists, o.Joiner)
	return q
}
