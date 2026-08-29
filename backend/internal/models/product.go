package models

import "time"

type ProductAvailability string

const (
	ProductAvailabilityAvailable ProductAvailability = "available"
	ProductAvailabilitySoldOut   ProductAvailability = "sold_out"
)

// Product represents a menu item. Price is stored in whole Rupiah.
type Product struct {
	ID                 int64               `json:"id"`
	CategoryID         int64               `json:"category_id"`
	Name               string              `json:"name"`
	Price              int64               `json:"price"`
	Stock              int32               `json:"stock"`
	AvailabilityStatus ProductAvailability `json:"availability_status"`
	ImageURL           *string             `json:"image_url,omitempty"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
}

type ProductInput struct {
	CategoryID         int64               `json:"category_id"`
	Name               string              `json:"name"`
	Price              int64               `json:"price"`
	Stock              int32               `json:"stock"`
	AvailabilityStatus ProductAvailability `json:"availability_status"`
	// ImageURL is assigned only by the trusted upload handler. Clients must
	// submit image bytes through multipart/form-data instead of choosing paths.
	ImageURL *string `json:"-"`
}

type ProductStatusInput struct {
	AvailabilityStatus ProductAvailability `json:"availability_status"`
}
