package services

import (
	"context"
	"errors"
	"testing"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/payments"
)

func TestCheckoutServiceValidatesAndNormalizesInput(t *testing.T) {
	repository := &checkoutRepositoryFake{}
	service := NewCheckoutService(repository, nil)
	cashier := models.User{ID: 9, Name: "Cashier", Role: models.UserRoleCashier}
	_, err := service.Create(context.Background(), models.CheckoutInput{
		IdempotencyKey: "  checkout-123  ",
		CustomerName:   "  Budi  ",
		OrderType:      models.OrderTypeDineIn,
		PaymentMethod:  models.PaymentMethodCash,
		CashReceived:   50_000,
		Items:          []models.CheckoutItemInput{{ProductID: 1, Variant: " Ice ", Quantity: 2}},
	}, cashier)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if repository.input.IdempotencyKey != "checkout-123" || repository.input.CustomerName != "Budi" {
		t.Fatalf("input was not normalized: %+v", repository.input)
	}
	if repository.input.Items[0].Variant != models.OrderVariantIce {
		t.Fatalf("variant was not normalized: %+v", repository.input.Items[0])
	}
	if repository.cashier.ID != cashier.ID {
		t.Fatalf("authenticated cashier not passed to repository: %+v", repository.cashier)
	}
}

func TestCheckoutCreatesAndPersistsSnapURLForNonCash(t *testing.T) {
	repository := &checkoutRepositoryFake{}
	gateway := &checkoutGatewayFake{result: payments.SnapResult{RedirectURL: "https://app.sandbox.midtrans.com/snap/test"}}
	result, err := NewCheckoutService(repository, gateway).Create(context.Background(), models.CheckoutInput{
		IdempotencyKey: "checkout-qris-123",
		CustomerName:   "Budi",
		OrderType:      models.OrderTypeDineIn,
		PaymentMethod:  models.PaymentMethodQRIS,
		Items:          []models.CheckoutItemInput{{ProductID: 1, Variant: models.OrderVariantIce, Quantity: 2}},
	}, models.User{ID: 9, Name: "Cashier"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !gateway.called || repository.savedURL != gateway.result.RedirectURL {
		t.Fatalf("Snap URL was not generated/persisted: gateway=%v repository=%+v", gateway.called, repository)
	}
	if result.Transaction.PaymentStatus != models.PaymentStatusPending || result.Transaction.SnapTokenURL == nil {
		t.Fatalf("unexpected non-cash transaction: %+v", result.Transaction)
	}
}

func TestCheckoutAllowsSameProductWithDifferentVariants(t *testing.T) {
	repository := &checkoutRepositoryFake{}
	_, err := NewCheckoutService(repository, nil).Create(context.Background(), models.CheckoutInput{
		IdempotencyKey: "checkout-variants-123",
		CustomerName:   "Budi",
		OrderType:      models.OrderTypeDineIn,
		PaymentMethod:  models.PaymentMethodCash,
		CashReceived:   50_000,
		Items: []models.CheckoutItemInput{
			{ProductID: 1, Variant: models.OrderVariantIce, Quantity: 1},
			{ProductID: 1, Variant: models.OrderVariantHot, Quantity: 1},
		},
	}, models.User{ID: 9, Name: "Cashier"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(repository.input.Items) != 2 {
		t.Fatalf("variant rows were not preserved: %+v", repository.input.Items)
	}
}

func TestCheckoutKeepsTransactionRetryableWhenMidtransFails(t *testing.T) {
	repository := &checkoutRepositoryFake{}
	gateway := &checkoutGatewayFake{err: errors.New("network down")}
	_, err := NewCheckoutService(repository, gateway).Create(context.Background(), models.CheckoutInput{
		IdempotencyKey: "checkout-qris-456",
		CustomerName:   "Budi",
		OrderType:      models.OrderTypeDineIn,
		PaymentMethod:  models.PaymentMethodQRIS,
		Items:          []models.CheckoutItemInput{{ProductID: 1, Variant: models.OrderVariantHot, Quantity: 1}},
	}, models.User{ID: 9, Name: "Cashier"})
	if !errors.Is(err, ErrPaymentGatewayUnavailable) {
		t.Fatalf("Create() error = %v, want ErrPaymentGatewayUnavailable", err)
	}
	if repository.savedURL != "" {
		t.Fatal("failed Snap request must not persist a URL")
	}
}

func TestCheckoutServiceRejectsUnsafeInputs(t *testing.T) {
	valid := models.CheckoutInput{
		IdempotencyKey: "checkout-123",
		CustomerName:   "Budi",
		OrderType:      models.OrderTypeDineIn,
		PaymentMethod:  models.PaymentMethodCash,
		CashReceived:   50_000,
		Items:          []models.CheckoutItemInput{{ProductID: 1, Variant: models.OrderVariantIce, Quantity: 1}},
	}
	tests := []struct {
		name   string
		mutate func(*models.CheckoutInput)
	}{
		{name: "missing idempotency key", mutate: func(i *models.CheckoutInput) { i.IdempotencyKey = "" }},
		{name: "control character in key", mutate: func(i *models.CheckoutInput) { i.IdempotencyKey = "checkout\n123" }},
		{name: "missing customer", mutate: func(i *models.CheckoutInput) { i.CustomerName = "" }},
		{name: "invalid order type", mutate: func(i *models.CheckoutInput) { i.OrderType = "delivery" }},
		{name: "invalid payment", mutate: func(i *models.CheckoutInput) { i.PaymentMethod = "card" }},
		{name: "negative cash", mutate: func(i *models.CheckoutInput) { i.CashReceived = -1 }},
		{name: "empty items", mutate: func(i *models.CheckoutInput) { i.Items = nil }},
		{name: "zero quantity", mutate: func(i *models.CheckoutInput) { i.Items[0].Quantity = 0 }},
		{name: "missing variant", mutate: func(i *models.CheckoutInput) { i.Items[0].Variant = "" }},
		{name: "invalid variant", mutate: func(i *models.CheckoutInput) { i.Items[0].Variant = "large" }},
		{name: "duplicate product variant", mutate: func(i *models.CheckoutInput) {
			i.Items = append(i.Items, models.CheckoutItemInput{ProductID: 1, Variant: models.OrderVariantIce, Quantity: 2})
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := valid
			input.Items = append([]models.CheckoutItemInput(nil), valid.Items...)
			test.mutate(&input)
			repository := &checkoutRepositoryFake{}
			if _, err := NewCheckoutService(repository, nil).Create(context.Background(), input, models.User{}); err == nil {
				t.Fatal("expected checkout input to be rejected")
			}
			if repository.called {
				t.Fatal("invalid checkout reached the repository")
			}
		})
	}
}

type checkoutRepositoryFake struct {
	called   bool
	input    models.CheckoutInput
	cashier  models.User
	savedURL string
}

func (r *checkoutRepositoryFake) Create(
	_ context.Context,
	input models.CheckoutInput,
	cashier models.User,
) (models.TransactionDetail, bool, error) {
	r.called = true
	r.input = input
	r.cashier = cashier
	status := models.PaymentStatusPaid
	transactionNumber := "TRX-TEST-123"
	var midtransOrderID *string
	if input.PaymentMethod != models.PaymentMethodCash {
		status = models.PaymentStatusPending
		midtransOrderID = &transactionNumber
	}
	return models.TransactionDetail{Transaction: models.Transaction{
		ID:                1,
		TransactionNumber: transactionNumber,
		PaymentMethod:     input.PaymentMethod,
		PaymentStatus:     status,
		MidtransOrderID:   midtransOrderID,
	}}, false, nil
}

func (r *checkoutRepositoryFake) SaveSnapURL(_ context.Context, _ int64, _ string, snapURL string) error {
	r.savedURL = snapURL
	return nil
}

type checkoutGatewayFake struct {
	called bool
	result payments.SnapResult
	err    error
}

func (g *checkoutGatewayFake) CreateSnap(
	context.Context,
	models.TransactionDetail,
) (payments.SnapResult, error) {
	g.called = true
	return g.result, g.err
}

func (g *checkoutGatewayFake) CheckStatus(context.Context, string) (payments.VerifiedStatus, error) {
	return payments.VerifiedStatus{}, nil
}
