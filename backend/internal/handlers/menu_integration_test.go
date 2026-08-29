package handlers

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	"kopicok/backend/internal/uploads"
)

func TestPostgresMenuCRUDIntegration(t *testing.T) {
	if os.Getenv("KOPICOK_RUN_DB_TESTS") != "1" {
		t.Skip("set KOPICOK_RUN_DB_TESTS=1 to run the PostgreSQL integration test")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load backend .env: %v", err)
	}

	db, router, imageStore := newMenuIntegrationRouter(t)
	suffix := time.Now().UTC().UnixNano()
	ownerIdentifier := fmt.Sprintf("menu_owner_%d", suffix)
	cashierIdentifier := fmt.Sprintf("menu_cashier_%d", suffix)
	categoryName := fmt.Sprintf("Integration Coffee %d", suffix)
	productName := fmt.Sprintf("Integration Latte %d", suffix)
	const password = "temporary-menu-integration-password"

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash integration password: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM products WHERE name = $1", productName)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM categories WHERE name LIKE $1", "Integration Coffee "+fmt.Sprint(suffix)+"%")
		_, _ = db.ExecContext(context.Background(),
			"DELETE FROM users WHERE login_identifier = $1 OR login_identifier = $2",
			ownerIdentifier,
			cashierIdentifier,
		)
	})

	insertIntegrationUser(t, db, "Menu Owner", ownerIdentifier, string(passwordHash), models.UserRoleOwner)
	insertIntegrationUser(t, db, "Menu Cashier", cashierIdentifier, string(passwordHash), models.UserRoleCashier)
	ownerToken := loginIntegrationUser(t, router, ownerIdentifier, password).Token
	cashierToken := loginIntegrationUser(t, router, cashierIdentifier, password).Token

	forbiddenCategory := performJSONRequest(
		router,
		http.MethodPost,
		"/api/v1/admin/categories",
		models.CategoryInput{Name: categoryName},
		cashierToken,
	)
	assertStatus(t, forbiddenCategory, http.StatusForbidden)

	createCategory := performJSONRequest(
		router,
		http.MethodPost,
		"/api/v1/admin/categories",
		models.CategoryInput{Name: categoryName},
		ownerToken,
	)
	assertStatus(t, createCategory, http.StatusCreated)
	var category models.Category
	decodeResponse(t, createCategory, &category)
	if category.ID <= 0 || category.Name != categoryName {
		t.Fatalf("unexpected created category: %+v", category)
	}

	listCategories := performRequest(router, http.MethodGet, "/api/v1/categories", nil, cashierToken)
	assertStatus(t, listCategories, http.StatusOK)
	var categories []models.Category
	decodeResponse(t, listCategories, &categories)
	if !containsCategory(categories, category.ID) {
		t.Fatalf("created category %d not found in list", category.ID)
	}

	updatedCategoryName := categoryName + " Updated"
	updateCategory := performJSONRequest(
		router,
		http.MethodPut,
		fmt.Sprintf("/api/v1/admin/categories/%d", category.ID),
		models.CategoryInput{Name: updatedCategoryName},
		ownerToken,
	)
	assertStatus(t, updateCategory, http.StatusOK)
	decodeResponse(t, updateCategory, &category)
	if category.Name != updatedCategoryName {
		t.Fatalf("expected updated category name, got %q", category.Name)
	}

	invalidPrice := performJSONRequest(
		router,
		http.MethodPost,
		"/api/v1/admin/products",
		models.ProductInput{CategoryID: category.ID, Name: productName, Price: 0, Stock: 5},
		ownerToken,
	)
	assertStatus(t, invalidPrice, http.StatusBadRequest)

	invalidStock := performJSONRequest(
		router,
		http.MethodPost,
		"/api/v1/admin/products",
		models.ProductInput{CategoryID: category.ID, Name: productName, Price: 22000, Stock: -1},
		ownerToken,
	)
	assertStatus(t, invalidStock, http.StatusBadRequest)

	missingCategory := performJSONRequest(
		router,
		http.MethodPost,
		"/api/v1/admin/products",
		models.ProductInput{CategoryID: 2147483647, Name: productName, Price: 22000, Stock: 5},
		ownerToken,
	)
	assertStatus(t, missingCategory, http.StatusNotFound)

	createProduct := performMultipartProductRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/admin/products",
		map[string]string{
			"category_id":         fmt.Sprint(category.ID),
			"name":                productName,
			"price":               "22000",
			"stock":               "15",
			"availability_status": "available",
		},
		integrationPNG(),
		ownerToken,
	)
	assertStatus(t, createProduct, http.StatusCreated)
	var product models.Product
	decodeResponse(t, createProduct, &product)
	if product.ID <= 0 || product.Price != 22000 || product.Stock != 15 || product.ImageURL == nil {
		t.Fatalf("unexpected created product: %+v", product)
	}
	uploadedImage := filepath.Join(imageStore.Root(), filepath.Base(*product.ImageURL))
	if _, err := os.Stat(uploadedImage); err != nil {
		t.Fatalf("uploaded product image not found: %v", err)
	}

	listProducts := performRequest(router, http.MethodGet, "/api/v1/products", nil, cashierToken)
	assertStatus(t, listProducts, http.StatusOK)
	var products []models.Product
	decodeResponse(t, listProducts, &products)
	if !containsProduct(products, product.ID) {
		t.Fatalf("created product %d not found in list", product.ID)
	}
	adminProductsResponse := performRequest(router, http.MethodGet, "/api/v1/admin/products", nil, ownerToken)
	assertStatus(t, adminProductsResponse, http.StatusOK)
	var adminProducts []models.Product
	decodeResponse(t, adminProductsResponse, &adminProducts)
	if !containsProduct(adminProducts, product.ID) {
		t.Fatalf("created product %d not found in admin list", product.ID)
	}
	forbiddenAdminList := performRequest(router, http.MethodGet, "/api/v1/admin/products", nil, cashierToken)
	assertStatus(t, forbiddenAdminList, http.StatusForbidden)

	forbiddenProductUpdate := performJSONRequest(
		router,
		http.MethodPut,
		fmt.Sprintf("/api/v1/admin/products/%d", product.ID),
		models.ProductInput{CategoryID: category.ID, Name: productName, Price: 25000, Stock: 9},
		cashierToken,
	)
	assertStatus(t, forbiddenProductUpdate, http.StatusForbidden)

	updateProduct := performMultipartProductRequest(
		t,
		router,
		http.MethodPut,
		fmt.Sprintf("/api/v1/admin/products/%d", product.ID),
		map[string]string{
			"category_id":         fmt.Sprint(category.ID),
			"name":                productName,
			"price":               "25000",
			"stock":               "9",
			"availability_status": "available",
		},
		integrationPNG(),
		ownerToken,
	)
	assertStatus(t, updateProduct, http.StatusOK)
	decodeResponse(t, updateProduct, &product)
	if product.Price != 25000 || product.Stock != 9 || product.ImageURL == nil {
		t.Fatalf("unexpected updated product: %+v", product)
	}
	replacementImage := filepath.Join(imageStore.Root(), filepath.Base(*product.ImageURL))
	if replacementImage == uploadedImage {
		t.Fatal("updated product should receive a new image URL")
	}
	if _, err := os.Stat(replacementImage); err != nil {
		t.Fatalf("replacement product image not found: %v", err)
	}
	if _, err := os.Stat(uploadedImage); !os.IsNotExist(err) {
		t.Fatalf("old product image still exists after replacement; stat error = %v", err)
	}
	uploadedImage = replacementImage

	updateStatus := performJSONRequest(
		router,
		http.MethodPatch,
		fmt.Sprintf("/api/v1/admin/products/%d/status", product.ID),
		models.ProductStatusInput{AvailabilityStatus: models.ProductAvailabilitySoldOut},
		ownerToken,
	)
	assertStatus(t, updateStatus, http.StatusOK)
	decodeResponse(t, updateStatus, &product)
	if product.AvailabilityStatus != models.ProductAvailabilitySoldOut {
		t.Fatalf("expected sold_out status, got %q", product.AvailabilityStatus)
	}

	categoryInUse := performRequest(
		router,
		http.MethodDelete,
		fmt.Sprintf("/api/v1/admin/categories/%d", category.ID),
		nil,
		ownerToken,
	)
	assertStatus(t, categoryInUse, http.StatusConflict)

	deleteProduct := performRequest(
		router,
		http.MethodDelete,
		fmt.Sprintf("/api/v1/admin/products/%d", product.ID),
		nil,
		ownerToken,
	)
	assertStatus(t, deleteProduct, http.StatusNoContent)
	if _, err := os.Stat(uploadedImage); !os.IsNotExist(err) {
		t.Fatalf("product image still exists after delete; stat error = %v", err)
	}

	missingProduct := performRequest(router, http.MethodGet, fmt.Sprintf("/api/v1/admin/products/%d", product.ID), nil, ownerToken)
	assertStatus(t, missingProduct, http.StatusNotFound)

	deleteCategory := performRequest(
		router,
		http.MethodDelete,
		fmt.Sprintf("/api/v1/admin/categories/%d", category.ID),
		nil,
		ownerToken,
	)
	assertStatus(t, deleteCategory, http.StatusNoContent)

	missingCategoryResponse := performRequest(router, http.MethodGet, fmt.Sprintf("/api/v1/categories/%d", category.ID), nil, cashierToken)
	assertStatus(t, missingCategoryResponse, http.StatusNotFound)
}

func newMenuIntegrationRouter(t *testing.T) (*sql.DB, http.Handler, *uploads.LocalImageStore) {
	t.Helper()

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
	users := repository.NewPostgresUserRepository(db)
	categories := repository.NewPostgresCategoryRepository(db)
	products := repository.NewPostgresProductRepository(db)
	cashiers := repository.NewPostgresCashierRepository(db)
	transactions := repository.NewPostgresTransactionRepository(db)
	analytics := repository.NewPostgresAnalyticsRepository(db)
	imageStore, err := uploads.NewLocalImageStore(t.TempDir())
	if err != nil {
		t.Fatalf("create integration image store: %v", err)
	}

	router := NewRouter(RouterDependencies{
		AuthHandler:               NewAuthHandler(services.NewAuthService(users, tokens)),
		AuthMiddleware:            middleware.NewAuthMiddleware(tokens, users),
		CategoryHandler:           NewCategoryHandler(services.NewCategoryService(categories)),
		ProductHandler:            NewProductHandler(services.NewProductService(products), imageStore),
		CashierHandler:            NewCashierHandler(services.NewCashierService(cashiers)),
		CheckoutHandler:           NewCheckoutHandler(services.NewCheckoutService(transactions, &testPaymentGateway{})),
		PaymentHandler:            NewPaymentHandler(services.NewPaymentService(transactions, &testPaymentGateway{}), realtime.NewPaymentHub()),
		AnalyticsHandler:          NewAnalyticsHandler(services.NewAnalyticsService(analytics)),
		TransactionHistoryHandler: NewTransactionHistoryHandler(services.NewTransactionHistoryService(transactions)),
	})

	return db, router, imageStore
}

func performMultipartProductRequest(
	t *testing.T,
	router http.Handler,
	method string,
	target string,
	fields map[string]string,
	image []byte,
	token string,
) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for field, value := range fields {
		if err := writer.WriteField(field, value); err != nil {
			t.Fatalf("write multipart field %s: %v", field, err)
		}
	}
	if image != nil {
		part, err := writer.CreateFormFile("image", "integration.png")
		if err != nil {
			t.Fatalf("create multipart image: %v", err)
		}
		if _, err := part.Write(image); err != nil {
			t.Fatalf("write multipart image: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	request := httptest.NewRequest(method, target, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func integrationPNG() []byte {
	return []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	}
}

func performJSONRequest(router http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	encodedBody, err := json.Marshal(body)
	if err != nil {
		panic(fmt.Sprintf("marshal test request: %v", err))
	}
	return performRequest(router, method, path, encodedBody, token)
}

func decodeResponse(t *testing.T, response *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}

func assertStatus(t *testing.T, response *httptest.ResponseRecorder, expected int) {
	t.Helper()
	if response.Code != expected {
		t.Fatalf("expected status %d, got %d: %s", expected, response.Code, response.Body.String())
	}
}

func containsCategory(categories []models.Category, id int64) bool {
	for _, category := range categories {
		if category.ID == id {
			return true
		}
	}
	return false
}

func containsProduct(products []models.Product, id int64) bool {
	for _, product := range products {
		if product.ID == id {
			return true
		}
	}
	return false
}
