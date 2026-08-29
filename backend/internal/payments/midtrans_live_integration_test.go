package payments

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"
	midtranssdk "github.com/midtrans/midtrans-go"

	"kopicok/backend/internal/config"
	"kopicok/backend/internal/models"
)

// TestMidtransSnapLiveIntegration is opt-in because it calls the real Midtrans
// Sandbox API and creates a pending test order in the merchant dashboard.
func TestMidtransSnapLiveIntegration(t *testing.T) {
	if os.Getenv("KOPICOK_RUN_MIDTRANS_TESTS") != "1" {
		t.Skip("set KOPICOK_RUN_MIDTRANS_TESTS=1 to call Midtrans Sandbox")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load backend .env: %v", err)
	}

	midtransConfig, err := config.LoadMidtransConfig()
	if err != nil {
		t.Fatalf("load Midtrans config: %v", err)
	}
	if midtransConfig.Environment != midtranssdk.Sandbox {
		t.Fatal("live integration test refuses to create an order outside Midtrans Sandbox")
	}

	productID := int64(1)
	orderID := "KOPICOK-IT-" + time.Now().UTC().Format("20060102T150405.000000000")
	detail := models.TransactionDetail{
		Transaction: models.Transaction{
			TransactionNumber: orderID,
			PaymentMethod:     models.PaymentMethodQRIS,
			Total:             15_000,
		},
		Items: []models.TransactionItem{
			{
				ProductID:           &productID,
				ProductNameSnapshot: "KopiCok Midtrans Integration Test",
				Quantity:            1,
				UnitPrice:           15_000,
				Subtotal:            15_000,
			},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	result, err := NewMidtransGateway(
		midtransConfig.ServerKey,
		midtransConfig.Environment,
	).CreateSnap(ctx, detail)
	if err != nil {
		t.Fatalf("create live Sandbox Snap transaction: %v", err)
	}
	if strings.TrimSpace(result.Token) == "" {
		t.Fatal("Midtrans returned an empty Snap token")
	}
	redirectURL, err := url.ParseRequestURI(result.RedirectURL)
	if err != nil || redirectURL.Scheme != "https" || !strings.HasSuffix(redirectURL.Hostname(), "midtrans.com") {
		t.Fatalf("Midtrans returned an invalid Snap redirect URL: %q", result.RedirectURL)
	}

	t.Logf("Midtrans Sandbox Snap generated successfully for order %s", orderID)
}
