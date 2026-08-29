package services

import (
	"context"
	"errors"
	"testing"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/payments"
	"kopicok/backend/internal/repository"
)

func TestPaymentServiceVerifiesMidtransBeforeUpdating(t *testing.T) {
	transactions := &paymentRepositoryFake{transaction: paymentTestTransaction()}
	gateway := &paymentGatewayFake{status: payments.VerifiedStatus{
		OrderID:           "TRX-TEST-123",
		GrossAmount:       30_000,
		TransactionStatus: "settlement",
	}}
	result, err := NewPaymentService(transactions, gateway).HandleMidtransNotification(
		context.Background(), "TRX-TEST-123",
	)
	if err != nil {
		t.Fatalf("HandleMidtransNotification() error = %v", err)
	}
	if result.PaymentStatus != models.PaymentStatusPaid || transactions.updated != models.PaymentStatusPaid {
		t.Fatalf("payment status = %q, persisted = %q", result.PaymentStatus, transactions.updated)
	}
	if result.TransactionStatus != "settlement" {
		t.Fatalf("verified Midtrans transaction status = %q", result.TransactionStatus)
	}
}

func TestPaymentServiceRejectsAmountAndOrderMismatch(t *testing.T) {
	tests := []struct {
		name      string
		status    payments.VerifiedStatus
		wantError error
	}{
		{
			name: "order mismatch",
			status: payments.VerifiedStatus{
				OrderID: "TRX-OTHER", GrossAmount: 30_000, TransactionStatus: "settlement",
			},
			wantError: ErrMidtransOrderMismatch,
		},
		{
			name: "amount mismatch",
			status: payments.VerifiedStatus{
				OrderID: "TRX-TEST-123", GrossAmount: 1, TransactionStatus: "settlement",
			},
			wantError: ErrMidtransAmountMismatch,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transactions := &paymentRepositoryFake{transaction: paymentTestTransaction()}
			_, err := NewPaymentService(transactions, &paymentGatewayFake{status: test.status}).HandleMidtransNotification(
				context.Background(), "TRX-TEST-123",
			)
			if !errors.Is(err, test.wantError) {
				t.Fatalf("error = %v, want %v", err, test.wantError)
			}
			if transactions.updated != "" {
				t.Fatal("unverified notification updated payment status")
			}
		})
	}
}

func TestMapMidtransPaymentStatus(t *testing.T) {
	tests := []struct {
		transactionStatus string
		fraudStatus       string
		current           models.PaymentStatus
		want              models.PaymentStatus
	}{
		{transactionStatus: "capture", fraudStatus: "accept", current: models.PaymentStatusPending, want: models.PaymentStatusPaid},
		{transactionStatus: "capture", fraudStatus: "challenge", current: models.PaymentStatusPending, want: models.PaymentStatusPending},
		{transactionStatus: "settlement", current: models.PaymentStatusPending, want: models.PaymentStatusPaid},
		{transactionStatus: "pending", current: models.PaymentStatusPending, want: models.PaymentStatusPending},
		{transactionStatus: "deny", current: models.PaymentStatusPending, want: models.PaymentStatusPending},
		{transactionStatus: "cancel", current: models.PaymentStatusPending, want: models.PaymentStatusCancelled},
		{transactionStatus: "expire", current: models.PaymentStatusPending, want: models.PaymentStatusExpired},
		{transactionStatus: "failure", current: models.PaymentStatusPending, want: models.PaymentStatusFailed},
		{transactionStatus: "refund", current: models.PaymentStatusPaid, want: models.PaymentStatusRefunded},
	}
	for _, test := range tests {
		got, err := mapMidtransPaymentStatus(test.transactionStatus, test.fraudStatus, test.current)
		if err != nil || got != test.want {
			t.Fatalf("mapMidtransPaymentStatus(%q, %q) = %q, %v; want %q", test.transactionStatus, test.fraudStatus, got, err, test.want)
		}
	}
}

func TestPaymentServiceRejectsUnsafeOrderIDBeforeDatabaseOrGateway(t *testing.T) {
	transactions := &paymentRepositoryFake{transaction: paymentTestTransaction()}
	gateway := &paymentGatewayFake{}
	if _, err := NewPaymentService(transactions, gateway).HandleMidtransNotification(
		context.Background(), "../../status",
	); err == nil {
		t.Fatal("unsafe Midtrans order ID should be rejected")
	}
	if transactions.findCalled || gateway.called {
		t.Fatal("unsafe order ID reached database or Midtrans")
	}
}

func TestPaymentStatusWatchEnforcesCashierOwnership(t *testing.T) {
	cashierID := int64(2)
	transaction := paymentTestTransaction()
	transaction.CashierID = &cashierID
	tests := []struct {
		name      string
		user      models.User
		wantError error
	}{
		{name: "own cashier transaction", user: models.User{ID: cashierID, Role: models.UserRoleCashier}},
		{name: "other cashier transaction", user: models.User{ID: 3, Role: models.UserRoleCashier}, wantError: ErrPaymentWatchForbidden},
		{name: "owner may monitor transaction", user: models.User{ID: 9, Role: models.UserRoleOwner}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &paymentRepositoryFake{transaction: transaction}
			snapshot, err := NewPaymentService(repository, nil).GetPaymentStatus(
				context.Background(),
				"TRX-TEST-123",
				test.user,
			)
			if !errors.Is(err, test.wantError) {
				t.Fatalf("GetPaymentStatus() error = %v; want %v", err, test.wantError)
			}
			if test.wantError == nil &&
				(snapshot.OrderID != "TRX-TEST-123" || snapshot.PaymentStatus != models.PaymentStatusPending) {
				t.Fatalf("GetPaymentStatus() = %+v", snapshot)
			}
		})
	}
}

func paymentTestTransaction() models.Transaction {
	orderID := "TRX-TEST-123"
	return models.Transaction{
		ID:              1,
		MidtransOrderID: &orderID,
		PaymentMethod:   models.PaymentMethodQRIS,
		PaymentStatus:   models.PaymentStatusPending,
		Total:           30_000,
	}
}

type paymentRepositoryFake struct {
	transaction models.Transaction
	updated     models.PaymentStatus
	findErr     error
	findCalled  bool
}

func (r *paymentRepositoryFake) FindByMidtransOrderID(context.Context, string) (models.Transaction, error) {
	r.findCalled = true
	if r.findErr != nil {
		return models.Transaction{}, r.findErr
	}
	return r.transaction, nil
}

func (r *paymentRepositoryFake) UpdatePaymentStatus(
	_ context.Context,
	_ string,
	status models.PaymentStatus,
) error {
	r.updated = status
	return nil
}

type paymentGatewayFake struct {
	status payments.VerifiedStatus
	err    error
	called bool
}

func (g *paymentGatewayFake) CreateSnap(context.Context, models.TransactionDetail) (payments.SnapResult, error) {
	return payments.SnapResult{}, nil
}

func (g *paymentGatewayFake) CheckStatus(context.Context, string) (payments.VerifiedStatus, error) {
	g.called = true
	return g.status, g.err
}

var _ repository.PaymentRepository = (*paymentRepositoryFake)(nil)
