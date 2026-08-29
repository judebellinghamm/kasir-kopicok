package models

import "time"

// TransactionListItem is the lightweight projection used by the owner
// transaction-history table. OrderID maps to the immutable internal
// transaction number, not to an optional payment-provider identifier.
type TransactionListItem struct {
	ID            int64         `json:"id"`
	OrderID       string        `json:"order_id"`
	TransactionAt time.Time     `json:"transaction_time"`
	CustomerName  string        `json:"customer_name"`
	OrderType     OrderType     `json:"order_type"`
	PaymentMethod PaymentMethod `json:"payment_method"`
	TotalAmount   int64         `json:"total_amount"`
	PaymentStatus PaymentStatus `json:"payment_status"`
	CashierName   string        `json:"cashier_name"`
}

type TransactionPagination struct {
	Limit     int64      `json:"limit"`
	Offset    int64      `json:"offset"`
	StartDate *time.Time `json:"-"`
	EndDate   *time.Time `json:"-"`
}

type TransactionPageMetadata struct {
	Limit   int64 `json:"limit"`
	Offset  int64 `json:"offset"`
	Total   int64 `json:"total"`
	HasMore bool  `json:"has_more"`
}

type TransactionPage struct {
	Data       []TransactionListItem   `json:"data"`
	Pagination TransactionPageMetadata `json:"pagination"`
}
