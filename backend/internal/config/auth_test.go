package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadAuthConfig(t *testing.T) {
	t.Run("requires a strong secret", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "short")
		t.Setenv("JWT_TTL", "")

		if _, err := LoadAuthConfig(); err == nil {
			t.Fatal("expected short JWT_SECRET to be rejected")
		}
	})

	t.Run("rejects the example placeholder", func(t *testing.T) {
		t.Setenv("JWT_SECRET", placeholderJWTSecret)
		t.Setenv("JWT_TTL", "")

		if _, err := LoadAuthConfig(); err == nil {
			t.Fatal("expected placeholder JWT_SECRET to be rejected")
		}
	})

	t.Run("uses the default ttl", func(t *testing.T) {
		t.Setenv("JWT_SECRET", strings.Repeat("a", 32))
		t.Setenv("JWT_TTL", "")

		configuration, err := LoadAuthConfig()
		if err != nil {
			t.Fatalf("load auth config: %v", err)
		}
		if configuration.JWTTTL != defaultJWTTTL {
			t.Fatalf("expected default ttl %s, got %s", defaultJWTTTL, configuration.JWTTTL)
		}
	})

	t.Run("parses a custom ttl", func(t *testing.T) {
		t.Setenv("JWT_SECRET", strings.Repeat("b", 32))
		t.Setenv("JWT_TTL", "2h")

		configuration, err := LoadAuthConfig()
		if err != nil {
			t.Fatalf("load auth config: %v", err)
		}
		if configuration.JWTTTL != 2*time.Hour {
			t.Fatalf("expected 2h ttl, got %s", configuration.JWTTTL)
		}
	})

	t.Run("rejects an invalid ttl", func(t *testing.T) {
		t.Setenv("JWT_SECRET", strings.Repeat("c", 32))
		t.Setenv("JWT_TTL", "tomorrow")

		if _, err := LoadAuthConfig(); err == nil {
			t.Fatal("expected invalid JWT_TTL to be rejected")
		}
	})
}
