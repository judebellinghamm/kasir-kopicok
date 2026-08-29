package models

// CashierCreateInput deliberately has no role field: this endpoint may only
// create cashier accounts.
type CashierCreateInput struct {
	Name            string     `json:"name"`
	LoginIdentifier string     `json:"login_identifier"`
	Password        string     `json:"password"`
	Status          UserStatus `json:"status"`
}

// CashierUpdateInput keeps Password optional so profile/status changes do not
// rotate credentials unintentionally.
type CashierUpdateInput struct {
	Name            string     `json:"name"`
	LoginIdentifier string     `json:"login_identifier"`
	Password        string     `json:"password,omitempty"`
	Status          UserStatus `json:"status"`
}
