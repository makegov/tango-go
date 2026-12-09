package tango

import (
	"context"
	"net/url"
	"strconv"
)

// MetricsOwnerType enumerates the three owner types under which Tango
// exposes rolling-window metrics.
const (
	MetricsOwnerNAICS  = "naics"
	MetricsOwnerPSC    = "psc"
	MetricsOwnerEntity = "entity"
)

// ListMetricsOptions selects an owner (NAICS code, PSC code, or entity
// UEI) and the rolling-window parameters for the metrics endpoint.
//
// Metrics live under three distinct owner paths in the API:
//   - /api/naics/{code}/metrics/{months}/{period_grouping}/
//   - /api/psc/{code}/metrics/{months}/{period_grouping}/
//   - /api/entities/{uei}/metrics/{months}/{period_grouping}/
//
// ListMetrics is a thin dispatcher over the three typed wrappers
// (GetNAICSMetrics, GetPSCMetrics, GetEntityMetrics).
type ListMetricsOptions struct {
	// OwnerType is one of "naics", "psc", or "entity" (see the
	// MetricsOwner* constants).
	OwnerType string

	// OwnerID is the code/UEI of the owner: NAICS code, PSC code, or
	// entity UEI.
	OwnerID string

	// Months is the rolling-window length in months. Must be > 0.
	Months int

	// PeriodGrouping is the aggregation granularity for the window —
	// typically "month", "quarter", or "year". Free-text in the path;
	// path-escaped by the client.
	PeriodGrouping string

	MetricsOptions
}

// MetricsOptions tunes a metrics GET; the zero value sends nothing.
type MetricsOptions struct {
	// FiscalYear aligns the periods to the federal fiscal year (October through September) instead of the calendar.
	FiscalYear bool
	// GroupBy splits each period by these fields, sent comma-joined; the API returns 400 for a field it can't group by.
	GroupBy []string
	// Rolling adds rolling averages to each period; the API skips them, with a warning, when GroupBy is set.
	Rolling bool
}

func (o *MetricsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.FiscalYear {
		q.Set("fiscal_year", "true")
	}
	setComma(q, "group_by", o.GroupBy)
	if o.Rolling {
		q.Set("rolling", "true")
	}
	return q
}

// MetricsResponse is the rolling-window award totals GetNAICSMetrics, GetPSCMetrics, GetEntityMetrics, and ListMetrics return.
// Its owner is NAICSCode, PSCCode, or Recipient, by route; the other two stay nil.
type MetricsResponse struct {
	Count *int `json:"count,omitempty"`
	// Description restates the window, grouping, and period the totals cover.
	Description *string `json:"description,omitempty"`
	// Warning names an option the API skipped, such as Rolling with GroupBy.
	Warning   *string          `json:"warning,omitempty"`
	NAICSCode *CodeDescription `json:"naics_code,omitempty"`
	PSCCode   *CodeDescription `json:"psc_code,omitempty"`
	Recipient *AwardRecipient  `json:"recipient,omitempty"`
	Results   []MetricsPeriod  `json:"results,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (m *MetricsResponse) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, m) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (m MetricsResponse) MarshalJSON() ([]byte, error) { return marshalShaped(m) }

// MetricsPeriod is one period's totals: Month or Quarter is set by the period grouping, and Agency or Department by GroupBy.
type MetricsPeriod struct {
	Year    *int `json:"year,omitempty"`
	Month   *int `json:"month,omitempty"`
	Quarter *int `json:"quarter,omitempty"`
	// Agency is the funding agency's short code and Department the funding department's code, each set only when GroupBy names it.
	Agency          *string  `json:"agency,omitempty"`
	Department      *string  `json:"department,omitempty"`
	AwardsObligated *float64 `json:"awards_obligated,omitempty"`
	AwardsCount     *int     `json:"awards_count,omitempty"`
	// SubawardsObligated and SubawardsCount come only from GetEntityMetrics.
	SubawardsObligated *float64 `json:"subawards_obligated,omitempty"`
	SubawardsCount     *int     `json:"subawards_count,omitempty"`
	// RollingAvg is set when Rolling is: the average of AwardsObligated over this period and the one before it.
	RollingAvg *float64 `json:"rolling_avg,omitempty"`

	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (m *MetricsPeriod) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, m) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (m MetricsPeriod) MarshalJSON() ([]byte, error) { return marshalShaped(m) }

// GetNAICSMetrics returns rolling-window metrics for a NAICS code.
// Endpoint: GET /api/naics/{code}/metrics/{months}/{periodGrouping}/.
// Mirrors Node `getNAICSMetrics` and Python `get_naics_metrics`.
func (c *Client) GetNAICSMetrics(ctx context.Context, code string, months int, periodGrouping string, opts *MetricsOptions) (*MetricsResponse, error) {
	if code == "" {
		return nil, &ValidationError{&APIError{Message: "NAICS code is required"}}
	}
	if months <= 0 {
		return nil, &ValidationError{&APIError{Message: "months must be > 0"}}
	}
	if periodGrouping == "" {
		return nil, &ValidationError{&APIError{Message: "periodGrouping is required"}}
	}
	path := "/api/naics/" + pathEscape(code) + "/metrics/" + strconv.Itoa(months) + "/" + pathEscape(periodGrouping) + "/"
	return getGeneric[*MetricsResponse](ctx, c, path, opts.toQuery(), "")
}

// GetPSCMetrics returns rolling-window metrics for a PSC code.
// Endpoint: GET /api/psc/{code}/metrics/{months}/{periodGrouping}/.
// Mirrors Node `getPSCMetrics` and Python `get_psc_metrics`.
func (c *Client) GetPSCMetrics(ctx context.Context, code string, months int, periodGrouping string, opts *MetricsOptions) (*MetricsResponse, error) {
	if code == "" {
		return nil, &ValidationError{&APIError{Message: "PSC code is required"}}
	}
	if months <= 0 {
		return nil, &ValidationError{&APIError{Message: "months must be > 0"}}
	}
	if periodGrouping == "" {
		return nil, &ValidationError{&APIError{Message: "periodGrouping is required"}}
	}
	path := "/api/psc/" + pathEscape(code) + "/metrics/" + strconv.Itoa(months) + "/" + pathEscape(periodGrouping) + "/"
	return getGeneric[*MetricsResponse](ctx, c, path, opts.toQuery(), "")
}

// GetEntityMetrics returns rolling-window metrics for an entity (by
// UEI). Endpoint: GET /api/entities/{uei}/metrics/{months}/{periodGrouping}/.
// Mirrors Node `getEntityMetrics` and Python `get_entity_metrics`.
func (c *Client) GetEntityMetrics(ctx context.Context, uei string, months int, periodGrouping string, opts *MetricsOptions) (*MetricsResponse, error) {
	if uei == "" {
		return nil, &ValidationError{&APIError{Message: "UEI is required"}}
	}
	if months <= 0 {
		return nil, &ValidationError{&APIError{Message: "months must be > 0"}}
	}
	if periodGrouping == "" {
		return nil, &ValidationError{&APIError{Message: "periodGrouping is required"}}
	}
	path := "/api/entities/" + pathEscape(uei) + "/metrics/" + strconv.Itoa(months) + "/" + pathEscape(periodGrouping) + "/"
	return getGeneric[*MetricsResponse](ctx, c, path, opts.toQuery(), "")
}

// ListMetrics is a convenience dispatcher that routes to one of
// GetNAICSMetrics, GetPSCMetrics, or GetEntityMetrics based on
// opts.OwnerType. Mirrors Node `listMetrics`.
//
// Returns *ValidationError on unknown OwnerType, empty OwnerID,
// non-positive Months, or empty PeriodGrouping.
func (c *Client) ListMetrics(ctx context.Context, opts ListMetricsOptions) (*MetricsResponse, error) {
	if opts.OwnerID == "" {
		return nil, &ValidationError{&APIError{Message: "OwnerID is required"}}
	}
	if opts.Months <= 0 {
		return nil, &ValidationError{&APIError{Message: "Months must be > 0"}}
	}
	if opts.PeriodGrouping == "" {
		return nil, &ValidationError{&APIError{Message: "PeriodGrouping is required"}}
	}
	mo := &opts.MetricsOptions
	switch opts.OwnerType {
	case MetricsOwnerNAICS:
		return c.GetNAICSMetrics(ctx, opts.OwnerID, opts.Months, opts.PeriodGrouping, mo)
	case MetricsOwnerPSC:
		return c.GetPSCMetrics(ctx, opts.OwnerID, opts.Months, opts.PeriodGrouping, mo)
	case MetricsOwnerEntity:
		return c.GetEntityMetrics(ctx, opts.OwnerID, opts.Months, opts.PeriodGrouping, mo)
	default:
		return nil, &ValidationError{&APIError{Message: "OwnerType must be one of: naics, psc, entity"}}
	}
}
