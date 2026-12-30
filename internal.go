package tango

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// countTypeHeader says whether a list response's count is exact or a query-planner estimate.
const countTypeHeader = "X-Results-CountType"

// ListOptions is the shared embed for every list endpoint. Per-resource
// options structs embed this so callers can set pagination + shaping on
// any list call.
type ListOptions struct {
	// Page is the 1-based page number, for a route that pages by page number; setting it on a cursor-paginated route makes the call return *ValidationError.
	Page int

	// Limit is the page size. 0 sends the route's default (25 on most lists); the server clamps an oversized value.
	Limit int

	// Cursor is the keyset cursor for a cursor-paginated route: pass the Cursor field from the previous response.
	// Setting it on a page-numbered route makes the call return *ValidationError.
	Cursor string

	// Shape is the comma-separated field selector: a Shape* preset or your own.
	// Empty sends what the client's DefaultShapeMode picks, the route's preset unless set otherwise.
	Shape string

	// ServerDefaultShape sends no shape, so the API applies its own default for the route, whatever the client's DefaultShapeMode.
	// Setting it with Shape makes the call return *ValidationError.
	ServerDefaultShape bool

	// Flat collapses nested objects into dot-separated keys in the
	// response. Default false.
	Flat bool

	// FlatLists when true flattens list-valued nested fields as well.
	// Only meaningful when Flat is true.
	FlatLists bool

	// Joiner is the separator the API puts between nested keys when Flat is true (the API's default is "."); setting it without Flat makes the call return *ValidationError.
	Joiner string
}

func (o *ListOptions) setPage(page int, cursor string) {
	o.Page = page
	o.Cursor = cursor
}

func (o *ListOptions) startPage() (int, string) { return o.Page, o.Cursor }

func (o *PageOptions) setPage(page int, _ string) { o.Page = page }

func (o *PageOptions) startPage() (int, string) { return o.Page, "" }

// pagingMode is how a list route pages: by page number or by keyset cursor.
type pagingMode int

const (
	pagePaging pagingMode = iota
	cursorPaging
)

// The page size a list sends when the caller leaves Limit at 0, matching the other Tango SDKs.
const (
	defaultPageSize            = 25
	transactionsPageSize       = 100
	assistanceListingsPageSize = 10
)

// route describes a list route: how it pages, and the limit and shape the SDK sends when the caller sets none.
type route struct {
	paging pagingMode
	limit  int
	shape  string
}

// pageRoute is a page-numbered list with the default page size and the given default shape ("" sends none).
func pageRoute(shape string) route {
	return route{paging: pagePaging, limit: defaultPageSize, shape: shape}
}

// cursorRoute is a cursor-paginated list with the default page size and the given default shape.
func cursorRoute(shape string) route {
	return route{paging: cursorPaging, limit: defaultPageSize, shape: shape}
}

// applyTo writes the paging and shaping params and r's default for an unset Limit, refusing the paging field r doesn't read.
// It returns the default-shape preset for (*Client).do to apply, "" when the caller set a Shape.
func (o *ListOptions) applyTo(q url.Values, r route) (string, error) {
	var lo ListOptions
	if o != nil {
		lo = *o
	}
	switch r.paging {
	case cursorPaging:
		if lo.Page != 0 {
			return "", &ValidationError{&APIError{Message: "this route pages by cursor, so it reads no Page; pass the previous response's Cursor"}}
		}
		setIfNotEmpty(q, "cursor", lo.Cursor)
	default:
		if lo.Cursor != "" {
			return "", &ValidationError{&APIError{Message: "this route pages by page number, so it reads no Cursor; pass Page"}}
		}
		if lo.Page > 0 {
			q.Set("page", strconv.Itoa(lo.Page))
		}
	}
	setLimit(q, "limit", lo.Limit, r.limit)
	return applyShaping(q, lo.Shape, r.shape, lo.ServerDefaultShape, lo.Flat, lo.FlatLists, lo.Joiner)
}

// setLimit writes the caller's page size, or the route's default when the caller set none.
func setLimit(q url.Values, key string, limit, defaultLimit int) {
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > 0 {
		q.Set(key, strconv.Itoa(limit))
	}
}

// applyShaping writes the shape, flat, flat_lists, and joiner params; the API reads joiner only with flat, so joiner without flat is refused.
// It returns preset when the caller set neither a shape nor serverDefault, so (*Client).do can send it under DefaultShapeModeMinimal.
func applyShaping(q url.Values, shape, preset string, serverDefault, flat, flatLists bool, joiner string) (string, error) {
	var unsent string
	switch {
	case serverDefault && shape != "":
		return "", &ValidationError{&APIError{Message: "Shape and ServerDefaultShape are both set; set one"}}
	case joiner != "" && !flat:
		return "", &ValidationError{&APIError{Message: "Joiner applies only with Flat; set Flat or drop Joiner"}}
	case shape != "":
		q.Set("shape", shape)
	case !serverDefault:
		unsent = preset
	}
	if flat {
		q.Set("flat", "true")
		setIfNotEmpty(q, "joiner", joiner)
	}
	if flatLists {
		q.Set("flat_lists", "true")
	}
	return unsent, nil
}

// PageOptions pages a route that reads page and limit but no cursor or shape; options with filters of their own embed it.
type PageOptions struct {
	// Page is the 1-based page number; 0 means the first page.
	Page int
	// Limit is the page size; 0 sends the route's default (100 on the transaction routes, 10 on the assistance listings, 25 elsewhere).
	Limit int
}

// query writes page and limit, sending defaultLimit for an unset Limit.
func (o *PageOptions) query(defaultLimit int) url.Values {
	var p PageOptions
	if o != nil {
		p = *o
	}
	q := url.Values{}
	setIfNonZeroInt(q, "page", p.Page)
	setLimit(q, "limit", p.Limit, defaultLimit)
	return q
}

// Pipe is an Extra value that sends its items as one "a|b" value, the OR form most filters read.
type Pipe []string

// Comma is an Extra value that sends its items as one "a,b" value, the form the budget *__in filters, metrics group_by, and a multi-field ordering read.
type Comma []string

// Repeated is an Extra value that sends each item as its own key=item pair, the form organizations type reads.
type Repeated []string

// pagingOptions names the typed option for each paging key, which Extra may not set: an iterator whose page Extra pinned would fetch that page forever.
var pagingOptions = map[string]string{"page": "Page", "cursor": "Cursor", "limit": "Limit"}

// applyExtra writes each Extra entry into q, replacing a typed param of the same name; an empty string or list sends nothing.
// A value must be a string, an integer, a finite float, a bool, Pipe, Comma, or Repeated, and a paging key is refused; either mistake is a *ValidationError.
func applyExtra(q url.Values, extra map[string]any) error {
	for k, v := range extra {
		if opt, ok := pagingOptions[k]; ok {
			return &ValidationError{&APIError{Message: fmt.Sprintf("Extra[%q]: set the typed %s option instead", k, opt)}}
		}
		switch t := v.(type) {
		case Pipe:
			setIfNotEmpty(q, k, strings.Join(t, "|"))
		case Comma:
			setIfNotEmpty(q, k, strings.Join(t, ","))
		case Repeated:
			if len(t) > 0 {
				q[k] = append([]string(nil), t...)
			}
		default:
			s, ok := scalarParam(v)
			if !ok {
				return &ValidationError{&APIError{Message: fmt.Sprintf("Extra[%q]: unsupported value %v (%T); pass a string, number, or bool, or wrap a list in Pipe, Comma, or Repeated", k, v, v)}}
			}
			setIfNotEmpty(q, k, s)
		}
	}
	return nil
}

// scalarParam renders a string, integer, finite float, or bool as the API reads it: a number in plain decimal and a bool as true or false.
func scalarParam(v any) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, true
	case bool:
		return strconv.FormatBool(t), true
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprint(t), true
	case float32:
		return finiteDecimal(float64(t), 32)
	case float64:
		return finiteDecimal(t, 64)
	}
	return "", false
}

// finiteDecimal formats f without an exponent; NaN and infinities have no decimal form, so they are refused.
func finiteDecimal(f float64, bitSize int) (string, bool) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "", false
	}
	return strconv.FormatFloat(f, 'f', -1, bitSize), true
}

// setIfNotEmpty writes key=value only when value isn't empty/zero.
func setIfNotEmpty(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

// setPipe writes values joined with "|", which the API reads as OR; an empty list sends nothing.
func setPipe(q url.Values, key string, values []string) {
	setIfNotEmpty(q, key, strings.Join(values, "|"))
}

// setComma writes values joined with ",", the form ordering, opportunities domain, and the budget *__in filters read; an empty list sends nothing.
func setComma(q url.Values, key string, values []string) {
	setIfNotEmpty(q, key, strings.Join(values, ","))
}

func setIfNonZeroInt(q url.Values, key string, value int) {
	if value != 0 {
		q.Set(key, strconv.Itoa(value))
	}
}

func setIfNotNilBool(q url.Values, key string, value *bool) {
	if value != nil {
		q.Set(key, strconv.FormatBool(*value))
	}
}

// listGeneric runs a GET against a list endpoint and returns a typed PaginatedResponse; preset is the route's default shape, "" for none.
func listGeneric[T any](ctx context.Context, c *Client, path string, q url.Values, preset string) (*PaginatedResponse[T], error) {
	out, _, err := listRaw[T](ctx, c, path, q, preset)
	return out, err
}

// listRaw is listGeneric that also returns the response body, for a route that sends page-level keys beside results.
func listRaw[T any](ctx context.Context, c *Client, path string, q url.Values, preset string) (*PaginatedResponse[T], []byte, error) {
	var header http.Header
	raw, err := c.do(ctx, requestSpec{method: "GET", path: path, query: q, preset: preset, respHeader: &header})
	if err != nil {
		return nil, nil, err
	}
	out, err := decodePaginated[T](raw)
	if err != nil {
		return nil, nil, err
	}
	out.CountType = strings.ToLower(header.Get(countTypeHeader))
	return out, raw, nil
}

// pageHead is the keys the budget routes send beside results; unmarshalShaped keeps the envelope's own keys in Extra, which nothing reads.
type pageHead struct {
	FederalAccountSymbol *string `json:"federal_account_symbol,omitempty"`
	FiscalYear           *int    `json:"fiscal_year,omitempty"`
	UEI                  *string `json:"uei,omitempty"`

	Extra map[string]any `json:"-"`
}

func decodePageHead(raw []byte) (pageHead, error) {
	var h pageHead
	if err := unmarshalShaped(raw, &h); err != nil {
		return pageHead{}, &APIError{Message: "decode list response: " + err.Error()}
	}
	return h, nil
}

// getGeneric runs a GET against a detail endpoint and decodes into T; preset is the route's default shape, "" for none.
func getGeneric[T any](ctx context.Context, c *Client, path string, q url.Values, preset string) (T, error) {
	var zero T
	raw, err := c.do(ctx, requestSpec{method: "GET", path: path, query: q, preset: preset})
	if err != nil {
		return zero, err
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return zero, &APIError{Message: "decode response", Cause: err}
	}
	return out, nil
}

// getShaped runs a shaped detail GET with opts' shaping params and preset as the route's default shape.
func getShaped[T any](ctx context.Context, c *Client, path string, opts *GetEntityOptions, preset string) (T, error) {
	q, preset, err := opts.toQuery(preset)
	if err != nil {
		var zero T
		return zero, err
	}
	return getGeneric[T](ctx, c, path, q, preset)
}

// postGeneric runs a POST and decodes the JSON response into T.
func postGeneric[T any](ctx context.Context, c *Client, path string, body any) (T, error) {
	var zero T
	raw, err := c.do(ctx, requestSpec{method: "POST", path: path, body: body})
	if err != nil {
		return zero, err
	}
	var out T
	if len(raw) == 0 {
		return out, nil
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return zero, &APIError{Message: "decode response", Cause: err}
	}
	return out, nil
}

// patchGeneric runs a PATCH and decodes the JSON response into T.
func patchGeneric[T any](ctx context.Context, c *Client, path string, body any) (T, error) {
	var zero T
	raw, err := c.do(ctx, requestSpec{method: "PATCH", path: path, body: body})
	if err != nil {
		return zero, err
	}
	var out T
	if len(raw) == 0 {
		return out, nil
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return zero, &APIError{Message: "decode response", Cause: err}
	}
	return out, nil
}

// deleteEndpoint runs a DELETE and discards the response.
func (c *Client) deleteEndpoint(ctx context.Context, path string) error {
	_, err := c.do(ctx, requestSpec{method: "DELETE", path: path})
	return err
}

// pathEscape is url.PathEscape with one extra quirk: the API rejects
// "+" for spaces in path segments, so we use PathEscape (which uses %20)
// rather than QueryEscape. Centralized so callers don't have to think.
func pathEscape(s string) string { return url.PathEscape(s) }

// checkPath refuses a path in which a caller's value could change the route: the API decodes "%2F" before routing, and dot segments resolve.
func checkPath(path string) error {
	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." || strings.Contains(segment, "%2F") {
			value, err := url.PathUnescape(segment)
			if err != nil {
				value = segment
			}
			return &ValidationError{&APIError{Message: "not a valid path value: " + strconv.Quote(value)}}
		}
	}
	return nil
}
