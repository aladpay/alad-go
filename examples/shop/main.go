// Command shop is an example web shop that takes payments through Alad.
//
//	GET  /                 product page with a "Pay" button
//	POST /checkout         creates a hosted checkout and redirects to Alad
//	GET  /success          where Alad sends the payer back
//	POST /webhooks/alad    Alad's callback; re-checks the session before fulfilling
//	GET  /verify?bank=cbe&reference=FT...   verify a transfer reference
//
// Run:
//
//	ALAD_API_KEY=lk_test_... PUBLIC_URL=https://your-tunnel.example go run ./examples/shop
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	alad "github.com/aladpay/alad-go"
)

const (
	productName  = "Habesha coffee, 500g"
	productPrice = 250.0
)

var page = template.Must(template.New("page").Parse(`<!doctype html><meta charset="utf-8"><title>Alad example shop</title>
<body style="font-family:system-ui;max-width:32rem;margin:4rem auto">
<h1>{{.Name}}</h1><p>{{printf "%.2f" .Price}} ETB</p>
<form method="post" action="/checkout"><button>Pay with Alad</button></form></body>`))

type shop struct {
	alad      *alad.Client
	publicURL string

	mu   sync.Mutex
	paid map[string]bool // use your database in a real app
}

func main() {
	port := env("PORT", "8000")
	opts := []alad.Option{}
	if u := os.Getenv("ALAD_BASE_URL"); u != "" {
		opts = append(opts, alad.WithBaseURL(u))
	}
	s := &shop{
		alad:      alad.New(env("ALAD_API_KEY", "lk_test_replace_me"), opts...),
		publicURL: strings.TrimRight(env("PUBLIC_URL", "http://localhost:"+port), "/"),
		paid:      map[string]bool{},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		_ = page.Execute(w, map[string]any{"Name": productName, "Price": productPrice})
	})
	mux.HandleFunc("POST /checkout", s.checkout)
	mux.HandleFunc("GET /success", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "<p>Thanks! Order %s is being confirmed.</p>", template.HTMLEscapeString(r.URL.Query().Get("order_id")))
	})
	mux.HandleFunc("POST /webhooks/alad", s.webhook)
	mux.HandleFunc("GET /verify", s.verify)

	log.Printf("Example shop on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func (s *shop) checkout(w http.ResponseWriter, r *http.Request) {
	co, err := s.alad.CreateCheckout(r.Context(), alad.CheckoutParams{
		Amount:      productPrice,
		Items:       []alad.Item{{Name: productName, Quantity: 1, Price: productPrice}},
		SuccessURL:  s.publicURL + "/success",
		CancelURL:   s.publicURL + "/",
		CallbackURL: s.publicURL + "/webhooks/alad",
		Nonce:       randomID(), // idempotency key
	})
	if err != nil {
		http.Error(w, "Could not start checkout: "+err.Error(), http.StatusBadGateway)
		return
	}
	http.Redirect(w, r, co.PayURL, http.StatusSeeOther)
}

func (s *shop) webhook(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	event, err := alad.ParseWebhook(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	// Webhooks are unsigned: always re-check with the API before fulfilling.
	co, err := s.alad.GetCheckout(r.Context(), event.OrderID)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	if co.Status == "paid" || co.Status == "completed" {
		s.mu.Lock()
		first := !s.paid[co.OrderID]
		s.paid[co.OrderID] = true
		s.mu.Unlock()
		if first {
			log.Printf("fulfil order %s: %.2f %s", co.OrderID, co.Amount, co.Currency)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"received": true})
}

func (s *shop) verify(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := s.alad.Verify(r.Context(), alad.VerifyParams{URL: q.Get("url"), Bank: q.Get("bank"), Reference: q.Get("reference")})
	if err != nil {
		status := http.StatusBadGateway
		var apiErr *alad.APIError
		if errors.As(err, &apiErr) {
			status = apiErr.StatusCode
		}
		writeJSON(w, status, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"valid": res.Valid, "status": res.Status, "bank": res.Bank, "data": res.Data})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
