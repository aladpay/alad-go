package alad

import (
	"context"
	"net/http"
	"net/url"
)

// VerifyParams are the inputs to Verify. Provide either a receipt URL, or a
// bank plus reference.
type VerifyParams struct {
	URL               string
	Bank              string
	Reference         string
	Phone             string
	AccountNumber     string
	SettlementAccount string
	ExpectedAmount    *float64
}

// VerifyResult is the outcome of a payment verification.
type VerifyResult struct {
	Valid   bool           `json:"valid"`
	Status  string         `json:"status"`
	Bank    string         `json:"bank"`
	LogoURL string         `json:"logo_url"`
	Cached  bool           `json:"cached"`
	Data    map[string]any `json:"data"`
	Error   string         `json:"error"`
	Raw     map[string]any `json:"-"`
}

// Verify checks a payment at the source. It uses the v2 verify endpoint.
func (c *Client) Verify(ctx context.Context, p VerifyParams) (*VerifyResult, error) {
	q := url.Values{}
	set := func(k, v string) {
		if v != "" {
			q.Set(k, v)
		}
	}
	set("url", p.URL)
	set("bank", p.Bank)
	set("reference", p.Reference)
	set("phone", p.Phone)
	set("account_number", p.AccountNumber)
	set("settlement_account", p.SettlementAccount)
	if p.ExpectedAmount != nil {
		set("expected_amount", amountString(*p.ExpectedAmount))
	}
	var m map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v2/verify", q, nil, &m); err != nil {
		return nil, err
	}
	r := &VerifyResult{
		Valid:   boolish(m["valid"]),
		Status:  firstString(m, "status"),
		Bank:    firstString(m, "bank"),
		LogoURL: firstString(m, "logo_url"),
		Cached:  boolish(m["cached"]),
		Error:   firstString(m, "error"),
		Raw:     m,
	}
	if d, ok := m["data"].(map[string]any); ok {
		r.Data = d
	}
	return r, nil
}
