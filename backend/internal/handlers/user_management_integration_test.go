package handlers

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"kopicok/backend/internal/models"
)

func TestPostgresCashierUserManagementIntegration(t *testing.T) {
	if os.Getenv("KOPICOK_RUN_DB_TESTS") != "1" {
		t.Skip("set KOPICOK_RUN_DB_TESTS=1 to run the PostgreSQL integration test")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load backend .env: %v", err)
	}

	db, router, _ := newMenuIntegrationRouter(t)
	suffix := time.Now().UTC().UnixNano()
	ownerIdentifier := fmt.Sprintf("users_owner_%d", suffix)
	adminIdentifier := fmt.Sprintf("users_admin_%d", suffix)
	cashierIdentifier := fmt.Sprintf("users_cashier_%d", suffix)
	updatedCashierIdentifier := fmt.Sprintf("users_cashier_updated_%d", suffix)
	const (
		privilegedPassword = "temporary-users-owner-password"
		cashierPassword    = "temporary-users-cashier-password"
		updatedPassword    = "temporary-users-updated-password"
	)

	privilegedHash, err := bcrypt.GenerateFromPassword([]byte(privilegedPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash privileged integration password: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), `
			DELETE FROM users
			WHERE login_identifier IN ($1, $2, $3, $4)
		`, ownerIdentifier, adminIdentifier, cashierIdentifier, updatedCashierIdentifier)
	})

	owner := insertIntegrationUser(t, db, "Users Owner", ownerIdentifier, string(privilegedHash), models.UserRoleOwner)
	insertIntegrationUser(t, db, "Users Admin", adminIdentifier, string(privilegedHash), models.UserRoleAdmin)
	ownerToken := loginIntegrationUser(t, router, ownerIdentifier, privilegedPassword).Token
	adminToken := loginIntegrationUser(t, router, adminIdentifier, privilegedPassword).Token

	createResponse := performJSONRequest(router, http.MethodPost, "/api/v1/admin/users", models.CashierCreateInput{
		Name:            "Kasir Integrasi",
		LoginIdentifier: cashierIdentifier,
		Password:        cashierPassword,
	}, ownerToken)
	assertStatus(t, createResponse, http.StatusCreated)
	var cashier models.User
	decodeResponse(t, createResponse, &cashier)
	if cashier.ID <= 0 || cashier.Role != models.UserRoleCashier || cashier.Status != models.UserStatusActive {
		t.Fatalf("unexpected created cashier: %+v", cashier)
	}
	if cashier.PasswordHash != "" {
		t.Fatal("password hash leaked in user management response")
	}

	var storedHash string
	if err := db.QueryRowContext(context.Background(), `
		SELECT password_hash FROM users WHERE id = $1
	`, cashier.ID).Scan(&storedHash); err != nil {
		t.Fatalf("read cashier password hash: %v", err)
	}
	if storedHash == cashierPassword || bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(cashierPassword)) != nil {
		t.Fatal("created cashier password was not persisted as a bcrypt hash")
	}

	listResponse := performRequest(router, http.MethodGet, "/api/v1/admin/users", nil, adminToken)
	assertStatus(t, listResponse, http.StatusOK)
	var users []models.User
	decodeResponse(t, listResponse, &users)
	if !containsManagedUser(users, cashier.ID) {
		t.Fatalf("created cashier %d not found in managed users", cashier.ID)
	}

	ownerLookup := performRequest(
		router, http.MethodGet, fmt.Sprintf("/api/v1/admin/users/%d", owner.ID), nil, ownerToken,
	)
	assertStatus(t, ownerLookup, http.StatusNotFound)

	cashierToken := loginIntegrationUser(t, router, cashierIdentifier, cashierPassword).Token
	forbiddenResponse := performRequest(router, http.MethodGet, "/api/v1/admin/users", nil, cashierToken)
	assertStatus(t, forbiddenResponse, http.StatusForbidden)

	updateResponse := performJSONRequest(
		router,
		http.MethodPut,
		fmt.Sprintf("/api/v1/admin/users/%d", cashier.ID),
		models.CashierUpdateInput{
			Name:            "Kasir Integrasi Diperbarui",
			LoginIdentifier: updatedCashierIdentifier,
			Password:        updatedPassword,
			Status:          models.UserStatusActive,
		},
		adminToken,
	)
	assertStatus(t, updateResponse, http.StatusOK)

	oldLogin := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", models.LoginRequest{
		Username: cashierIdentifier,
		Password: cashierPassword,
	}, "")
	assertStatus(t, oldLogin, http.StatusUnauthorized)
	loginIntegrationUser(t, router, updatedCashierIdentifier, updatedPassword)

	deleteResponse := performRequest(
		router, http.MethodDelete, fmt.Sprintf("/api/v1/admin/users/%d", cashier.ID), nil, ownerToken,
	)
	assertStatus(t, deleteResponse, http.StatusNoContent)

	var persistedStatus models.UserStatus
	var persistedCount int
	if err := db.QueryRowContext(context.Background(), `
		SELECT status, COUNT(*) OVER ()
		FROM users
		WHERE id = $1
	`, cashier.ID).Scan(&persistedStatus, &persistedCount); err != nil {
		t.Fatalf("read soft-deleted cashier: %v", err)
	}
	if persistedStatus != models.UserStatusInactive || persistedCount != 1 {
		t.Fatalf("soft-deleted cashier status/count = %q/%d, want inactive/1", persistedStatus, persistedCount)
	}

	inactiveLogin := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", models.LoginRequest{
		Username: updatedCashierIdentifier,
		Password: updatedPassword,
	}, "")
	assertStatus(t, inactiveLogin, http.StatusUnauthorized)
}

func containsManagedUser(users []models.User, id int64) bool {
	for _, user := range users {
		if user.ID == id {
			return true
		}
	}
	return false
}
