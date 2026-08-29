package main

import (
	"strings"
	"testing"

	"kopicok/backend/internal/models"
)

func TestLoadSeedAccountsUsesLocalDevelopmentDefaults(t *testing.T) {
	for _, key := range []string{
		"SEED_ADMIN_NAME",
		"SEED_ADMIN_USERNAME",
		"SEED_ADMIN_PASSWORD",
		"SEED_CASHIER_NAME",
		"SEED_CASHIER_USERNAME",
		"SEED_CASHIER_PASSWORD",
	} {
		t.Setenv(key, "")
	}

	accounts, err := loadSeedAccounts("postgres://postgres:secret@localhost:5432/kopicok_db")
	if err != nil {
		t.Fatalf("loadSeedAccounts() error = %v", err)
	}
	if len(accounts) != 2 {
		t.Fatalf("expected two seed accounts, got %d", len(accounts))
	}
	if accounts[0].Username != defaultAdminUsername || accounts[0].Role != models.UserRoleAdmin {
		t.Fatalf("unexpected admin config: %+v", accounts[0])
	}
	if accounts[1].Username != defaultCashierUsername || accounts[1].Role != models.UserRoleCashier {
		t.Fatalf("unexpected cashier config: %+v", accounts[1])
	}
}

func TestLoadSeedAccountsRefusesDefaultsForRemoteDatabase(t *testing.T) {
	t.Setenv("SEED_ADMIN_PASSWORD", "")
	t.Setenv("SEED_CASHIER_PASSWORD", "")

	_, err := loadSeedAccounts("postgres://postgres:secret@db.example.com:5432/kopicok_db")
	if err == nil || !strings.Contains(err.Error(), "non-local PostgreSQL host") {
		t.Fatalf("expected remote default-password refusal, got %v", err)
	}
}

func TestLoadSeedAccountsAllowsStrongRemotePasswords(t *testing.T) {
	t.Setenv("SEED_ADMIN_PASSWORD", "admin-password-yang-kuat")
	t.Setenv("SEED_CASHIER_PASSWORD", "cashier-password-yang-kuat")

	accounts, err := loadSeedAccounts("postgres://postgres:secret@db.example.com:5432/kopicok_db")
	if err != nil {
		t.Fatalf("loadSeedAccounts() error = %v", err)
	}
	if usesDefaultPassword(accounts) {
		t.Fatal("custom passwords must not be treated as defaults")
	}
}

func TestLoadSeedAccountsRequiresDistinctUsernames(t *testing.T) {
	t.Setenv("SEED_ADMIN_USERNAME", "operator")
	t.Setenv("SEED_CASHIER_USERNAME", "OPERATOR")

	_, err := loadSeedAccounts("postgres://postgres:secret@localhost:5432/kopicok_db")
	if err == nil || !strings.Contains(err.Error(), "must be different") {
		t.Fatalf("expected duplicate username rejection, got %v", err)
	}
}

func TestValidateSeedAccountHonorsDatabaseLimits(t *testing.T) {
	err := validateSeedAccount(accountSeedConfig{
		Name:     "Admin",
		Username: strings.Repeat("a", 51),
		Password: "password-yang-kuat",
		Role:     models.UserRoleAdmin,
	})
	if err == nil {
		t.Fatal("expected oversized username to be rejected")
	}
}
