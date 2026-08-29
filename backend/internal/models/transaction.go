package models

import "time"

type OrderType string

const (
	OrderTypeDineIn   OrderType = "dine_in"
	OrderTypeTakeaway OrderType = "takeaway"
)

type PaymentMethod string

const (
	PaymentMethodCash     PaymentMethod = "cash"
	PaymentMethodQRIS     PaymentMethod = "qris"
	PaymentMethodTransfer PaymentMethod = "transfer"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusExpired   PaymentStatus = "expired"
	PaymentStatusCancelled PaymentStatus = "cancelled"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

// Transaction represents a completed sale. Monetary fields use whole Rupiah.
type Transaction struct {
	ID                  int64         `json:"id"`
	IdempotencyKey      string        `json:"idempotency_key"`
	TransactionNumber   string        `json:"transaction_number"`
	CashierID           *int64        `json:"cashier_id"`
	CashierNameSnapshot string        `json:"cashier_name_snapshot"`
	CustomerName        string        `json:"customer_name"`
	OrderType           OrderType     `json:"order_type"`
	PaymentMethod       PaymentMethod `json:"payment_method"`
	PaymentStatus       PaymentStatus `json:"payment_status"`
	MidtransOrderID     *string       `json:"midtrans_order_id,omitempty"`
	SnapTokenURL        *string       `json:"snap_token_url,omitempty"`
	Total               int64         `json:"total_amount"`
	CashReceived        int64         `json:"cash_received"`
	ChangeAmount        int64         `json:"change_amount"`
	CreatedAt           time.Time     `json:"created_at"`
}
