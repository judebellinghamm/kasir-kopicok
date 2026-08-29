package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/payments"
	"kopicok/backend/internal/repository"
)

var ErrPaymentGatewayUnavailable = errors.New("payment gateway unavailable")

type CheckoutResult struct {
	Transaction models.TransactionDetail
	Replayed    bool
}

type CheckoutService struct {
	transactions repository.CheckoutRepository
	gateway      payments.Gateway
}

func NewCheckoutService(transactions repository.CheckoutRepository, gateway payments.Gateway) *CheckoutService {
	return &CheckoutService{transactions: transactions, gateway: gateway}
}

func (s *CheckoutService) Create(
	ctx context.Context,
	input models.CheckoutInput,
	cashier models.User,
) (CheckoutResult, error) {
	normalized, err := validateCheckoutInput(input)
	if err != nil {
		return CheckoutResult{}, err
	}
	detail, replayed, err := s.transactions.Create(ctx, normalized, cashier)
	if err != nil {
		return CheckoutResult{}, err
	}
	if detail.PaymentMethod != models.PaymentMethodCash && detail.SnapTokenURL == nil {
		if s.gateway == nil {
			return CheckoutResult{}, ErrPaymentGatewayUnavailable
		}
		snapResult, gatewayErr := s.gateway.CreateSnap(ctx, detail)
		if gatewayErr != nil {
			return CheckoutResult{}, fmt.Errorf("%w: %w", ErrPaymentGatewayUnavailable, gatewayErr)
		}
		if detail.MidtransOrderID == nil {
			return CheckoutResult{}, errors.New("non-cash transaction has no Midtrans order ID")
		}
		if err := s.transactions.SaveSnapURL(
			ctx,
			detail.ID,
			*detail.MidtransOrderID,
			snapResult.RedirectURL,
		); err != nil {
			return CheckoutResult{}, fmt.Errorf("save Snap URL: %w", err)
		}
		detail.SnapTokenURL = &snapResult.RedirectURL
	}
	return CheckoutResult{Transaction: detail, Replayed: replayed}, nil
}

func validateCheckoutInput(input models.CheckoutInput) (models.CheckoutInput, error) {
	input.IdempotencyKey = strings.TrimSpace(input.IdempotencyKey)
	input.CustomerName = strings.TrimSpace(input.CustomerName)
	if len(input.IdempotencyKey) < 8 || len(input.IdempotencyKey) > 100 {
		return models.CheckoutInput{}, &ValidationError{Message: "Idempotency-Key harus 8-100 karakter"}
	}
	for _, char := range input.IdempotencyKey {
		if unicode.IsSpace(char) || unicode.IsControl(char) {
			return models.CheckoutInput{}, &ValidationError{Message: "Idempotency-Key tidak boleh mengandung spasi atau karakter kontrol"}
		}
	}
	if input.CustomerName == "" {
		return models.CheckoutInput{}, &ValidationError{Message: "customer_name wajib diisi"}
	}
	if utf8.RuneCountInString(input.CustomerName) > 100 {
		return models.CheckoutInput{}, &ValidationError{Message: "customer_name maksimal 100 karakter"}
	}
	if input.OrderType != models.OrderTypeDineIn && input.OrderType != models.OrderTypeTakeaway {
		return models.CheckoutInput{}, &ValidationError{Message: "order_type harus dine_in atau takeaway"}
	}
	if input.PaymentMethod != models.PaymentMethodCash &&
		input.PaymentMethod != models.PaymentMethodQRIS &&
		input.PaymentMethod != models.PaymentMethodTransfer {
		return models.CheckoutInput{}, &ValidationError{Message: "payment_method harus cash, qris, atau transfer"}
	}
	if input.CashReceived < 0 {
		return models.CheckoutInput{}, &ValidationError{Message: "cash_received tidak boleh negatif"}
	}
	if len(input.Items) == 0 {
		return models.CheckoutInput{}, &ValidationError{Message: "items wajib berisi minimal satu produk"}
	}
	if len(input.Items) > 100 {
		return models.CheckoutInput{}, &ValidationError{Message: "items maksimal 100 produk"}
	}
	type itemIdentity struct {
		productID int64
		variant   models.OrderVariant
	}
	seen := make(map[itemIdentity]struct{}, len(input.Items))
	for index := range input.Items {
		item := &input.Items[index]
		if item.ProductID <= 0 {
			return models.CheckoutInput{}, &ValidationError{Message: "product_id wajib berupa ID positif"}
		}
		if item.Quantity <= 0 {
			return models.CheckoutInput{}, &ValidationError{Message: "quantity harus lebih besar dari 0"}
		}
		item.Variant = models.OrderVariant(strings.ToLower(strings.TrimSpace(string(item.Variant))))
		if item.Variant != models.OrderVariantIce && item.Variant != models.OrderVariantHot {
			return models.CheckoutInput{}, &ValidationError{Message: "variant harus ice atau hot"}
		}
		identity := itemIdentity{productID: item.ProductID, variant: item.Variant}
		if _, duplicate := seen[identity]; duplicate {
			return models.CheckoutInput{}, &ValidationError{Message: "kombinasi product_id dan variant tidak boleh duplikat"}
		}
		seen[identity] = struct{}{}
	}
	return input, nil
}
