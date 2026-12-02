package alad

import (
	"context"
	"net/http"
	"net/url"
)

// Customer identifies the payer on a checkout.
type Customer struct {
	Name  string `json:"name,omitempty"`
	Phone string `json:"phone,omitempty"`
	Email string `json:"email,omitempty"`
}

// Item is a line item on a checkout.
type Item struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

// SettlementAccount is a bank/wallet account that funds settle into.
type SettlementAccount struct {
	Bank          string `json:"bank"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name,omitempty"`
}

// CheckoutParams are the inputs to CreateCheckout.
type CheckoutParams struct {
	// Amount in ETB (e.g. 250.00). Required unless Items are priced.
	Amount float64 `json:"amount,omitempty"`
	// Items, when set, can determine the amount.
	Items []Item `json:"items,omitempty"`

	SuccessURL string `json:"success_url,omitempty"`
	FailureURL string `json:"failure_url,omitempty"`
	CancelURL  string `json:"cancel_url,omitempty"`
	// CallbackURL receives the webhook when the payment completes.
	CallbackURL string `json:"callback_url,omitempty"`

	Nonce          string         `json:"nonce,omitempty"`
	ExpiresMinutes int            `json:"expires_minutes,omitempty"`
	Customer       *Customer      `json:"-"`
	Metadata       map[string]any `json:"metadata,omitempty"`

	SettlementAccounts []SettlementAccount `json:"settlement_accounts,omitempty"`
	SavedAccountIDs    []int64             `json:"saved_account_ids,omitempty"`

	// Flattened customer fields (the API accepts top-level name/phone/email).
	Name  string `json:"name,omitempty"`
	Phone string `json:"phone,omitempty"`
	Email string `json:"email,omitempty"`
}

// Checkout is a hosted checkout session.
type Checkout struct {
	OrderID          string         `json:"-"`
	Token            string         `json:"token"`
	Status           string         `json:"status"`
	Amount           float64        `json:"-"`
	Currency         string         `json:"currency"`
	PaymentMethod    string         `json:"payment_method"`
	PaymentReference string         `json:"payment_reference"`
	PayURL           string         `json:"-"`
	ExpiresAt        string         `json:"expires_at"`
	Customer         *Customer      `json:"customer,omitempty"`
	Items            []Item         `json:"items,omitempty"`
	Metadata         map[string]any `json:"metadata,omitempty"`
	// Raw is the decoded response object for fields not modeled above.
	Raw map[string]any `json:"-"`
}

func checkoutFromMap(m map[string]any) *Checkout {
	co := &Checkout{Raw: m}
	co.OrderID = firstString(m, "order_id", "sessionId", "session_id")
	co.Token = firstString(m, "token")
	co.Status = firstString(m, "status")
	co.Currency = firstString(m, "currency")
	co.PaymentMethod = firstString(m, "payment_method")
	co.PaymentReference = firstString(m, "payment_reference")
	co.PayURL = firstString(m, "pay_url", "paymentUrl", "payment_url")
	co.ExpiresAt = firstString(m, "expires_at")
	co.Amount = firstFloat(m, "amount", "totalAmount", "total_amount")
	return co
}

func firstFloat(m map[string]any, keys ...string) float64 {
	for _, k := range keys {
		if v, ok := m[k].(float64); ok {
			return v
		}
	}
	return 0
}

// CreateCheckout creates a hosted checkout session and returns it. Direct the
// payer to Checkout.PayURL.
func (c *Client) CreateCheckout(ctx context.Context, p CheckoutParams) (*Checkout, error) {
	if p.Customer != nil {
		if p.Name == "" {
			p.Name = p.Customer.Name
		}
		if p.Phone == "" {
			p.Phone = p.Customer.Phone
		}
		if p.Email == "" {
			p.Email = p.Customer.Email
		}
	}
	var env map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/checkout/session", nil, p, &env); err != nil {
		return nil, err
	}
	// The create response nests the session under "data" and also exposes
	// order_id / pay_url at the top level.
	data, _ := env["data"].(map[string]any)
	if data == nil {
		data = map[string]any{}
	}
	if _, ok := data["order_id"]; !ok {
		if v, ok := env["order_id"]; ok {
			data["order_id"] = v
		}
	}
	if _, ok := data["pay_url"]; !ok {
		if v, ok := env["pay_url"]; ok {
			data["pay_url"] = v
		}
	}
	return checkoutFromMap(data), nil
}

// GetCheckout retrieves a checkout session by its public token or order id.
func (c *Client) GetCheckout(ctx context.Context, token string) (*Checkout, error) {
	var env map[string]any
	if err := c.do(ctx, http.MethodGet, "/api/v1/checkouts/"+url.PathEscape(token), nil, nil, &env); err != nil {
		return nil, err
	}
	return checkoutFromMap(pickObject(env, "checkout", "data")), nil
}

// CancelCheckout cancels an open checkout session.
func (c *Client) CancelCheckout(ctx context.Context, token string) (*Checkout, error) {
	var env map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/checkouts/"+url.PathEscape(token)+"/cancel", nil, nil, &env); err != nil {
		return nil, err
	}
	return checkoutFromMap(pickObject(env, "checkout", "data")), nil
}

// ConfirmParams are the inputs to ConfirmCheckout.
type ConfirmParams struct {
	PaymentMethod    string `json:"payment_method,omitempty"`
	PaymentReference string `json:"payment_reference,omitempty"`
	Phone            string `json:"phone,omitempty"`
	AccountNumber    string `json:"account_number,omitempty"`
}

// ConfirmResult is the outcome of ConfirmCheckout.
type ConfirmResult struct {
	OK       bool      `json:"ok"`
	Error    string    `json:"error"`
	Redirect string    `json:"redirect"`
	Checkout *Checkout `json:"-"`
}

// ConfirmCheckout submits a payment reference against a session.
func (c *Client) ConfirmCheckout(ctx context.Context, token string, p ConfirmParams) (*ConfirmResult, error) {
	var env map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/checkouts/"+url.PathEscape(token)+"/confirm", nil, p, &env); err != nil {
		return nil, err
	}
	r := &ConfirmResult{
		OK:       boolish(env["ok"]),
		Error:    firstString(env, "error"),
		Redirect: firstString(env, "redirect"),
	}
	if obj := pickObject(env, "checkout", "data"); obj != nil {
		r.Checkout = checkoutFromMap(obj)
	}
	return r, nil
}

func pickObject(m map[string]any, keys ...string) map[string]any {
	for _, k := range keys {
		if v, ok := m[k].(map[string]any); ok {
			return v
		}
	}
	return map[string]any{}
}

func boolish(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t != 0
	case string:
		return t == "true" || t == "1"
	default:
		return false
	}
}
