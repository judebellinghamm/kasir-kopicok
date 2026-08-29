package models

type CheckoutItemInput struct {
	ProductID int64        `json:"product_id"`
	Variant   OrderVariant `json:"variant"`
	Quantity  int32        `json:"quantity"`
}

// CheckoutInput does not accept prices, totals, or cashier identity from the
// client. Those values come from locked database rows and authenticated context.
type CheckoutInput struct {
	IdempotencyKey string              `json:"-"`
	CustomerName   string              `json:"customer_name"`
	OrderType      OrderType           `json:"order_type"`
	PaymentMethod  PaymentMethod       `json:"payment_method"`
	CashReceived   int64               `json:"cash_received"`
	Items          []CheckoutItemInput `json:"items"`
}

type TransactionDetail struct {
	Transaction
	Items []TransactionItem `json:"items"`
}
