package tango

import (
	"context"
	"encoding/json"
	"fmt"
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
	// Page is the 1-based page number. It is sent only to routes that page by page number; a cursor-paginated route ignores it.
	Page int

	// Limit is the page size. 0 sends the route's default (25 on most lists); the server clamps an oversized value.
	Limit int

	// Cursor is the keyset cursor for a cursor-paginated route: pass the Cursor field from the previous response.
	// It is sent only to routes that page by cursor; a page-numbered route ignores it.
	Cursor string

	// Shape is the comma-separated field selector for dynamic response shaping. Use one of the Shape* constants or roll your own.
	// Empty sends the SDK's default shape for the route (its Shape* preset); ShapeServerDefault sends none, so the API applies its own default.
	Shape string

	// Flat collapses nested objects into dot-separated keys in the
	// response. Default false.
	Flat bool

	// FlatLists when true flattens list-valued nested fields as well.
	// Only meaningful when Flat is true.
	FlatLists bool

	// Joiner is the separator the API puts between nested keys when Flat is true (the API's default is "."). It is sent only with Flat.
	Joiner string
}

func (o *ListOptions) setPage(page int, cursor string) {
	o.Page = page
	o.Cursor = cursor
}

func (o *TransactionsOptions) setPage(page int, _ string) { o.Page = page }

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

// applyTo writes the paging and shaping fields into q, sending only the paging param r reads and r's defaults for an unset Limit or Shape; a nil o sends just the defaults.
func (o *ListOptions) applyTo(q url.Values, r route) {
	var lo ListOptions
	if o != nil {
		lo = *o
	}
	switch r.paging {
	case cursorPaging:
		setIfNotEmpty(q, "cursor", lo.Cursor)
	default:
		if lo.Page > 0 {
			q.Set("page", strconv.Itoa(lo.Page))
		}
	}
	setLimit(q, "limit", lo.Limit, r.limit)
	applyShaping(q, resolveShape(lo.Shape, r.shape), lo.Flat, lo.FlatLists, lo.Joiner)
}

// resolveShape picks the shape to send: the caller's, else the route's default, and none for ShapeServerDefault.
func resolveShape(shape, defaultShape string) string {
	switch shape {
	case "":
		return defaultShape
	case ShapeServerDefault:
		return ""
	}
	return shape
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

// applyShaping writes the shape, flat, flat_lists, and joiner params; joiner goes only with flat, since the API reads it only there.
func applyShaping(q url.Values, shape string, flat, flatLists bool, joiner string) {
	setIfNotEmpty(q, "shape", shape)
	if flat {
		q.Set("flat", "true")
		setIfNotEmpty(q, "joiner", joiner)
	}
	if flatLists {
		q.Set("flat_lists", "true")
	}
}

// TransactionsOptions pages a contract or IDV /transactions/ route, which reads only page and limit: it takes no filters, and the API rejects shape and ordering there.
type TransactionsOptions struct {
	// Page is the 1-based page number.
	Page int
	// Limit is the page size; 0 sends 100.
	Limit int
}

func (o *TransactionsOptions) toQuery() url.Values {
	if o == nil {
		o = &TransactionsOptions{}
	}
	q := url.Values{}
	setIfNonZeroInt(q, "page", o.Page)
	setLimit(q, "limit", o.Limit, transactionsPageSize)
	return q
}

// applyExtra writes each Extra entry into q, replacing a typed param of the same name.
// A nil or empty value sends nothing, and a []string is joined with "|", the API's OR separator. Any other type is a *ValidationError, since it has no wire form.
func applyExtra(q url.Values, extra map[string]any) error {
	for k, v := range extra {
		s, err := extraValue(v)
		if err != nil {
			return &ValidationError{&APIError{Message: fmt.Sprintf("Extra[%q]: %v", k, err)}}
		}
		if s != "" {
			q.Set(k, s)
		}
	}
	return nil
}

func extraValue(v any) (string, error) {
	switch t := v.(type) {
	case nil:
		return "", nil
	case string:
		return t, nil
	case bool:
		return strconv.FormatBool(t), nil
	case int:
		return strconv.Itoa(t), nil
	case int8, int16, int32, int64:
		return fmt.Sprint(t), nil
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprint(t), nil
	case float32:
		return strconv.FormatFloat(float64(t), 'f', -1, 32), nil
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64), nil
	case []string:
		return strings.Join(t, "|"), nil
	}
	return "", fmt.Errorf("unsupported value type %T; pass a string, number, bool, or []string", v)
}

// setIfNotEmpty writes key=value only when value isn't empty/zero.
func setIfNotEmpty(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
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

// listGeneric runs a GET against a list endpoint and returns a typed
// PaginatedResponse. Used by every list method on Client.
func listGeneric[T any](ctx context.Context, c *Client, path string, q url.Values) (*PaginatedResponse[T], error) {
	var header http.Header
	raw, err := c.do(ctx, requestSpec{method: "GET", path: path, query: q, respHeader: &header})
	if err != nil {
		return nil, err
	}
	out, err := decodePaginated[T](raw)
	if err != nil {
		return nil, err
	}
	out.CountType = strings.ToLower(header.Get(countTypeHeader))
	return out, nil
}

// getGeneric runs a GET against a detail endpoint and decodes into T.
func getGeneric[T any](ctx context.Context, c *Client, path string, q url.Values) (T, error) {
	var zero T
	raw, err := c.do(ctx, requestSpec{method: "GET", path: path, query: q})
	if err != nil {
		return zero, err
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return zero, &APIError{Message: "decode response", Cause: err}
	}
	return out, nil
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
