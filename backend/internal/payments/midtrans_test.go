package payments

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	midtranssdk "github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"

	"kopicok/backend/internal/models"
)

func TestParseGrossAmountWithoutFloat(t *testing.T) {
	tests := []struct {
		raw       string
		want      int64
		wantError bool
	}{
		{raw: "30000", want: 30_000},
		{raw: "30000.00", want: 30_000},
		{raw: "0.000", want: 0},
		{raw: "30000.50", wantError: true},
		{raw: "-1.00", wantError: true},
		{raw: "not-money", wantError: true},
	}
	for _, test := range tests {
		amount, err := parseGrossAmount(test.raw)
		if test.wantError {
			if !errors.Is(err, ErrInvalidMidtransAmount) {
				t.Fatalf("parseGrossAmount(%q) error = %v", test.raw, err)
			}
			continue
		}
		if err != nil || amount != test.want {
			t.Fatalf("parseGrossAmount(%q) = %d, %v; want %d", test.raw, amount, err, test.want)
		}
	}
}

func TestEnabledPayments(t *testing.T) {
	if got := enabledPayments(models.PaymentMethodQRIS); len(got) != 1 || got[0] != snap.PaymentTypeGopay {
		t.Fatalf("QRIS enabled payments = %v", got)
	}
	if got := enabledPayments(models.PaymentMethodTransfer); len(got) != 1 || got[0] != snap.PaymentTypeBankTransfer {
		t.Fatalf("transfer enabled payments = %v", got)
	}
}

func TestTruncateRunes(t *testing.T) {
	input := "Kopi " + string(make([]rune, 0))
	input += "abcdefghijklmnopqrstuv"
	if got := truncateRunes(input, 5); got != "Kopi " {
		t.Fatalf("truncateRunes() = %q", got)
	}
}

func TestTransactionItemNameIncludesVariant(t *testing.T) {
	item := models.TransactionItem{
		ProductNameSnapshot: "KopiCok",
		Variant:             models.OrderVariantIce,
	}
	if got := transactionItemName(item); got != "KopiCok - Ice" {
		t.Fatalf("transactionItemName() = %q", got)
	}
	item.Variant = models.OrderVariantUnspecified
	if got := transactionItemName(item); got != "KopiCok" {
		t.Fatalf("legacy transactionItemName() = %q", got)
	}
}

func TestSecureHTTPClientDoesNotUseDebugLogging(t *testing.T) {
	client := secureHTTPClient()
	logger, ok := client.Logger.(*midtranssdk.LoggerImplementation)
	if !ok {
		t.Fatalf("unexpected logger type %T", client.Logger)
	}
	if logger.LogLevel > midtranssdk.LogError {
		t.Fatalf("Midtrans logger level = %d; debug/info could expose Authorization", logger.LogLevel)
	}
	if client.HttpClient.Timeout != 15*time.Second {
		t.Fatalf("Midtrans HTTP timeout = %v", client.HttpClient.Timeout)
	}
}

func TestConfigureSnapOptionsOverridesDashboardNotificationURL(t *testing.T) {
	ctx := context.Background()
	options := &midtranssdk.ConfigOptions{}
	configureSnapOptions(options, ctx, "TRX-OVERRIDE-123")

	if options.Ctx != ctx {
		t.Fatal("Snap request context was not configured")
	}
	if options.PaymentIdempotencyKey == nil || *options.PaymentIdempotencyKey != "TRX-OVERRIDE-123" {
		t.Fatalf("Snap idempotency key = %v", options.PaymentIdempotencyKey)
	}
	if options.PaymentOverrideNotification == nil ||
		*options.PaymentOverrideNotification != midtransNotificationOverrideURL {
		t.Fatalf("Snap notification override = %v", options.PaymentOverrideNotification)
	}
	if options.PaymentAppendNotification != nil {
		t.Fatal("Snap must override, not append, the dashboard Notification URL")
	}
}

func TestMidtransErrorLoggingIsDetailedAndRedactsServerKey(t *testing.T) {
	const serverKey = "SB-Mid-server-secret-test-value"
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, nil))
	gateway := newMidtransGateway(serverKey, midtranssdk.Sandbox, logger)
	gateway.logAPIError(
		context.Background(),
		"create_snap",
		"TRX-LOG-123",
		&midtranssdk.Error{
			Message:    "Midtrans rejected the request",
			StatusCode: 401,
			RawError:   errors.New("credential " + serverKey + " is invalid\nretry later"),
		},
		"gross_amount_rupiah", int64(15_000),
	)

	logged := output.String()
	for _, expected := range []string{
		"Midtrans API request failed",
		"operation=create_snap",
		"environment=sandbox",
		"order_id=TRX-LOG-123",
		"failure_kind=authentication",
		"http_status=401",
		"gross_amount_rupiah=15000",
		"[REDACTED]",
	} {
		if !strings.Contains(logged, expected) {
			t.Fatalf("Midtrans error log %q does not contain %q", logged, expected)
		}
	}
	if strings.Contains(logged, serverKey) {
		t.Fatalf("Midtrans error log leaked server key: %q", logged)
	}
	if strings.Contains(logged, "\nretry later") {
		t.Fatalf("Midtrans error log allows newline injection: %q", logged)
	}
}

func TestMidtransFailureKind(t *testing.T) {
	tests := []struct {
		name string
		err  *midtranssdk.Error
		want string
	}{
		{name: "authentication", err: &midtranssdk.Error{StatusCode: 403}, want: "authentication"},
		{name: "rate limit", err: &midtranssdk.Error{StatusCode: 429}, want: "rate_limit"},
		{name: "provider", err: &midtranssdk.Error{StatusCode: 503}, want: "provider"},
		{name: "request", err: &midtranssdk.Error{StatusCode: 400}, want: "request"},
		{name: "timeout", err: &midtranssdk.Error{RawError: context.DeadlineExceeded}, want: "timeout"},
		{name: "transport", err: &midtranssdk.Error{RawError: errors.New("transport stopped")}, want: "transport"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := midtransFailureKind(test.err); got != test.want {
				t.Fatalf("midtransFailureKind() = %q; want %q", got, test.want)
			}
		})
	}
}
