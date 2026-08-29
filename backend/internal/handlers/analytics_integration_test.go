package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"kopicok/backend/internal/models"
)

func TestPostgresAnalyticsPaidTransactionsOnly(t *testing.T) {
	if os.Getenv("KOPICOK_RUN_DB_TESTS") != "1" {
		t.Skip("set KOPICOK_RUN_DB_TESTS=1 to run the PostgreSQL integration test")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load backend .env: %v", err)
	}

	db, router, _ := newMenuIntegrationRouter(t)
	suffix := time.Now().UTC().UnixNano()
	ownerIdentifier := fmt.Sprintf("analytics_owner_%d", suffix)
	cashierIdentifier := fmt.Sprintf("analytics_cashier_%d", suffix)
	categoryName := fmt.Sprintf("Analytics Category %d", suffix)
	productName := fmt.Sprintf("Analytics Product %d", suffix)
	keyPrefix := fmt.Sprintf("analytics-%d", suffix)
	const password = "temporary-analytics-integration-password"
	const paidQuantity int64 = 1_000_000
	const pendingQuantity int64 = 2_000_000
	const unitPrice int64 = 14
	const paidRevenue int64 = paidQuantity * unitPrice

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash integration password: %v", err)
	}
	var categoryID int64
	var productID int64
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM transactions WHERE idempotency_key LIKE $1", keyPrefix+"%")
		if productID > 0 {
			_, _ = db.ExecContext(context.Background(), "DELETE FROM products WHERE id = $1", productID)
		}
		if categoryID > 0 {
			_, _ = db.ExecContext(context.Background(), "DELETE FROM categories WHERE id = $1", categoryID)
		}
		_, _ = db.ExecContext(context.Background(),
			"DELETE FROM users WHERE login_identifier = $1 OR login_identifier = $2",
			ownerIdentifier,
			cashierIdentifier,
		)
	})

	owner := insertIntegrationUser(t, db, "Analytics Owner", ownerIdentifier, string(passwordHash), models.UserRoleOwner)
	insertIntegrationUser(t, db, "Analytics Cashier", cashierIdentifier, string(passwordHash), models.UserRoleCashier)

	if err := db.QueryRowContext(context.Background(),
		"INSERT INTO categories (name) VALUES ($1) RETURNING id",
		categoryName,
	).Scan(&categoryID); err != nil {
		t.Fatalf("insert analytics category: %v", err)
	}
	if err := db.QueryRowContext(context.Background(), `
		INSERT INTO products (category_id, name, price, stock, availability_status)
		VALUES ($1, $2, $3, 0, 'sold_out')
		RETURNING id
	`, categoryID, productName, unitPrice).Scan(&productID); err != nil {
		t.Fatalf("insert analytics product: %v", err)
	}

	ownerToken := loginIntegrationUser(t, router, ownerIdentifier, password).Token
	cashierToken := loginIntegrationUser(t, router, cashierIdentifier, password).Token
	baseline := fetchAnalytics(t, router, ownerToken)
	assertSevenConsecutiveRevenueDays(t, baseline.RevenueLast7Days)

	paidTransactionID := insertAnalyticsTransaction(
		t, db, keyPrefix+"-paid", "AN-PAID-"+fmt.Sprint(suffix), owner.ID,
		models.PaymentMethodCash, models.PaymentStatusPaid, paidRevenue, "",
	)
	insertAnalyticsItem(t, db, paidTransactionID, productID, productName, paidQuantity, unitPrice, models.OrderVariantIce)

	pendingRevenue := pendingQuantity * unitPrice
	pendingOrderID := "AN-PENDING-" + fmt.Sprint(suffix)
	pendingTransactionID := insertAnalyticsTransaction(
		t, db, keyPrefix+"-pending", pendingOrderID, owner.ID,
		models.PaymentMethodQRIS, models.PaymentStatusPending, pendingRevenue, pendingOrderID,
	)
	insertAnalyticsItem(t, db, pendingTransactionID, productID, productName, pendingQuantity, unitPrice, models.OrderVariantHot)

	actual := fetchAnalytics(t, router, ownerToken)
	if actual.TotalRevenue != baseline.TotalRevenue+paidRevenue {
		t.Fatalf("expected paid-only revenue %d, got %d", baseline.TotalRevenue+paidRevenue, actual.TotalRevenue)
	}
	if actual.TotalTransactions != baseline.TotalTransactions+1 {
		t.Fatalf("expected one paid transaction, got total delta %d", actual.TotalTransactions-baseline.TotalTransactions)
	}
	if actual.Periods.Today.Revenue != baseline.Periods.Today.Revenue+paidRevenue ||
		actual.Periods.Today.Transactions != baseline.Periods.Today.Transactions+1 {
		t.Fatalf("unexpected today period: baseline=%+v actual=%+v", baseline.Periods.Today, actual.Periods.Today)
	}
	assertSevenConsecutiveRevenueDays(t, actual.RevenueLast7Days)
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatalf("load Asia/Jakarta location: %v", err)
	}
	today := time.Now().In(jakarta).Format("2006-01-02")
	baselineToday := dailyRevenueForDate(t, baseline.RevenueLast7Days, today)
	actualToday := dailyRevenueForDate(t, actual.RevenueLast7Days, today)
	if actualToday != baselineToday+paidRevenue {
		t.Fatalf("expected paid-only daily revenue %d, got %d", baselineToday+paidRevenue, actualToday)
	}

	var matched *models.TopSellingProduct
	for index := range actual.TopSellingProducts {
		if actual.TopSellingProducts[index].ProductID != nil && *actual.TopSellingProducts[index].ProductID == productID {
			matched = &actual.TopSellingProducts[index]
			break
		}
	}
	if matched == nil {
		t.Fatalf("paid integration product was not returned in top sellers: %+v", actual.TopSellingProducts)
	}
	if matched.QuantitySold != paidQuantity || matched.Revenue != paidRevenue {
		t.Fatalf("pending sale leaked into top seller aggregate: %+v", *matched)
	}

	forbidden := performRequest(router, http.MethodGet, "/api/v1/admin/analytics", nil, cashierToken)
	assertStatus(t, forbidden, http.StatusForbidden)
}

func assertSevenConsecutiveRevenueDays(t *testing.T, days []models.DailyRevenue) {
	t.Helper()
	if len(days) != 7 {
		t.Fatalf("expected exactly 7 revenue days, got %d: %+v", len(days), days)
	}
	for index := 1; index < len(days); index++ {
		previous, err := time.Parse("2006-01-02", days[index-1].Date)
		if err != nil {
			t.Fatalf("parse revenue date %q: %v", days[index-1].Date, err)
		}
		current, err := time.Parse("2006-01-02", days[index].Date)
		if err != nil {
			t.Fatalf("parse revenue date %q: %v", days[index].Date, err)
		}
		if current.Sub(previous) != 24*time.Hour {
			t.Fatalf("revenue dates are not consecutive: %q then %q", days[index-1].Date, days[index].Date)
		}
	}
}

func dailyRevenueForDate(t *testing.T, days []models.DailyRevenue, date string) int64 {
	t.Helper()
	for _, day := range days {
		if day.Date == date {
			return day.Revenue
		}
	}
	t.Fatalf("revenue date %q not found in %+v", date, days)
	return 0
}

func insertAnalyticsTransaction(
	t *testing.T,
	db databaseExecutor,
	idempotencyKey string,
	transactionNumber string,
	cashierID int64,
	paymentMethod models.PaymentMethod,
	paymentStatus models.PaymentStatus,
	total int64,
	midtransOrderID string,
) int64 {
	t.Helper()

	var orderID any
	if midtransOrderID != "" {
		orderID = midtransOrderID
	}
	cashReceived := int64(0)
	if paymentMethod == models.PaymentMethodCash {
		cashReceived = total
	}

	var id int64
	err := db.QueryRowContext(context.Background(), `
		INSERT INTO transactions (
			idempotency_key, transaction_number, cashier_id, cashier_name_snapshot,
			customer_name, order_type, payment_method, payment_status, midtrans_order_id,
			total, cash_received, change_amount
		)
		VALUES ($1, $2, $3, 'Analytics Owner', 'Integration Customer', 'dine_in', $4, $5, $6, $7, $8, 0)
		RETURNING id
	`, idempotencyKey, transactionNumber, cashierID, paymentMethod, paymentStatus, orderID, total, cashReceived).Scan(&id)
	if err != nil {
		t.Fatalf("insert analytics transaction: %v", err)
	}
	return id
}

func insertAnalyticsItem(
	t *testing.T,
	db databaseExecutor,
	transactionID int64,
	productID int64,
	productName string,
	quantity int64,
	unitPrice int64,
	variant models.OrderVariant,
) {
	t.Helper()
	_, err := db.ExecContext(context.Background(), `
		INSERT INTO transaction_items (
			transaction_id, product_id, product_name_snapshot, variant, quantity, unit_price, subtotal
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, transactionID, productID, productName, variant, quantity, unitPrice, quantity*unitPrice)
	if err != nil {
		t.Fatalf("insert analytics item: %v", err)
	}
}

func fetchAnalytics(t *testing.T, router http.Handler, token string) models.AnalyticsSummary {
	t.Helper()
	response := performRequest(router, http.MethodGet, "/api/v1/admin/analytics", nil, token)
	assertStatus(t, response, http.StatusOK)
	var summary models.AnalyticsSummary
	decodeResponse(t, response, &summary)
	return summary
}

type databaseExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
