package alad

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testClient(h http.Handler) (*Client, *httptest.Server) {
	srv := httptest.NewServer(h)
	return New("lk_test_key", WithBaseURL(srv.URL)), srv
}

func TestCreateCheckout(t *testing.T) {
	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/checkout/session" || r.Method != http.MethodPost {
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer lk_test_key" {
			t.Fatalf("auth header = %q", got)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["amount"].(float64) != 250 {
			t.Fatalf("amount = %v", body["amount"])
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"order_id":"LK123","pay_url":"https://pay.alad.et/LK123",
			"data":{"sessionId":"LK123","token":"tok_1","paymentUrl":"https://pay.alad.et/LK123",
			"totalAmount":250,"currency":"ETB","expires_at":"2026-01-01T00:00:00Z"}}`))
	}))
	defer srv.Close()

	co, err := c.CreateCheckout(context.Background(), CheckoutParams{Amount: 250, SuccessURL: "https://x/ok"})
	if err != nil {
		t.Fatal(err)
	}
	if co.OrderID != "LK123" || co.Token != "tok_1" {
		t.Fatalf("order=%q token=%q", co.OrderID, co.Token)
	}
	if co.PayURL != "https://pay.alad.et/LK123" {
		t.Fatalf("pay_url = %q", co.PayURL)
	}
	if co.Amount != 250 || co.Currency != "ETB" {
		t.Fatalf("amount=%v currency=%q", co.Amount, co.Currency)
	}
}

func TestVerify(t *testing.T) {
	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/verify" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("reference") != "FT123" {
			t.Fatalf("reference = %q", r.URL.Query().Get("reference"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"valid":true,"status":"valid","bank":"cbe","data":{"amount":100}}`))
	}))
	defer srv.Close()

	res, err := c.Verify(context.Background(), VerifyParams{Bank: "cbe", Reference: "FT123"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Valid || res.Status != "valid" || res.Bank != "cbe" {
		t.Fatalf("got %+v", res)
	}
}

func TestAPIError(t *testing.T) {
	c, srv := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":true,"success":false,"msg":"invalid or missing API key"}`))
	}))
	defer srv.Close()

	_, err := c.ListInstitutions(context.Background())
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 401 || apiErr.Message != "invalid or missing API key" {
		t.Fatalf("got %+v", apiErr)
	}
}

func TestParseWebhook(t *testing.T) {
	body := []byte(`{"order_id":"LK1","status":"paid","amount":250,"currency":"ETB",
		"customer":{"name":"Abebe"},"metadata":{"cart":"9"}}`)
	e, err := ParseWebhook(body)
	if err != nil {
		t.Fatal(err)
	}
	if !e.Paid() || e.OrderID != "LK1" || e.Customer.Name != "Abebe" {
		t.Fatalf("got %+v", e)
	}
}
