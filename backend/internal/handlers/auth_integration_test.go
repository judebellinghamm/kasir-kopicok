package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"kopicok/backend/internal/config"
	"kopicok/backend/internal/middleware"
	"kopicok/backend/internal/models"
	"kopicok/backend/internal/realtime"
	"kopicok/backend/internal/repository"
	"kopicok/backend/internal/services"
)

func TestPostgresLoginIntegration(t *testing.T) {
	if os.Getenv("KOPICOK_RUN_DB_TESTS") != "1" {
		t.Skip("set KOPICOK_RUN_DB_TESTS=1 to run the PostgreSQL integration test")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load backend .env: %v", err)
	}

	databaseURL, err := config.LoadDatabaseURL()
	if err != nil {
		t.Fatalf("load database URL: %v", err)
	}
	db, err := config.OpenDatabase(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		t.Fatalf("load auth config: %v", err)
	}
	tokens, err := services.NewJWTManager(authConfig.JWTSecret, authConfig.JWTTTL)
	if err != nil {
		t.Fatalf("create JWT manager: %v", err)
	}

	suffix := time.Now().UTC().UnixNano()
	ownerIdentifier := fmt.Sprintf("codex_owner_%d", suffix)
	cashierIdentifier := fmt.Sprintf("codex_cashier_%d", suffix)
	const password = "temporary-integration-password"
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash integration password: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(),
			"DELETE FROM users WHERE login_identifier = $1 OR login_identifier = $2",
			ownerIdentifier,
			cashierIdentifier,
		)
	})

	owner := insertIntegrationUser(t, db, "Codex Owner", ownerIdentifier, string(passwordHash), models.UserRoleOwner)
	cashier := insertIntegrationUser(t, db, "Codex Cashier", cashierIdentifier, string(passwordHash), models.UserRoleCashier)

	users := repository.NewPostgresUserRepository(db)
	categories := repository.NewPostgresCategoryRepository(db)
	products := repository.NewPostgresProductRepository(db)
	cashiers := repository.NewPostgresCashierRepository(db)
	transactions := repository.NewPostgresTransactionRepository(db)
	analytics := repository.NewPostgresAnalyticsRepository(db)
	authService := services.NewAuthService(users, tokens)
	router := NewRouter(RouterDependencies{
		AuthHandler:               NewAuthHandler(authService),
		AuthMiddleware:            middleware.NewAuthMiddleware(tokens, users),
		CategoryHandler:           NewCategoryHandler(services.NewCategoryService(categories)),
		ProductHandler:            NewProductHandler(services.NewProductService(products)),
		CashierHandler:            NewCashierHandler(services.NewCashierService(cashiers)),
		CheckoutHandler:           NewCheckoutHandler(services.NewCheckoutService(transactions, &testPaymentGateway{})),
		PaymentHandler:            NewPaymentHandler(services.NewPaymentService(transactions, &testPaymentGateway{}), realtime.NewPaymentHub()),
		AnalyticsHandler:          NewAnalyticsHandler(services.NewAnalyticsService(analytics)),
		TransactionHistoryHandler: NewTransactionHistoryHandler(services.NewTransactionHistoryService(transactions)),
	})

	ownerLogin := loginIntegrationUser(t, router, ownerIdentifier, password)
	if ownerLogin.User.ID != owner.ID || ownerLogin.User.Role != models.UserRoleOwner {
		t.Fatalf("unexpected owner login response: %+v", ownerLogin.User)
	}
	meResponse := performRequest(router, http.MethodGet, "/api/v1/auth/me", nil, ownerLogin.Token)
	if meResponse.Code != http.StatusOK {
		t.Fatalf("expected /auth/me status %d, got %d: %s", http.StatusOK, meResponse.Code, meResponse.Body.String())
	}

	ownerAdminResponse := performRequest(router, http.MethodGet, "/api/v1/admin/dashboard/summary", nil, ownerLogin.Token)
	if ownerAdminResponse.Code != http.StatusNotImplemented {
		t.Fatalf("expected owner to pass role middleware, got %d", ownerAdminResponse.Code)
	}

	cashierLogin := loginIntegrationUser(t, router, cashierIdentifier, password)
	if cashierLogin.User.ID != cashier.ID || cashierLogin.User.Role != models.UserRoleCashier {
		t.Fatalf("unexpected cashier login response: %+v", cashierLogin.User)
	}
	cashierAdminResponse := performRequest(router, http.MethodGet, "/api/v1/admin/dashboard/summary", nil, cashierLogin.Token)
	if cashierAdminResponse.Code != http.StatusForbidden {
		t.Fatalf("expected cashier admin status %d, got %d", http.StatusForbidden, cashierAdminResponse.Code)
	}
}

func insertIntegrationUser(
	t *testing.T,
	db *sql.DB,
	name string,
	loginIdentifier string,
	passwordHash string,
	role models.UserRole,
) models.User {
	t.Helper()

	const query = `
		INSERT INTO users (name, login_identifier, password_hash, role, status)
		VALUES ($1, $2, $3, $4, 'active')
		RETURNING id, created_at, updated_at
	`
	user := models.User{
		Name:            name,
		Username:        loginIdentifier,
		LoginIdentifier: loginIdentifier,
		PasswordHash:    passwordHash,
		Role:            role,
		Status:          models.UserStatusActive,
	}
	if err := db.QueryRowContext(context.Background(), query, name, loginIdentifier, passwordHash, role).Scan(
		&user.ID,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		t.Fatalf("insert integration user: %v", err)
	}

	return user
}

func loginIntegrationUser(t *testing.T, router http.Handler, loginIdentifier, password string) models.LoginResponse {
	t.Helper()

	body, err := json.Marshal(models.LoginRequest{Username: loginIdentifier, Password: password})
	if err != nil {
		t.Fatalf("marshal login request: %v", err)
	}
	response := performRequest(router, http.MethodPost, "/api/v1/auth/login", body, "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected login status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var login models.LoginResponse
	if err := json.NewDecoder(response.Body).Decode(&login); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if login.Token == "" {
		t.Fatal("expected a JWT token")
	}

	return login
}
