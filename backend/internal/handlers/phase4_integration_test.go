package handlers

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"kopicok/backend/internal/models"
)

func TestPostgresCashierAndCheckoutIntegration(t *testing.T) {
	if os.Getenv("KOPICOK_RUN_DB_TESTS") != "1" {
		t.Skip("set KOPICOK_RUN_DB_TESTS=1 to run the PostgreSQL integration test")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load backend .env: %v", err)
	}

	db, router, _ := newMenuIntegrationRouter(t)
	suffix := time.Now().UTC().UnixNano()
	ownerIdentifier := fmt.Sprintf("phase4_owner_%d", suffix)
	cashierIdentifier := fmt.Sprintf("phase4_cashier_%d", suffix)
	updatedCashierIdentifier := fmt.Sprintf("phase4_cashier_updated_%d", suffix)
	categoryName := fmt.Sprintf("Phase4 Category %d", suffix)
	productName := fmt.Sprintf("Phase4 Product %d", suffix)
	checkoutKey := fmt.Sprintf("phase4-checkout-%d", suffix)
	const ownerPassword = "phase4-owner-password"
	const cashierPassword = "phase4-cashier-password"
	const updatedCashierPassword = "phase4-cashier-password-updated"

	ownerHash, err := bcrypt.GenerateFromPassword([]byte(ownerPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash owner password: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM transactions WHERE idempotency_key LIKE $1", "phase4-%"+fmt.Sprint(suffix))
		_, _ = db.ExecContext(context.Background(), "DELETE FROM products WHERE name = $1", productName)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM categories WHERE name = $1", categoryName)
		_, _ = db.ExecContext(context.Background(), `
			DELETE FROM users
			WHERE login_identifier IN ($1, $2, $3)
		`, ownerIdentifier, cashierIdentifier, updatedCashierIdentifier)
	})

	insertIntegrationUser(t, db, "Phase 4 Owner", ownerIdentifier, string(ownerHash), models.UserRoleOwner)
	ownerToken := loginIntegrationUser(t, router, ownerIdentifier, ownerPassword).Token

	createCashier := performJSONRequest(router, http.MethodPost, "/api/v1/admin/cashiers", models.CashierCreateInput{
		Name:            "Phase 4 Cashier",
		LoginIdentifier: cashierIdentifier,
		Password:        cashierPassword,
	}, ownerToken)
	assertStatus(t, createCashier, http.StatusCreated)
	var cashier models.User
	decodeResponse(t, createCashier, &cashier)
	if cashier.ID <= 0 || cashier.Role != models.UserRoleCashier || cashier.Status != models.UserStatusActive {
		t.Fatalf("unexpected created cashier: %+v", cashier)
	}
	if cashier.PasswordHash != "" {
		t.Fatal("password hash leaked in cashier response")
	}

	duplicateCashier := performJSONRequest(router, http.MethodPost, "/api/v1/admin/cashiers", models.CashierCreateInput{
		Name:            "Duplicate",
		LoginIdentifier: cashierIdentifier,
		Password:        cashierPassword,
	}, ownerToken)
	assertStatus(t, duplicateCashier, http.StatusConflict)

	getCashier := performRequest(
		router, http.MethodGet, fmt.Sprintf("/api/v1/admin/cashiers/%d", cashier.ID), nil, ownerToken,
	)
	assertStatus(t, getCashier, http.StatusOK)

	updateCashier := performJSONRequest(
		router,
		http.MethodPut,
		fmt.Sprintf("/api/v1/admin/cashiers/%d", cashier.ID),
		models.CashierUpdateInput{
			Name:            "Phase 4 Cashier Updated",
			LoginIdentifier: updatedCashierIdentifier,
			Password:        updatedCashierPassword,
			Status:          models.UserStatusActive,
		},
		ownerToken,
	)
	assertStatus(t, updateCashier, http.StatusOK)
	oldLogin := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", models.LoginRequest{
		LoginIdentifier: cashierIdentifier,
		Password:        cashierPassword,
	}, "")
	assertStatus(t, oldLogin, http.StatusUnauthorized)
	cashierLogin := loginIntegrationUser(t, router, updatedCashierIdentifier, updatedCashierPassword)
	cashierToken := cashierLogin.Token

	cashierAdmin := performRequest(router, http.MethodGet, "/api/v1/admin/cashiers", nil, cashierToken)
	assertStatus(t, cashierAdmin, http.StatusForbidden)

	createCategory := performJSONRequest(router, http.MethodPost, "/api/v1/admin/categories", models.CategoryInput{
		Name: categoryName,
	}, ownerToken)
	assertStatus(t, createCategory, http.StatusCreated)
	var category models.Category
	decodeResponse(t, createCategory, &category)

	createProduct := performJSONRequest(router, http.MethodPost, "/api/v1/admin/products", models.ProductInput{
		CategoryID: category.ID,
		Name:       productName,
		Price:      15_000,
		Stock:      5,
	}, ownerToken)
	assertStatus(t, createProduct, http.StatusCreated)
	var product models.Product
	decodeResponse(t, createProduct, &product)

	checkoutInput := models.CheckoutInput{
		CustomerName:  "Budi",
		OrderType:     models.OrderTypeDineIn,
		PaymentMethod: models.PaymentMethodCash,
		CashReceived:  50_000,
		Items:         []models.CheckoutItemInput{{ProductID: product.ID, Variant: models.OrderVariantIce, Quantity: 2}},
	}
	responses := make(chan *httptest.ResponseRecorder, 2)
	var checkoutWait sync.WaitGroup
	for range 2 {
		checkoutWait.Add(1)
		go func() {
			defer checkoutWait.Done()
			responses <- performCheckoutRequest(router, checkoutInput, checkoutKey, cashierToken)
		}()
	}
	checkoutWait.Wait()
	close(responses)
	var checkout *httptest.ResponseRecorder
	createdCount, replayedCount := 0, 0
	for response := range responses {
		switch response.Code {
		case http.StatusCreated:
			createdCount++
			checkout = response
		case http.StatusOK:
			replayedCount++
			if response.Header().Get("Idempotent-Replayed") != "true" {
				t.Fatal("concurrent replay response was not marked")
			}
		default:
			t.Fatalf("concurrent checkout got %d: %s", response.Code, response.Body.String())
		}
	}
	if createdCount != 1 || replayedCount != 1 {
		t.Fatalf("concurrent checkout results: created=%d replayed=%d", createdCount, replayedCount)
	}
	var transaction models.TransactionDetail
	decodeResponse(t, checkout, &transaction)
	if transaction.Total != 30_000 || transaction.ChangeAmount != 20_000 {
		t.Fatalf("incorrect transaction total/change: %+v", transaction.Transaction)
	}
	if transaction.PaymentStatus != models.PaymentStatusPaid ||
		transaction.MidtransOrderID != nil || transaction.SnapTokenURL != nil {
		t.Fatalf("cash transaction has invalid payment gateway fields: %+v", transaction.Transaction)
	}
	if transaction.CashierID == nil || *transaction.CashierID != cashier.ID ||
		transaction.CashierNameSnapshot != "Phase 4 Cashier Updated" {
		t.Fatalf("cashier identity was not snapshotted from auth context: %+v", transaction.Transaction)
	}
	if len(transaction.Items) != 1 || transaction.Items[0].UnitPrice != 15_000 ||
		transaction.Items[0].Subtotal != 30_000 || transaction.Items[0].ProductNameSnapshot != productName ||
		transaction.Items[0].Variant != models.OrderVariantIce {
		t.Fatalf("incorrect transaction item snapshot: %+v", transaction.Items)
	}
	assertProductState(t, db, product.ID, 3, models.ProductAvailabilityAvailable)

	replay := performCheckoutRequest(router, checkoutInput, checkoutKey, cashierToken)
	assertStatus(t, replay, http.StatusOK)
	if replay.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("idempotent replay response was not marked")
	}
	var replayedTransaction models.TransactionDetail
	decodeResponse(t, replay, &replayedTransaction)
	if replayedTransaction.ID != transaction.ID {
		t.Fatalf("replay created another transaction: first=%d replay=%d", transaction.ID, replayedTransaction.ID)
	}
	assertProductState(t, db, product.ID, 3, models.ProductAvailabilityAvailable)

	changedRequest := checkoutInput
	changedRequest.Items = []models.CheckoutItemInput{{ProductID: product.ID, Variant: models.OrderVariantIce, Quantity: 1}}
	idempotencyConflict := performCheckoutRequest(router, changedRequest, checkoutKey, cashierToken)
	assertStatus(t, idempotencyConflict, http.StatusConflict)

	insufficientPayment := checkoutInput
	insufficientPayment.CashReceived = 10_000
	insufficientPaymentResponse := performCheckoutRequest(
		router, insufficientPayment, fmt.Sprintf("phase4-payment-%d", suffix), cashierToken,
	)
	assertStatus(t, insufficientPaymentResponse, http.StatusUnprocessableEntity)
	assertProductState(t, db, product.ID, 3, models.ProductAvailabilityAvailable)
	assertTransactionAbsent(t, db, fmt.Sprintf("phase4-payment-%d", suffix))

	insufficientStock := checkoutInput
	insufficientStock.Items = []models.CheckoutItemInput{
		{ProductID: product.ID, Variant: models.OrderVariantIce, Quantity: 2},
		{ProductID: product.ID, Variant: models.OrderVariantHot, Quantity: 2},
	}
	insufficientStockResponse := performCheckoutRequest(
		router, insufficientStock, fmt.Sprintf("phase4-stock-%d", suffix), cashierToken,
	)
	assertStatus(t, insufficientStockResponse, http.StatusConflict)
	assertProductState(t, db, product.ID, 3, models.ProductAvailabilityAvailable)
	assertTransactionAbsent(t, db, fmt.Sprintf("phase4-stock-%d", suffix))

	forgedPayload := []byte(fmt.Sprintf(`{
		"customer_name":"Budi","order_type":"dine_in","payment_method":"cash",
		"cash_received":50000,"total_amount":1,"items":[{"product_id":%d,"variant":"ice","quantity":1}]
	}`, product.ID))
	forgedResponse := performCheckoutBytes(
		router, forgedPayload, fmt.Sprintf("phase4-forged-%d", suffix), cashierToken,
	)
	assertStatus(t, forgedResponse, http.StatusBadRequest)
	assertProductState(t, db, product.ID, 3, models.ProductAvailabilityAvailable)

	finalCheckout := models.CheckoutInput{
		CustomerName:  "Sari",
		OrderType:     models.OrderTypeTakeaway,
		PaymentMethod: models.PaymentMethodQRIS,
		Items:         []models.CheckoutItemInput{{ProductID: product.ID, Variant: models.OrderVariantHot, Quantity: 3}},
	}
	finalResponse := performCheckoutRequest(
		router, finalCheckout, fmt.Sprintf("phase4-final-%d", suffix), cashierToken,
	)
	assertStatus(t, finalResponse, http.StatusCreated)
	var pendingTransaction models.TransactionDetail
	decodeResponse(t, finalResponse, &pendingTransaction)
	if pendingTransaction.PaymentStatus != models.PaymentStatusPending ||
		pendingTransaction.MidtransOrderID == nil || pendingTransaction.SnapTokenURL == nil ||
		*pendingTransaction.SnapTokenURL == "" {
		t.Fatalf("non-cash transaction has invalid Midtrans fields: %+v", pendingTransaction.Transaction)
	}
	assertProductState(t, db, product.ID, 0, models.ProductAvailabilitySoldOut)

	webhook := performJSONRequest(
		router,
		http.MethodPost,
		"/api/v1/payments/midtrans/webhook",
		map[string]any{
			"order_id":           *pendingTransaction.MidtransOrderID,
			"transaction_status": "forged-value-is-ignored",
			"gross_amount":       "1.00",
		},
		"",
	)
	assertStatus(t, webhook, http.StatusOK)
	var persistedPaymentStatus models.PaymentStatus
	if err := db.QueryRowContext(
		context.Background(),
		"SELECT payment_status FROM transactions WHERE id = $1",
		pendingTransaction.ID,
	).Scan(&persistedPaymentStatus); err != nil {
		t.Fatalf("read payment status after webhook: %v", err)
	}
	if persistedPaymentStatus != models.PaymentStatusPaid {
		t.Fatalf("payment status after verified webhook = %q, want paid", persistedPaymentStatus)
	}

	deactivateCashier := performRequest(
		router, http.MethodDelete, fmt.Sprintf("/api/v1/admin/cashiers/%d", cashier.ID), nil, ownerToken,
	)
	assertStatus(t, deactivateCashier, http.StatusNoContent)
	inactiveLogin := performJSONRequest(router, http.MethodPost, "/api/v1/auth/login", models.LoginRequest{
		LoginIdentifier: updatedCashierIdentifier,
		Password:        updatedCashierPassword,
	}, "")
	assertStatus(t, inactiveLogin, http.StatusUnauthorized)
}

func performCheckoutRequest(
	router http.Handler,
	input models.CheckoutInput,
	idempotencyKey string,
	token string,
) *httptest.ResponseRecorder {
	body, err := json.Marshal(input)
	if err != nil {
		panic(fmt.Sprintf("marshal checkout request: %v", err))
	}
	return performCheckoutBytes(router, body, idempotencyKey, token)
}

func performCheckoutBytes(
	router http.Handler,
	body []byte,
	idempotencyKey string,
	token string,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/pos/checkout", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Idempotency-Key", idempotencyKey)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func assertProductState(
	t *testing.T,
	db interface {
		QueryRowContext(context.Context, string, ...any) *sql.Row
	},
	productID int64,
	expectedStock int32,
	expectedAvailability models.ProductAvailability,
) {
	t.Helper()
	var stock int32
	var availability models.ProductAvailability
	if err := db.QueryRowContext(
		context.Background(),
		"SELECT stock, availability_status FROM products WHERE id = $1",
		productID,
	).Scan(&stock, &availability); err != nil {
		t.Fatalf("read product state: %v", err)
	}
	if stock != expectedStock || availability != expectedAvailability {
		t.Fatalf("product state = stock %d, status %s; want stock %d, status %s", stock, availability, expectedStock, expectedAvailability)
	}
}

func assertTransactionAbsent(
	t *testing.T,
	db interface {
		QueryRowContext(context.Context, string, ...any) *sql.Row
	},
	idempotencyKey string,
) {
	t.Helper()
	var count int
	if err := db.QueryRowContext(
		context.Background(),
		"SELECT COUNT(*) FROM transactions WHERE idempotency_key = $1",
		idempotencyKey,
	).Scan(&count); err != nil {
		t.Fatalf("count rolled-back transaction: %v", err)
	}
	if count != 0 {
		t.Fatalf("transaction with key %q should have rolled back", idempotencyKey)
	}
}
