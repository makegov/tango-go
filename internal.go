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

	// Limit is the page size. The server caps this at 100 on most
	// endpoints. 0 means "use the server default".
	Limit int

	// Cursor is the keyset cursor for a cursor-paginated route: pass the Cursor field from the previous response.
	// It is sent only to routes that page by cursor; a page-numbered route ignores it.
	Cursor string

	// Shape is the comma-separated field selector for dynamic response
	// shaping. Use one of the Shape* constants or roll your own. Empty
	// means "use the API default for this endpoint".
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

// route describes a list route's paging, so a request carries only the paging param the route reads.
type route struct {
	paging pagingMode
}

var (
	pageRoute   = route{paging: pagePaging}
	cursorRoute = route{paging: cursorPaging}
)

// applyTo writes the paging and shaping fields into q, respecting "zero means absent" and sending only the paging param r reads.
func (o *ListOptions) applyTo(q url.Values, r route) {
	if o == nil {
		return
	}
	switch r.paging {
	case cursorPaging:
		setIfNotEmpty(q, "cursor", o.Cursor)
	default:
		if o.Page > 0 {
			q.Set("page", strconv.Itoa(o.Page))
		}
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	applyShaping(q, o.Shape, o.Flat, o.FlatLists, o.Joiner)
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
	// Limit is the page size; 0 means "use the server default".
	Limit int
}

func (o *TransactionsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	setIfNonZeroInt(q, "page", o.Page)
	setIfNonZeroInt(q, "limit", o.Limit)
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
