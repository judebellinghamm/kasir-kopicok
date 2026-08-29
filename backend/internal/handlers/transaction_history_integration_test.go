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

func TestPostgresTransactionHistoryIntegration(t *testing.T) {
	if os.Getenv("KOPICOK_RUN_DB_TESTS") != "1" {
		t.Skip("set KOPICOK_RUN_DB_TESTS=1 to run the PostgreSQL integration test")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load backend .env: %v", err)
	}

	db, router, _ := newMenuIntegrationRouter(t)
	suffix := time.Now().UTC().UnixNano()
	ownerIdentifier := fmt.Sprintf("history_owner_%d", suffix)
	cashierIdentifier := fmt.Sprintf("history_cashier_%d", suffix)
	keyPrefix := fmt.Sprintf("history-%d", suffix)
	const password = "temporary-history-integration-password"

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash integration password: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM transactions WHERE idempotency_key LIKE $1", keyPrefix+"%")
		_, _ = db.ExecContext(context.Background(),
			"DELETE FROM users WHERE login_identifier = $1 OR login_identifier = $2",
			ownerIdentifier,
			cashierIdentifier,
		)
	})

	owner := insertIntegrationUser(t, db, "History Owner", ownerIdentifier, string(passwordHash), models.UserRoleOwner)
	insertIntegrationUser(t, db, "History Cashier", cashierIdentifier, string(passwordHash), models.UserRoleCashier)
	ownerToken := loginIntegrationUser(t, router, ownerIdentifier, password).Token
	cashierToken := loginIntegrationUser(t, router, cashierIdentifier, password).Token

	baseline := fetchTransactionHistory(t, router, ownerToken, 1, 0)
	transactionIDs := make([]int64, 0, 3)
	for index := 1; index <= 3; index++ {
		orderID := fmt.Sprintf("HISTORY-%d-%d", suffix, index)
		transactionID := insertAnalyticsTransaction(
			t, db, fmt.Sprintf("%s-%d", keyPrefix, index), orderID, owner.ID,
			models.PaymentMethodCash, models.PaymentStatusPaid, int64(index)*15_000, "",
		)
		if _, err := db.ExecContext(context.Background(), `
			UPDATE transactions
			SET customer_name = $2,
				cashier_name_snapshot = $3,
				created_at = $4
			WHERE id = $1
		`, transactionID, fmt.Sprintf("Pelanggan %d", index), "History Owner", time.Date(2099, 1, 1, 0, 0, index, 0, time.UTC)); err != nil {
			t.Fatalf("set transaction history fixture: %v", err)
		}
		transactionIDs = append(transactionIDs, transactionID)
	}

	if _, err := db.ExecContext(context.Background(), `
		INSERT INTO transaction_items (
			transaction_id, product_id, product_name_snapshot, variant, quantity, unit_price, subtotal
		)
		VALUES ($1, NULL, 'Kopi Snapshot', 'ice', 2, 22500, 45000)
	`, transactionIDs[2]); err != nil {
		t.Fatalf("insert transaction history item: %v", err)
	}

	firstPage := fetchTransactionHistory(t, router, ownerToken, 2, 0)
	if firstPage.Pagination.Total != baseline.Pagination.Total+3 {
		t.Fatalf("expected total %d, got %d", baseline.Pagination.Total+3, firstPage.Pagination.Total)
	}
	if len(firstPage.Data) != 2 || firstPage.Data[0].ID != transactionIDs[2] || firstPage.Data[1].ID != transactionIDs[1] {
		t.Fatalf("unexpected first page order: %+v", firstPage.Data)
	}
	if firstPage.Data[0].OrderID == "" || firstPage.Data[0].CustomerName != "Pelanggan 3" ||
		firstPage.Data[0].CashierName != "History Owner" || firstPage.Data[0].TotalAmount != 45_000 ||
		firstPage.Data[0].OrderType != models.OrderTypeDineIn ||
		firstPage.Data[0].PaymentMethod != models.PaymentMethodCash {
		t.Fatalf("transaction projection is incomplete: %+v", firstPage.Data[0])
	}
	if !firstPage.Pagination.HasMore {
		t.Fatalf("expected first page to report more data")
	}

	secondPage := fetchTransactionHistory(t, router, ownerToken, 2, 2)
	if len(secondPage.Data) == 0 || secondPage.Data[0].ID != transactionIDs[0] {
		t.Fatalf("pagination offset did not advance: %+v", secondPage.Data)
	}

	filteredPage := fetchTransactionHistoryPath(
		t,
		router,
		ownerToken,
		"/api/v1/admin/transactions?limit=10&offset=0&start_date=2099-01-01&end_date=2099-01-01",
	)
	if filteredPage.Pagination.Total != 3 || len(filteredPage.Data) != 3 {
		t.Fatalf("expected three transactions in date range, got %+v", filteredPage)
	}
	if filteredPage.Data[0].ID != transactionIDs[2] || filteredPage.Data[2].ID != transactionIDs[0] {
		t.Fatalf("date-filtered transaction order is incorrect: %+v", filteredPage.Data)
	}
	emptyPage := fetchTransactionHistoryPath(
		t,
		router,
		ownerToken,
		"/api/v1/admin/transactions?limit=10&offset=0&start_date=2099-01-02&end_date=2099-01-02",
	)
	if emptyPage.Pagination.Total != 0 || len(emptyPage.Data) != 0 {
		t.Fatalf("expected no transactions outside fixture date, got %+v", emptyPage)
	}

	detailResponse := performRequest(
		router,
		http.MethodGet,
		fmt.Sprintf("/api/v1/admin/transactions/%d", transactionIDs[2]),
		nil,
		ownerToken,
	)
	assertStatus(t, detailResponse, http.StatusOK)
	var detail models.TransactionDetail
	decodeResponse(t, detailResponse, &detail)
	if detail.ID != transactionIDs[2] || detail.Total != 45_000 || len(detail.Items) != 1 {
		t.Fatalf("unexpected transaction detail: %+v", detail)
	}
	if detail.Items[0].ProductNameSnapshot != "Kopi Snapshot" ||
		detail.Items[0].Variant != models.OrderVariantIce || detail.Items[0].Subtotal != 45_000 {
		t.Fatalf("transaction snapshot item is incomplete: %+v", detail.Items[0])
	}

	forbidden := performRequest(router, http.MethodGet, "/api/v1/admin/transactions", nil, cashierToken)
	assertStatus(t, forbidden, http.StatusForbidden)
	invalid := performRequest(router, http.MethodGet, "/api/v1/admin/transactions?limit=101&offset=-1", nil, ownerToken)
	assertStatus(t, invalid, http.StatusBadRequest)
}

func fetchTransactionHistory(
	t *testing.T,
	router http.Handler,
	token string,
	limit int64,
	offset int64,
) models.TransactionPage {
	t.Helper()
	return fetchTransactionHistoryPath(
		t,
		router,
		token,
		fmt.Sprintf("/api/v1/admin/transactions?limit=%d&offset=%d", limit, offset),
	)
}

func fetchTransactionHistoryPath(
	t *testing.T,
	router http.Handler,
	token string,
	path string,
) models.TransactionPage {
	t.Helper()
	response := performRequest(
		router,
		http.MethodGet,
		path,
		nil,
		token,
	)
	assertStatus(t, response, http.StatusOK)
	var page models.TransactionPage
	decodeResponse(t, response, &page)
	return page
}
