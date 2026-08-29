package models

import "time"

type UserRole string

const (
	UserRoleAdmin UserRole = "admin"
	// UserRoleOwner is retained as a legacy privileged role while existing
	// Owner accounts and the frontend are migrated to Admin terminology.
	UserRoleOwner   UserRole = "owner"
	UserRoleCashier UserRole = "cashier"
)

func (r UserRole) IsPrivileged() bool {
	return r == UserRoleAdmin || r == UserRoleOwner
}

func (r UserRole) IsValid() bool {
	return r.IsPrivileged() || r == UserRoleCashier
}

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
)

// User represents an administrator, legacy owner, or cashier account.
type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	// LoginIdentifier is a backward-compatible alias for clients that still
	// use the original PRD field name. New clients should use Username.
	LoginIdentifier string     `json:"login_identifier"`
	PasswordHash    string     `json:"-"`
	Role            UserRole   `json:"role"`
	Status          UserStatus `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) EffectiveUsername() string {
	if u.Username != "" {
		return u.Username
	}
	return u.LoginIdentifier
}
