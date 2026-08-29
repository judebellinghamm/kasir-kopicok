package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/middleware"
	"kopicok/backend/internal/models"
	"kopicok/backend/internal/payments"
	"kopicok/backend/internal/realtime"
	"kopicok/backend/internal/repository"
	"kopicok/backend/internal/services"
)

func TestLoginAndCurrentUserFlow(t *testing.T) {
	router, _, _ := newTestRouter(t)
	loginBody := []byte(`{"username":"owner","password":"owner-secret"}`)
	loginResponse := performRequest(router, http.MethodPost, "/api/v1/auth/login", loginBody, "")
	if loginResponse.Code != http.StatusOK {
		t.Fatalf("expected login status %d, got %d: %s", http.StatusOK, loginResponse.Code, loginResponse.Body.String())
	}

	var login models.LoginResponse
	if err := json.NewDecoder(loginResponse.Body).Decode(&login); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if login.Token == "" || login.TokenType != "Bearer" || login.User.Role != models.UserRoleOwner {
		t.Fatalf("unexpected login response: %+v", login)
	}
	if login.User.Username != "owner" || login.User.LoginIdentifier != "owner" {
		t.Fatalf("expected canonical and legacy username fields, got %+v", login.User)
	}

	meResponse := performRequest(router, http.MethodGet, "/api/v1/auth/me", nil, login.Token)
	if meResponse.Code != http.StatusOK {
		t.Fatalf("expected me status %d, got %d: %s", http.StatusOK, meResponse.Code, meResponse.Body.String())
	}

	var currentUser models.AuthUser
	if err := json.NewDecoder(meResponse.Body).Decode(&currentUser); err != nil {
		t.Fatalf("decode current user response: %v", err)
	}
	if currentUser.ID != login.User.ID || currentUser.Role != models.UserRoleOwner {
		t.Fatalf("unexpected current user: %+v", currentUser)
	}
}

func TestLoginValidation(t *testing.T) {
	router, _, _ := newTestRouter(t)
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{name: "malformed json", body: `{`, status: http.StatusBadRequest},
		{name: "unknown field", body: `{"login_identifier":"owner","password":"owner-secret","extra":true}`, status: http.StatusBadRequest},
		{name: "missing password", body: `{"login_identifier":"owner"}`, status: http.StatusBadRequest},
		{name: "wrong credentials", body: `{"login_identifier":"owner","password":"wrong"}`, status: http.StatusUnauthorized},
		{name: "conflicting username aliases", body: `{"username":"owner","login_identifier":"cashier","password":"owner-secret"}`, status: http.StatusBadRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(router, http.MethodPost, "/api/v1/auth/login", []byte(test.body), "")
			if response.Code != test.status {
				t.Fatalf("expected status %d, got %d: %s", test.status, response.Code, response.Body.String())
			}
			assertStructuredError(t, response)
		})
	}
}

func TestRoleAuthorization(t *testing.T) {
	router, tokens, users := newTestRouter(t)
	ownerToken := generateTestToken(t, tokens, users.byID[1])
	cashierToken := generateTestToken(t, tokens, users.byID[2])
	adminToken := generateTestToken(t, tokens, users.byID[3])

	tests := []struct {
		name   string
		method string
		path   string
		token  string
		status int
	}{
		{name: "owner may reach admin route", method: http.MethodGet, path: "/api/v1/admin/dashboard/summary", token: ownerToken, status: http.StatusNotImplemented},
		{name: "admin may reach admin route", method: http.MethodGet, path: "/api/v1/admin/dashboard/summary", token: adminToken, status: http.StatusNotImplemented},
		{name: "cashier cannot reach admin route", method: http.MethodGet, path: "/api/v1/admin/dashboard/summary", token: cashierToken, status: http.StatusForbidden},
		{name: "owner may read analytics", method: http.MethodGet, path: "/api/v1/admin/analytics", token: ownerToken, status: http.StatusOK},
		{name: "admin may read analytics", method: http.MethodGet, path: "/api/v1/admin/analytics", token: adminToken, status: http.StatusOK},
		{name: "cashier cannot read analytics", method: http.MethodGet, path: "/api/v1/admin/analytics", token: cashierToken, status: http.StatusForbidden},
		{name: "anonymous cannot read analytics", method: http.MethodGet, path: "/api/v1/admin/analytics", status: http.StatusUnauthorized},
		{name: "owner may read transaction history", method: http.MethodGet, path: "/api/v1/admin/transactions", token: ownerToken, status: http.StatusOK},
		{name: "admin may read transaction history", method: http.MethodGet, path: "/api/v1/admin/transactions", token: adminToken, status: http.StatusOK},
		{name: "cashier cannot read transaction history", method: http.MethodGet, path: "/api/v1/admin/transactions", token: cashierToken, status: http.StatusForbidden},
		{name: "anonymous cannot read transaction history", method: http.MethodGet, path: "/api/v1/admin/transactions", status: http.StatusUnauthorized},
		{name: "owner may manage cashier users", method: http.MethodGet, path: "/api/v1/admin/users", token: ownerToken, status: http.StatusOK},
		{name: "admin may manage cashier users", method: http.MethodGet, path: "/api/v1/admin/users", token: adminToken, status: http.StatusOK},
		{name: "cashier cannot manage cashier users", method: http.MethodGet, path: "/api/v1/admin/users", token: cashierToken, status: http.StatusForbidden},
		{name: "anonymous cannot manage cashier users", method: http.MethodGet, path: "/api/v1/admin/users", status: http.StatusUnauthorized},
		{name: "cashier may reach checkout", method: http.MethodPost, path: "/api/v1/pos/checkout", token: cashierToken, status: http.StatusBadRequest},
		{name: "owner may reach checkout", method: http.MethodPost, path: "/api/v1/pos/checkout", token: ownerToken, status: http.StatusBadRequest},
		{name: "protected route rejects missing token", method: http.MethodPost, path: "/api/v1/pos/checkout", status: http.StatusUnauthorized},
		{name: "protected route rejects invalid token", method: http.MethodGet, path: "/api/v1/auth/me", token: "invalid", status: http.StatusUnauthorized},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(router, test.method, test.path, nil, test.token)
			if response.Code != test.status {
				t.Fatalf("expected status %d, got %d: %s", test.status, response.Code, response.Body.String())
			}
			if response.Code >= http.StatusBadRequest {
				assertStructuredError(t, response)
			}
		})
	}
}

func TestMenuRoleAuthorization(t *testing.T) {
	router, tokens, users := newTestRouter(t)
	ownerToken := generateTestToken(t, tokens, users.byID[1])
	cashierToken := generateTestToken(t, tokens, users.byID[2])
	adminToken := generateTestToken(t, tokens, users.byID[3])

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		token  string
		status int
	}{
		{name: "cashier may list categories", method: http.MethodGet, path: "/api/v1/categories", token: cashierToken, status: http.StatusOK},
		{name: "cashier may list products", method: http.MethodGet, path: "/api/v1/products", token: cashierToken, status: http.StatusOK},
		{name: "anonymous cannot list products", method: http.MethodGet, path: "/api/v1/products", status: http.StatusUnauthorized},
		{name: "owner may list admin products", method: http.MethodGet, path: "/api/v1/admin/products", token: ownerToken, status: http.StatusOK},
		{name: "admin may list admin products", method: http.MethodGet, path: "/api/v1/admin/products", token: adminToken, status: http.StatusOK},
		{name: "cashier cannot list admin products", method: http.MethodGet, path: "/api/v1/admin/products", token: cashierToken, status: http.StatusForbidden},
		{name: "anonymous cannot list admin products", method: http.MethodGet, path: "/api/v1/admin/products", status: http.StatusUnauthorized},
		{name: "cashier cannot create category", method: http.MethodPost, path: "/api/v1/admin/categories", body: `{"name":"Coffee"}`, token: cashierToken, status: http.StatusForbidden},
		{name: "owner may create category", method: http.MethodPost, path: "/api/v1/admin/categories", body: `{"name":"Coffee"}`, token: ownerToken, status: http.StatusCreated},
		{name: "cashier cannot create product", method: http.MethodPost, path: "/api/v1/products", body: `{"category_id":1,"name":"Latte","price":20000,"stock":10}`, token: cashierToken, status: http.StatusForbidden},
		{name: "cashier cannot update product", method: http.MethodPut, path: "/api/v1/products/1", body: `{"category_id":1,"name":"Latte","price":21000,"stock":10}`, token: cashierToken, status: http.StatusForbidden},
		{name: "cashier cannot delete product", method: http.MethodDelete, path: "/api/v1/products/1", token: cashierToken, status: http.StatusForbidden},
		{name: "anonymous cannot create product", method: http.MethodPost, path: "/api/v1/products", body: `{"category_id":1,"name":"Latte","price":20000,"stock":10}`, status: http.StatusUnauthorized},
		{name: "admin may create admin product", method: http.MethodPost, path: "/api/v1/admin/products", body: `{"category_id":1,"name":"Latte","price":20000,"stock":10}`, token: adminToken, status: http.StatusCreated},
		{name: "admin may update admin product", method: http.MethodPut, path: "/api/v1/admin/products/1", body: `{"category_id":1,"name":"Latte","price":21000,"stock":10}`, token: adminToken, status: http.StatusOK},
		{name: "admin may delete admin product", method: http.MethodDelete, path: "/api/v1/admin/products/1", token: adminToken, status: http.StatusNoContent},
		{name: "owner may create admin product", method: http.MethodPost, path: "/api/v1/admin/products", body: `{"category_id":1,"name":"Latte","price":20000,"stock":10}`, token: ownerToken, status: http.StatusCreated},
		{name: "owner may update admin product", method: http.MethodPut, path: "/api/v1/admin/products/1", body: `{"category_id":1,"name":"Latte","price":21000,"stock":10}`, token: ownerToken, status: http.StatusOK},
		{name: "owner may delete admin product", method: http.MethodDelete, path: "/api/v1/admin/products/1", token: ownerToken, status: http.StatusNoContent},
		{name: "canonical owner product route remains available", method: http.MethodPost, path: "/api/v1/products", body: `{"category_id":1,"name":"Latte","price":20000,"stock":10}`, token: ownerToken, status: http.StatusCreated},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(router, test.method, test.path, []byte(test.body), test.token)
			if response.Code != test.status {
				t.Fatalf("expected status %d, got %d: %s", test.status, response.Code, response.Body.String())
			}
		})
	}
}

func TestAuthenticationRejectsInactiveUserAndStaleRole(t *testing.T) {
	t.Run("inactive user", func(t *testing.T) {
		router, tokens, users := newTestRouter(t)
		cashier := users.byID[2]
		rawToken := generateTestToken(t, tokens, cashier)
		cashier.Status = models.UserStatusInactive
		users.byID[cashier.ID] = cashier

		response := performRequest(router, http.MethodGet, "/api/v1/auth/me", nil, rawToken)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, response.Code)
		}
		assertStructuredError(t, response)
	})

	t.Run("role changed after token issuance", func(t *testing.T) {
		router, tokens, users := newTestRouter(t)
		cashier := users.byID[2]
		rawToken := generateTestToken(t, tokens, cashier)
		cashier.Role = models.UserRoleOwner
		users.byID[cashier.ID] = cashier

		response := performRequest(router, http.MethodGet, "/api/v1/auth/me", nil, rawToken)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, response.Code)
		}
		assertStructuredError(t, response)
	})
}

func TestArchitectureRoutesAreRegistered(t *testing.T) {
	router, tokens, users := newTestRouter(t)
	ownerToken := generateTestToken(t, tokens, users.byID[1])
	cashierToken := generateTestToken(t, tokens, users.byID[2])

	routes := []struct {
		method string
		path   string
		token  string
		status int
	}{
		{method: http.MethodPost, path: "/api/v1/pos/checkout", token: cashierToken, status: http.StatusBadRequest},
		{method: http.MethodPost, path: "/api/v1/payments/midtrans/webhook", status: http.StatusBadRequest},
		{method: http.MethodGet, path: "/api/v1/ws/payments/TRX-TEST-123", token: cashierToken, status: http.StatusBadRequest},
		{method: http.MethodGet, path: "/api/v1/admin/dashboard/summary", token: ownerToken, status: http.StatusNotImplemented},
		{method: http.MethodGet, path: "/api/v1/admin/analytics", token: ownerToken, status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/admin/dashboard/best-sellers", token: ownerToken, status: http.StatusNotImplemented},
		{method: http.MethodGet, path: "/api/v1/admin/transactions", token: ownerToken, status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/admin/transactions/1", token: ownerToken, status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/admin/products", token: ownerToken, status: http.StatusOK},
		{method: http.MethodPost, path: "/api/v1/admin/products", token: ownerToken, status: http.StatusBadRequest},
		{method: http.MethodGet, path: "/api/v1/admin/products/1", token: ownerToken, status: http.StatusOK},
		{method: http.MethodPut, path: "/api/v1/admin/products/1", token: ownerToken, status: http.StatusBadRequest},
		{method: http.MethodDelete, path: "/api/v1/admin/products/1", token: ownerToken, status: http.StatusNoContent},
		{method: http.MethodGet, path: "/api/v1/admin/users", token: ownerToken, status: http.StatusOK},
		{method: http.MethodPost, path: "/api/v1/admin/users", token: ownerToken, status: http.StatusBadRequest},
		{method: http.MethodGet, path: "/api/v1/admin/users/1", token: ownerToken, status: http.StatusOK},
		{method: http.MethodPut, path: "/api/v1/admin/users/1", token: ownerToken, status: http.StatusBadRequest},
		{method: http.MethodDelete, path: "/api/v1/admin/users/1", token: ownerToken, status: http.StatusNoContent},
		{method: http.MethodGet, path: "/api/v1/admin/cashiers", token: ownerToken, status: http.StatusOK},
		{method: http.MethodPost, path: "/api/v1/admin/cashiers", token: ownerToken, status: http.StatusBadRequest},
		{method: http.MethodGet, path: "/api/v1/admin/cashiers/1", token: ownerToken, status: http.StatusOK},
		{method: http.MethodPut, path: "/api/v1/admin/cashiers/1", token: ownerToken, status: http.StatusBadRequest},
		{method: http.MethodDelete, path: "/api/v1/admin/cashiers/1", token: ownerToken, status: http.StatusNoContent},
	}

	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			response := performRequest(router, route.method, route.path, nil, route.token)
			if response.Code != route.status {
				t.Fatalf("expected status %d, got %d: %s", route.status, response.Code, response.Body.String())
			}
			if response.Code >= http.StatusBadRequest {
				assertStructuredError(t, response)
			}
		})
	}
}

func TestRouterErrorsAreStructuredJSON(t *testing.T) {
	router, _, _ := newTestRouter(t)
	for _, test := range []struct {
		name   string
		method string
		path   string
		status int
	}{
		{name: "method not allowed", method: http.MethodGet, path: "/api/v1/auth/login", status: http.StatusMethodNotAllowed},
		{name: "endpoint not found", method: http.MethodGet, path: "/unknown", status: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(router, test.method, test.path, nil, "")
			if response.Code != test.status {
				t.Fatalf("expected status %d, got %d", test.status, response.Code)
			}
			assertStructuredError(t, response)
		})
	}
}

type testUserRepository struct {
	byID    map[int64]models.User
	byLogin map[string]models.User
}

func (r *testUserRepository) FindByUsername(_ context.Context, username string) (models.User, error) {
	user, ok := r.byLogin[username]
	if !ok {
		return models.User{}, repository.ErrUserNotFound
	}
	return user, nil
}

func (r *testUserRepository) FindByID(_ context.Context, id int64) (models.User, error) {
	user, ok := r.byID[id]
	if !ok {
		return models.User{}, repository.ErrUserNotFound
	}
	return user, nil
}

func newTestRouter(t *testing.T) (http.Handler, *services.JWTManager, *testUserRepository) {
	t.Helper()

	owner := testUser(t, 1, "owner", "owner-secret", models.UserRoleOwner)
	cashier := testUser(t, 2, "cashier", "cashier-secret", models.UserRoleCashier)
	admin := testUser(t, 3, "admin", "admin-secret", models.UserRoleAdmin)
	users := &testUserRepository{
		byID:    map[int64]models.User{owner.ID: owner, cashier.ID: cashier, admin.ID: admin},
		byLogin: map[string]models.User{owner.EffectiveUsername(): owner, cashier.EffectiveUsername(): cashier, admin.EffectiveUsername(): admin},
	}
	tokens, err := services.NewJWTManager(strings.Repeat("e", 32), time.Hour)
	if err != nil {
		t.Fatalf("create JWT manager: %v", err)
	}
	authService := services.NewAuthService(users, tokens)
	authHandler := NewAuthHandler(authService)
	authMiddleware := middleware.NewAuthMiddleware(tokens, users)
	categoryHandler := NewCategoryHandler(&testCategoryService{})
	productHandler := NewProductHandler(&testProductService{})
	cashierHandler := NewCashierHandler(&testCashierService{})
	checkoutHandler := NewCheckoutHandler(&testCheckoutService{})
	paymentHandler := NewPaymentHandler(&testPaymentService{}, realtime.NewPaymentHub())
	analyticsHandler := NewAnalyticsHandler(&testAnalyticsService{})
	transactionHistoryHandler := NewTransactionHistoryHandler(&testTransactionHistoryService{})

	return NewRouter(RouterDependencies{
		AuthHandler:               authHandler,
		AuthMiddleware:            authMiddleware,
		CategoryHandler:           categoryHandler,
		ProductHandler:            productHandler,
		CashierHandler:            cashierHandler,
		CheckoutHandler:           checkoutHandler,
		PaymentHandler:            paymentHandler,
		AnalyticsHandler:          analyticsHandler,
		TransactionHistoryHandler: transactionHistoryHandler,
	}), tokens, users
}

type testTransactionHistoryService struct{}

func (s *testTransactionHistoryService) List(
	_ context.Context,
	pagination models.TransactionPagination,
) (models.TransactionPage, error) {
	return models.TransactionPage{
		Data: []models.TransactionListItem{},
		Pagination: models.TransactionPageMetadata{
			Limit:  pagination.Limit,
			Offset: pagination.Offset,
		},
	}, nil
}

func (s *testTransactionHistoryService) FindByID(
	_ context.Context,
	id int64,
) (models.TransactionDetail, error) {
	return models.TransactionDetail{
		Transaction: models.Transaction{ID: id, TransactionNumber: "TRX-TEST"},
		Items:       []models.TransactionItem{},
	}, nil
}

type testAnalyticsService struct{}

func (s *testAnalyticsService) GetSummary(_ context.Context) (models.AnalyticsSummary, error) {
	return models.AnalyticsSummary{
		TotalRevenue:       125_000,
		TotalTransactions:  5,
		TopSellingProducts: []models.TopSellingProduct{},
	}, nil
}

type testCashierService struct{}

func (s *testCashierService) List(_ context.Context) ([]models.User, error) {
	return []models.User{}, nil
}

func (s *testCashierService) FindByID(_ context.Context, id int64) (models.User, error) {
	return models.User{ID: id, Role: models.UserRoleCashier}, nil
}

func (s *testCashierService) Create(_ context.Context, input models.CashierCreateInput) (models.User, error) {
	return models.User{ID: 3, Name: input.Name, LoginIdentifier: input.LoginIdentifier, Role: models.UserRoleCashier}, nil
}

func (s *testCashierService) Update(_ context.Context, id int64, input models.CashierUpdateInput) (models.User, error) {
	return models.User{ID: id, Name: input.Name, LoginIdentifier: input.LoginIdentifier, Role: models.UserRoleCashier}, nil
}

func (s *testCashierService) Deactivate(_ context.Context, _ int64) error { return nil }

type testCheckoutService struct{}

func (s *testCheckoutService) Create(
	_ context.Context,
	_ models.CheckoutInput,
	_ models.User,
) (services.CheckoutResult, error) {
	return services.CheckoutResult{Transaction: models.TransactionDetail{}}, nil
}

type testPaymentService struct{}

func (s *testPaymentService) HandleMidtransNotification(
	_ context.Context,
	_ string,
) (services.MidtransNotificationResult, error) {
	return services.MidtransNotificationResult{
		PaymentStatus:     models.PaymentStatusPaid,
		TransactionStatus: "settlement",
	}, nil
}

func (s *testPaymentService) GetPaymentStatus(
	_ context.Context,
	orderID string,
	_ models.User,
) (services.PaymentStatusSnapshot, error) {
	return services.PaymentStatusSnapshot{
		OrderID:           orderID,
		TransactionStatus: "pending",
		PaymentStatus:     models.PaymentStatusPending,
	}, nil
}

type testPaymentGateway struct {
	status payments.VerifiedStatus
}

func (g *testPaymentGateway) CreateSnap(
	_ context.Context,
	transaction models.TransactionDetail,
) (payments.SnapResult, error) {
	return payments.SnapResult{RedirectURL: "https://app.sandbox.midtrans.com/snap/" + transaction.TransactionNumber}, nil
}

func (g *testPaymentGateway) CheckStatus(
	_ context.Context,
	orderID string,
) (payments.VerifiedStatus, error) {
	status := g.status
	if status.OrderID == "" {
		status = payments.VerifiedStatus{
			OrderID:           orderID,
			GrossAmount:       45_000,
			TransactionStatus: "settlement",
		}
	}
	return status, nil
}

type testCategoryService struct{}

func (s *testCategoryService) List(_ context.Context) ([]models.Category, error) {
	return []models.Category{}, nil
}

func (s *testCategoryService) FindByID(_ context.Context, id int64) (models.Category, error) {
	return models.Category{ID: id, Name: "Coffee"}, nil
}

func (s *testCategoryService) Create(_ context.Context, input models.CategoryInput) (models.Category, error) {
	return models.Category{ID: 1, Name: input.Name}, nil
}

func (s *testCategoryService) Update(_ context.Context, id int64, input models.CategoryInput) (models.Category, error) {
	return models.Category{ID: id, Name: input.Name}, nil
}

func (s *testCategoryService) Delete(_ context.Context, _ int64) error {
	return nil
}

type testProductService struct{}

func (s *testProductService) List(_ context.Context) ([]models.Product, error) {
	return []models.Product{}, nil
}

func (s *testProductService) FindByID(_ context.Context, id int64) (models.Product, error) {
	return models.Product{ID: id, Name: "Latte"}, nil
}

func (s *testProductService) Create(_ context.Context, input models.ProductInput) (models.Product, error) {
	return models.Product{
		ID:                 1,
		CategoryID:         input.CategoryID,
		Name:               input.Name,
		Price:              input.Price,
		Stock:              input.Stock,
		AvailabilityStatus: models.ProductAvailabilityAvailable,
	}, nil
}

func (s *testProductService) Update(_ context.Context, id int64, input models.ProductInput) (models.Product, error) {
	return models.Product{
		ID:                 id,
		CategoryID:         input.CategoryID,
		Name:               input.Name,
		Price:              input.Price,
		Stock:              input.Stock,
		AvailabilityStatus: input.AvailabilityStatus,
	}, nil
}

func (s *testProductService) UpdateStatus(
	_ context.Context,
	id int64,
	status models.ProductAvailability,
) (models.Product, error) {
	return models.Product{ID: id, AvailabilityStatus: status}, nil
}

func (s *testProductService) Delete(_ context.Context, _ int64) error {
	return nil
}

func testUser(t *testing.T, id int64, identifier, password string, role models.UserRole) models.User {
	t.Helper()

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	return models.User{
		ID:              id,
		Name:            strings.ToUpper(identifier),
		Username:        identifier,
		LoginIdentifier: identifier,
		PasswordHash:    string(passwordHash),
		Role:            role,
		Status:          models.UserStatusActive,
	}
}

func generateTestToken(t *testing.T, tokens *services.JWTManager, user models.User) string {
	t.Helper()

	token, _, err := tokens.Generate(user)
	if err != nil {
		t.Fatalf("generate test token: %v", err)
	}
	return token
}

func performRequest(router http.Handler, method, path string, body []byte, token string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func assertStructuredError(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()

	if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Errorf("expected JSON content type, got %q", contentType)
	}

	var body httpjson.ErrorResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if !body.Error || body.Message == "" {
		t.Errorf("expected structured error response, got %+v", body)
	}
}
