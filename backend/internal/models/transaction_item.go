package models

type OrderVariant string

const (
	OrderVariantIce         OrderVariant = "ice"
	OrderVariantHot         OrderVariant = "hot"
	OrderVariantUnspecified OrderVariant = "unspecified"
)

// TransactionItem preserves product and price snapshots for historical sales.
type TransactionItem struct {
	ID                  int64        `json:"id"`
	TransactionID       int64        `json:"transaction_id"`
	ProductID           *int64       `json:"product_id"`
	ProductNameSnapshot string       `json:"product_name_snapshot"`
	Variant             OrderVariant `json:"variant"`
	Quantity            int32        `json:"quantity"`
	UnitPrice           int64        `json:"unit_price"`
	Subtotal            int64        `json:"subtotal"`
}
