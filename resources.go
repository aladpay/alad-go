package alad

import (
	"context"
	"net/http"
)

// Institution is a supported bank or wallet.
type Institution struct {
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	LogoURL      string `json:"logo_url"`
	Enabled      bool   `json:"enabled"`
	NeedsAccount bool   `json:"needs_account"`
}

// ListInstitutions returns the supported banks and wallets.
func (c *Client) ListInstitutions(ctx context.Context) ([]Institution, error) {
	var env struct {
		Data []Institution `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/institutions", nil, nil, &env); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// ListPlans returns the public pricing plans as decoded objects.
func (c *Client) ListPlans(ctx context.Context) ([]map[string]any, error) {
	var env struct {
		Data []map[string]any `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/plans", nil, nil, &env); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// Status is the platform status snapshot.
type Status struct {
	OK         bool             `json:"ok"`
	Status     string           `json:"status"`
	CheckedAt  string           `json:"checkedAt"`
	Components []map[string]any `json:"components"`
	Raw        map[string]any   `json:"-"`
}

// GetStatus returns the current platform status.
func (c *Client) GetStatus(ctx context.Context) (*Status, error) {
	var m map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/status", nil, nil, &m); err != nil {
		return nil, err
	}
	s := &Status{
		OK:        boolish(m["ok"]),
		Status:    firstString(m, "status"),
		CheckedAt: firstString(m, "checkedAt"),
		Raw:       m,
	}
	if comps, ok := m["components"].([]any); ok {
		for _, c := range comps {
			if cm, ok := c.(map[string]any); ok {
				s.Components = append(s.Components, cm)
			}
		}
	}
	return s, nil
}
