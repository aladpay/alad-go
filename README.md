# alad-go

Official Go client for the [Alad](https://alad.et) payments API — hosted
checkout and payment verification for Ethiopian banks and wallets.

```bash
go get github.com/aladpay/alad-go
```

## Usage

```go
package main

import (
	"context"
	"fmt"

	alad "github.com/aladpay/alad-go"
)

func main() {
	client := alad.New("lk_live_...") // your API key

	co, err := client.CreateCheckout(context.Background(), alad.CheckoutParams{
		Amount:      250, // ETB
		SuccessURL:  "https://shop.example/success",
		CallbackURL: "https://shop.example/webhooks/alad",
		Customer:    &alad.Customer{Name: "Abebe", Phone: "0911000000"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Send the payer to:", co.PayURL)
}
```

Point a sandbox with `alad.New(key, alad.WithBaseURL("https://sandbox.api.alad.et"))`.

## API

| Method | Description |
|---|---|
| `CreateCheckout(ctx, params)` | Create a hosted checkout; redirect to `co.PayURL`. |
| `GetCheckout(ctx, token)` | Fetch a session by token or order id. |
| `CancelCheckout(ctx, token)` | Cancel an open session. |
| `ConfirmCheckout(ctx, token, params)` | Submit a payment reference. |
| `Verify(ctx, params)` | Verify a payment at the source (bank + reference, or receipt URL). |
| `ListInstitutions(ctx)` | Supported banks and wallets. |
| `ListPlans(ctx)` | Public pricing plans. |
| `GetStatus(ctx)` | Platform status. |

Errors from non-2xx responses are returned as `*alad.APIError` (`StatusCode`, `Message`).

## Webhooks

Alad POSTs a JSON body to your `CallbackURL` when a checkout changes status:

```go
event, err := alad.ParseWebhook(requestBody)
if err == nil && event.Paid() {
	// fulfil order event.OrderID
}
```

Webhooks are not yet signed — confirm with `GetCheckout` before fulfilling.

## Examples

- [`examples/quickstart`](examples/quickstart/main.go) — create, fetch and verify from a script.
- [`examples/shop`](examples/shop/main.go) — a small `net/http` web shop with a pay button,
  success page, webhook handler and a `/verify` endpoint.

```bash
ALAD_API_KEY=lk_test_... PUBLIC_URL=https://your-tunnel.example go run ./examples/shop
```

## License

MIT
