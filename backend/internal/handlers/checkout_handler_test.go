package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckoutRejectsClientSuppliedFinancialFields(t *testing.T) {
	router, tokens, users := newTestRouter(t)
	token := generateTestToken(t, tokens, users.byID[2])
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/pos/checkout",
		bytes.NewBufferString(`{
			"customer_name":"Budi",
			"order_type":"dine_in",
			"payment_method":"cash",
			"cash_received":50000,
			"total_amount":1,
			"items":[{"product_id":1,"quantity":2}]
		}`),
	)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Idempotency-Key", "checkout-test-123")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("client-supplied total should be rejected; got %d: %s", response.Code, response.Body.String())
	}
	assertStructuredError(t, response)
}

func TestCashierCannotManageCashierAccounts(t *testing.T) {
	router, tokens, users := newTestRouter(t)
	token := generateTestToken(t, tokens, users.byID[2])
	response := performRequest(router, http.MethodGet, "/api/v1/admin/cashiers", nil, token)
	if response.Code != http.StatusForbidden {
		t.Fatalf("cashier management status = %d, want %d", response.Code, http.StatusForbidden)
	}
	assertStructuredError(t, response)
}
