package alad

import "encoding/json"

// WebhookEvent is the JSON body Alad POSTs to your callback_url when a
// checkout's status changes.
//
// Note: Alad does not yet sign webhooks. Treat the payload as a notification
// and confirm the authoritative status with GetCheckout before fulfilling an
// order.
type WebhookEvent struct {
	SessionID        string         `json:"sessionId"`
	OrderID          string         `json:"order_id"`
	OrderNumber      string         `json:"order_number"`
	Nonce            string         `json:"nonce,omitempty"`
	Status           string         `json:"status"`
	Amount           float64        `json:"amount"`
	TotalAmount      float64        `json:"totalAmount"`
	Currency         string         `json:"currency"`
	PaymentMethod    string         `json:"payment_method,omitempty"`
	PaymentReference string         `json:"payment_reference,omitempty"`
	FailureReason    string         `json:"failure_reason"`
	PaidAt           *string        `json:"paid_at"`
	ExpiresAt        string         `json:"expires_at,omitempty"`
	Customer         Customer       `json:"customer"`
	Items            []Item         `json:"items"`
	Metadata         map[string]any `json:"metadata"`
}

// Paid reports whether the event represents a completed payment.
func (e WebhookEvent) Paid() bool { return e.Status == "paid" || e.Status == "completed" }

// ParseWebhook decodes a webhook request body into a WebhookEvent.
func ParseWebhook(body []byte) (*WebhookEvent, error) {
	var e WebhookEvent
	if err := json.Unmarshal(body, &e); err != nil {
		return nil, err
	}
	return &e, nil
}
