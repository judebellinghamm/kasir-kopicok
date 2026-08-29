package main

import (
	"strings"
	"testing"
)

func TestLoadOwnerSeedConfigUsesLocalDevelopmentDefaults(t *testing.T) {
	t.Setenv("SEED_OWNER_NAME", "")
	t.Setenv("SEED_OWNER_LOGIN", "")
	t.Setenv("SEED_OWNER_PASSWORD", "")

	seedConfig, err := loadOwnerSeedConfig("postgres://postgres:secret@localhost:5432/kopicok_db")
	if err != nil {
		t.Fatalf("loadOwnerSeedConfig() error = %v", err)
	}
	if seedConfig.Name != defaultOwnerName ||
		seedConfig.LoginIdentifier != defaultOwnerIdentifier ||
		seedConfig.Password != defaultOwnerPassword {
		t.Fatalf("unexpected default seed config: %+v", seedConfig)
	}
}

func TestLoadOwnerSeedConfigRefusesDefaultPasswordForRemoteDatabase(t *testing.T) {
	t.Setenv("SEED_OWNER_PASSWORD", "")

	_, err := loadOwnerSeedConfig("postgres://postgres:secret@db.example.com:5432/kopicok_db")
	if err == nil || !strings.Contains(err.Error(), "non-local PostgreSQL host") {
		t.Fatalf("expected remote default-password refusal, got %v", err)
	}
}

func TestLoadOwnerSeedConfigAllowsCustomPasswordForRemoteDatabase(t *testing.T) {
	t.Setenv("SEED_OWNER_PASSWORD", "a-strong-custom-seed-password")

	seedConfig, err := loadOwnerSeedConfig("postgres://postgres:secret@db.example.com:5432/kopicok_db")
	if err != nil {
		t.Fatalf("loadOwnerSeedConfig() error = %v", err)
	}
	if seedConfig.Password != "a-strong-custom-seed-password" {
		t.Fatal("custom password was not preserved")
	}
}

func TestLoadOwnerSeedConfigValidatesDatabaseColumnLimits(t *testing.T) {
	t.Setenv("SEED_OWNER_LOGIN", strings.Repeat("a", 51))
	t.Setenv("SEED_OWNER_PASSWORD", "a-strong-custom-seed-password")

	if _, err := loadOwnerSeedConfig("postgres://postgres:secret@localhost:5432/kopicok_db"); err == nil {
		t.Fatal("expected an oversized login identifier to be rejected")
	}
}
