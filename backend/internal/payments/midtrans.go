package payments

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	midtranssdk "github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"

	"kopicok/backend/internal/models"
)

var (
	ErrEmptySnapToken        = errors.New("Midtrans returned an empty Snap token")
	ErrEmptySnapURL          = errors.New("Midtrans returned an empty Snap redirect URL")
	ErrInvalidMidtransAmount = errors.New("Midtrans returned an invalid gross amount")
)

const midtransNotificationOverrideURL = "https://overblown-reformed-turbulent.ngrok-free.dev/api/v1/payments/midtrans/webhook"

type SnapResult struct {
	Token       string
	RedirectURL string
}

type VerifiedStatus struct {
	OrderID           string
	GrossAmount       int64
	TransactionStatus string
	FraudStatus       string
}

type Gateway interface {
	CreateSnap(ctx context.Context, transaction models.TransactionDetail) (SnapResult, error)
	CheckStatus(ctx context.Context, orderID string) (VerifiedStatus, error)
}

type MidtransGateway struct {
	serverKey   string
	environment midtranssdk.EnvironmentType
	logger      *slog.Logger
}

func NewMidtransGateway(serverKey string, environment midtranssdk.EnvironmentType) *MidtransGateway {
	return newMidtransGateway(serverKey, environment, slog.Default())
}

func newMidtransGateway(
	serverKey string,
	environment midtranssdk.EnvironmentType,
	logger *slog.Logger,
) *MidtransGateway {
	if logger == nil {
		logger = slog.Default()
	}
	return &MidtransGateway{serverKey: serverKey, environment: environment, logger: logger}
}

func (g *MidtransGateway) CreateSnap(
	ctx context.Context,
	transaction models.TransactionDetail,
) (SnapResult, error) {
	items := make([]midtranssdk.ItemDetails, 0, len(transaction.Items))
	for _, item := range transaction.Items {
		productID := "snapshot"
		if item.ProductID != nil {
			productID = strconv.FormatInt(*item.ProductID, 10)
		}
		if item.Variant == models.OrderVariantIce || item.Variant == models.OrderVariantHot {
			productID += "-" + string(item.Variant)
		}
		items = append(items, midtranssdk.ItemDetails{
			ID:    productID,
			Name:  truncateRunes(transactionItemName(item), 50),
			Price: item.UnitPrice,
			Qty:   item.Quantity,
		})
	}

	request := &snap.Request{
		TransactionDetails: midtranssdk.TransactionDetails{
			OrderID:  transaction.TransactionNumber,
			GrossAmt: transaction.Total,
		},
		Items:           &items,
		EnabledPayments: enabledPayments(transaction.PaymentMethod),
	}
	var client snap.Client
	client.New(g.serverKey, g.environment)
	client.HttpClient = secureHTTPClient()
	configureSnapOptions(client.Options, ctx, transaction.TransactionNumber)
	response, midtransError := client.CreateTransaction(request)
	if midtransError != nil {
		g.logAPIError(
			ctx,
			"create_snap",
			transaction.TransactionNumber,
			midtransError,
			"payment_method", transaction.PaymentMethod,
			"gross_amount_rupiah", transaction.Total,
			"item_count", len(transaction.Items),
		)
		return SnapResult{}, fmt.Errorf("create Midtrans Snap transaction: %w", midtransError)
	}
	if response == nil || strings.TrimSpace(response.RedirectURL) == "" {
		return SnapResult{}, ErrEmptySnapURL
	}
	if strings.TrimSpace(response.Token) == "" {
		return SnapResult{}, ErrEmptySnapToken
	}
	return SnapResult{Token: response.Token, RedirectURL: response.RedirectURL}, nil
}

func transactionItemName(item models.TransactionItem) string {
	switch item.Variant {
	case models.OrderVariantIce:
		return item.ProductNameSnapshot + " - Ice"
	case models.OrderVariantHot:
		return item.ProductNameSnapshot + " - Hot"
	default:
		return item.ProductNameSnapshot
	}
}

func configureSnapOptions(
	options *midtranssdk.ConfigOptions,
	ctx context.Context,
	idempotencyKey string,
) {
	options.SetContext(ctx)
	options.SetPaymentIdempotencyKey(idempotencyKey)
	// Midtrans sends this as X-Override-Notification. It intentionally takes
	// precedence over the Notification URL configured in the dashboard.
	options.SetPaymentOverrideNotification(midtransNotificationOverrideURL)
}

func (g *MidtransGateway) CheckStatus(ctx context.Context, orderID string) (VerifiedStatus, error) {
	if err := ctx.Err(); err != nil {
		return VerifiedStatus{}, err
	}
	var client coreapi.Client
	client.New(g.serverKey, g.environment)
	client.HttpClient = secureHTTPClient()
	response, midtransError := client.CheckTransaction(orderID)
	if midtransError != nil {
		g.logAPIError(ctx, "check_transaction", orderID, midtransError)
		return VerifiedStatus{}, fmt.Errorf("check Midtrans transaction: %w", midtransError)
	}
	if response == nil {
		return VerifiedStatus{}, errors.New("Midtrans returned an empty transaction status")
	}
	grossAmount, err := parseGrossAmount(response.GrossAmount)
	if err != nil {
		return VerifiedStatus{}, err
	}
	return VerifiedStatus{
		OrderID:           response.OrderID,
		GrossAmount:       grossAmount,
		TransactionStatus: response.TransactionStatus,
		FraudStatus:       response.FraudStatus,
	}, nil
}

func (g *MidtransGateway) logAPIError(
	ctx context.Context,
	operation string,
	orderID string,
	midtransError *midtranssdk.Error,
	extraAttributes ...any,
) {
	attributes := []any{
		"operation", operation,
		"environment", midtransEnvironmentName(g.environment),
		"order_id", orderID,
		"failure_kind", midtransFailureKind(midtransError),
		"http_status", midtransError.GetStatusCode(),
		"message", g.safeLogValue(midtransError.GetMessage()),
	}
	if rawError := midtransError.GetRawError(); rawError != nil {
		attributes = append(attributes, "cause", g.safeLogValue(rawError.Error()))
	}
	attributes = append(attributes, extraAttributes...)
	g.logger.ErrorContext(ctx, "Midtrans API request failed", attributes...)
}

func (g *MidtransGateway) safeLogValue(value string) string {
	if g.serverKey != "" {
		value = strings.ReplaceAll(value, g.serverKey, "[REDACTED]")
	}
	return sanitizeLogValue(value)
}

func midtransEnvironmentName(environment midtranssdk.EnvironmentType) string {
	switch environment {
	case midtranssdk.Sandbox:
		return "sandbox"
	case midtranssdk.Production:
		return "production"
	default:
		return "unknown"
	}
}

func midtransFailureKind(midtransError *midtranssdk.Error) string {
	statusCode := midtransError.GetStatusCode()
	switch {
	case statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden:
		return "authentication"
	case statusCode == http.StatusTooManyRequests:
		return "rate_limit"
	case statusCode >= http.StatusInternalServerError:
		return "provider"
	case statusCode >= http.StatusBadRequest:
		return "request"
	}

	rawError := midtransError.GetRawError()
	if errors.Is(rawError, context.Canceled) {
		return "context_canceled"
	}
	if errors.Is(rawError, context.DeadlineExceeded) {
		return "timeout"
	}
	var networkError net.Error
	if errors.As(rawError, &networkError) {
		if networkError.Timeout() {
			return "timeout"
		}
		return "network"
	}
	if rawError != nil {
		return "transport"
	}
	return "unknown"
}

func sanitizeLogValue(value string) string {
	value = strings.Map(func(character rune) rune {
		if character == '\n' || character == '\r' || character == '\t' {
			return ' '
		}
		if character < ' ' || character == 0x7f {
			return -1
		}
		return character
	}, value)
	return truncateRunes(strings.TrimSpace(value), 500)
}

func secureHTTPClient() *midtranssdk.HttpClientImplementation {
	return &midtranssdk.HttpClientImplementation{
		HttpClient: &http.Client{Timeout: 15 * time.Second},
		Logger:     &midtranssdk.LoggerImplementation{LogLevel: midtranssdk.LogError},
	}
}

func enabledPayments(method models.PaymentMethod) []snap.SnapPaymentType {
	if method == models.PaymentMethodTransfer {
		return []snap.SnapPaymentType{snap.PaymentTypeBankTransfer}
	}
	// Midtrans exposes GoPay as a QRIS-compatible payment method in Snap.
	return []snap.SnapPaymentType{snap.PaymentTypeGopay}
}

func parseGrossAmount(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	whole, fraction, hasFraction := strings.Cut(raw, ".")
	if whole == "" || strings.HasPrefix(whole, "-") {
		return 0, ErrInvalidMidtransAmount
	}
	if hasFraction && strings.Trim(fraction, "0") != "" {
		return 0, ErrInvalidMidtransAmount
	}
	amount, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || amount < 0 {
		return 0, ErrInvalidMidtransAmount
	}
	return amount, nil
}

func truncateRunes(value string, limit int) string {
	if utf8.RuneCountInString(value) <= limit {
		return value
	}
	runes := []rune(value)
	return string(runes[:limit])
}
