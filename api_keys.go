package tango

import "context"

// APIKey is one of the caller's API keys, as GET /api/api-keys/ returns it.
type APIKey struct {
	Name     *string `json:"name,omitempty"`
	Key      *string `json:"key,omitempty"`
	Created  *string `json:"created,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`

	// Extra captures fields the server adds that aren't in the typed surface yet.
	Extra map[string]any `json:"-"`
}

// UnmarshalJSON catches forward-compatible fields into Extra.
func (k *APIKey) UnmarshalJSON(data []byte) error {
	type alias APIKey
	return unmarshalWithExtra(data, (*alias)(k))
}

// ListAPIKeys returns the authenticated user's API keys (GET /api/api-keys/).
//
// The route does not paginate: it returns every key as a bare JSON array.
func (c *Client) ListAPIKeys(ctx context.Context) ([]APIKey, error) {
	return getGeneric[[]APIKey](ctx, c, "/api/api-keys/", nil, "")
}
