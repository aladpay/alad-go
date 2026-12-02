// Command quickstart is a minimal end-to-end example for the Alad Go SDK.
//
//	ALAD_API_KEY=lk_live_... go run ./examples/quickstart
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	alad "github.com/aladpay/alad-go"
)

func main() {
	ctx := context.Background()
	client := alad.New(os.Getenv("ALAD_API_KEY"))

	// 1. Create a hosted checkout and send the payer to PayURL.
	co, err := client.CreateCheckout(ctx, alad.CheckoutParams{
		Amount:      250, // ETB
		SuccessURL:  "https://shop.example/success",
		CallbackURL: "https://shop.example/webhooks/alad",
		Name:        "Abebe",
		Phone:       "0911000000",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Pay URL:", co.PayURL)
	fmt.Println("Order:", co.OrderID, "status:", co.Status)

	// 2. Later, confirm status (poll or from your webhook).
	latest, err := client.GetCheckout(ctx, co.Token)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Latest status:", latest.Status)

	// 3. Verify a bank reference directly.
	res, err := client.Verify(ctx, alad.VerifyParams{Bank: "cbe", Reference: "FT25ABC123"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Verify:", res.Status, "valid:", res.Valid)
}
