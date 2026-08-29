package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

const (
	defaultJWTTTL        = 8 * time.Hour
	placeholderJWTSecret = "replace-with-at-least-32-random-characters"
)

type AuthConfig struct {
	JWTSecret string
	JWTTTL    time.Duration
}

func LoadAuthConfig() (AuthConfig, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == placeholderJWTSecret || len([]byte(secret)) < 32 {
		return AuthConfig{}, errors.New("JWT_SECRET must contain at least 32 bytes")
	}

	ttl := defaultJWTTTL
	if rawTTL := os.Getenv("JWT_TTL"); rawTTL != "" {
		parsedTTL, err := time.ParseDuration(rawTTL)
		if err != nil {
			return AuthConfig{}, fmt.Errorf("parse JWT_TTL: %w", err)
		}
		if parsedTTL <= 0 {
			return AuthConfig{}, errors.New("JWT_TTL must be greater than zero")
		}
		ttl = parsedTTL
	}

	return AuthConfig{JWTSecret: secret, JWTTTL: ttl}, nil
}
