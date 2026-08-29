package repository

import (
	"errors"
	"testing"

	"kopicok/backend/internal/models"
)

func TestCheckoutChange(t *testing.T) {
	tests := []struct {
		name       string
		method     models.PaymentMethod
		received   int64
		total      int64
		wantChange int64
		wantError  error
	}{
		{name: "exact cash", method: models.PaymentMethodCash, received: 30_000, total: 30_000},
		{name: "cash change", method: models.PaymentMethodCash, received: 50_000, total: 30_000, wantChange: 20_000},
		{name: "insufficient cash", method: models.PaymentMethodCash, received: 20_000, total: 30_000, wantError: ErrInsufficientPayment},
		{name: "qris", method: models.PaymentMethodQRIS, received: 0, total: 30_000},
		{name: "transfer with cash", method: models.PaymentMethodTransfer, received: 1, total: 30_000, wantError: ErrUnexpectedCash},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			change, err := checkoutChange(test.method, test.received, test.total)
			if !errors.Is(err, test.wantError) || change != test.wantChange {
				t.Fatalf("checkoutChange() = %d, %v; want %d, %v", change, err, test.wantChange, test.wantError)
			}
		})
	}
}

func TestSameCheckoutRequestIsScopedToCashier(t *testing.T) {
	productID := int64(7)
	cashierID := int64(9)
	detail := models.TransactionDetail{
		Transaction: models.Transaction{
			CashierID:     &cashierID,
			CustomerName:  "Budi",
			OrderType:     models.OrderTypeDineIn,
			PaymentMethod: models.PaymentMethodCash,
			CashReceived:  50_000,
		},
		Items: []models.TransactionItem{{ProductID: &productID, Variant: models.OrderVariantIce, Quantity: 2}},
	}
	input := models.CheckoutInput{
		CustomerName:  "Budi",
		OrderType:     models.OrderTypeDineIn,
		PaymentMethod: models.PaymentMethodCash,
		CashReceived:  50_000,
		Items:         []models.CheckoutItemInput{{ProductID: productID, Variant: models.OrderVariantIce, Quantity: 2}},
	}
	if !sameCheckoutRequest(detail, input, cashierID) {
		t.Fatal("identical checkout should match")
	}
	if sameCheckoutRequest(detail, input, 10) {
		t.Fatal("another cashier must not be able to replay this transaction")
	}
	input.Items[0].Variant = models.OrderVariantHot
	if sameCheckoutRequest(detail, input, cashierID) {
		t.Fatal("another variant must not replay the transaction")
	}
}
