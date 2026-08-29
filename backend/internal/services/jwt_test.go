package services

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"kopicok/backend/internal/models"
)

func TestJWTManagerGenerateAndParse(t *testing.T) {
	t.Parallel()

	manager, err := NewJWTManager(strings.Repeat("a", 32), time.Hour)
	if err != nil {
		t.Fatalf("create JWT manager: %v", err)
	}

	rawToken, expiresAt, err := manager.Generate(models.User{ID: 42, Role: models.UserRoleAdmin})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	if rawToken == "" || expiresAt.Before(time.Now()) {
		t.Fatal("expected a non-empty token with a future expiration")
	}

	claims, err := manager.Parse(rawToken)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if claims.Subject != "42" || claims.Role != models.UserRoleAdmin {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestJWTManagerRejectsInvalidTokens(t *testing.T) {
	t.Parallel()

	secret := strings.Repeat("b", 32)
	manager, err := NewJWTManager(secret, time.Hour)
	if err != nil {
		t.Fatalf("create JWT manager: %v", err)
	}

	tests := []struct {
		name  string
		token func(t *testing.T) string
	}{
		{
			name: "expired token",
			token: func(t *testing.T) string {
				return signTestToken(t, jwt.SigningMethodHS256, secret, TokenClaims{
					Role: models.UserRoleCashier,
					RegisteredClaims: jwt.RegisteredClaims{
						Issuer:    jwtIssuer,
						Subject:   "7",
						ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
					},
				})
			},
		},
		{
			name: "wrong signing algorithm",
			token: func(t *testing.T) string {
				return signTestToken(t, jwt.SigningMethodHS384, secret, TokenClaims{
					Role: models.UserRoleOwner,
					RegisteredClaims: jwt.RegisteredClaims{
						Issuer:    jwtIssuer,
						Subject:   "7",
						ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
					},
				})
			},
		},
		{
			name: "wrong signing secret",
			token: func(t *testing.T) string {
				return signTestToken(t, jwt.SigningMethodHS256, strings.Repeat("c", 32), TokenClaims{
					Role: models.UserRoleOwner,
					RegisteredClaims: jwt.RegisteredClaims{
						Issuer:    jwtIssuer,
						Subject:   "7",
						ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
					},
				})
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := manager.Parse(test.token(t)); err == nil {
				t.Fatal("expected token to be rejected")
			}
		})
	}
}

func signTestToken(t *testing.T, method jwt.SigningMethod, secret string, claims TokenClaims) string {
	t.Helper()

	rawToken, err := jwt.NewWithClaims(method, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}

	return rawToken
}
