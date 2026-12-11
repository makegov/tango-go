package tango

import (
	"context"
	"time"
)

// APIKey is one of the caller's API keys, as GET /api/api-keys/ returns it.
type APIKey struct {
	Name     *string    `json:"name,omitempty"`
	Key      *string    `json:"key,omitempty"`
	Created  *time.Time `json:"created,omitempty"`
	IsActive *bool      `json:"is_active,omitempty"`

	// Extra captures fields the server adds that aren't in the typed surface yet.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON decodes field by field, keeping unknown and mistyped keys in Extra.
func (k *APIKey) UnmarshalJSON(data []byte) error { return unmarshalShaped(data, k) }

// MarshalJSON encodes the typed fields plus every Extra key, a typed field winning a clash.
func (k APIKey) MarshalJSON() ([]byte, error) { return marshalShaped(k) }

// ListAPIKeys returns the authenticated user's API keys (GET /api/api-keys/).
//
// The route does not paginate: it returns every key as a bare JSON array.
func (c *Client) ListAPIKeys(ctx context.Context) ([]APIKey, error) {
	return getGeneric[[]APIKey](ctx, c, "/api/api-keys/", nil, "")
}
