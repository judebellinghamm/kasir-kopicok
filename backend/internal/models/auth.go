package models

import (
	"strings"
	"time"
)

type LoginRequest struct {
	Username string `json:"username"`
	// LoginIdentifier remains accepted until the existing frontend is moved
	// to the canonical username field.
	LoginIdentifier string `json:"login_identifier"`
	Password        string `json:"password"`
}

func (r LoginRequest) ResolveUsername() (string, bool) {
	username := strings.TrimSpace(r.Username)
	legacyIdentifier := strings.TrimSpace(r.LoginIdentifier)
	if username != "" && legacyIdentifier != "" && username != legacyIdentifier {
		return "", false
	}
	if username != "" {
		return username, true
	}
	return legacyIdentifier, legacyIdentifier != ""
}

type AuthUser struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Username        string     `json:"username"`
	LoginIdentifier string     `json:"login_identifier"`
	Role            UserRole   `json:"role"`
	Status          UserStatus `json:"status"`
}

type LoginResponse struct {
	Token     string    `json:"token"`
	TokenType string    `json:"token_type"`
	ExpiresAt time.Time `json:"expires_at"`
	User      AuthUser  `json:"user"`
}

func NewAuthUser(user User) AuthUser {
	username := user.EffectiveUsername()
	return AuthUser{
		ID:              user.ID,
		Name:            user.Name,
		Username:        username,
		LoginIdentifier: username,
		Role:            user.Role,
		Status:          user.Status,
	}
}
