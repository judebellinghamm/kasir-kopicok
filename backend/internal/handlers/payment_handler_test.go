package handlers

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/realtime"
)

func TestMidtransWebhookIsPublicAndAcceptsProviderFields(t *testing.T) {
	paths := []string{
		"/api/v1/payments/midtrans/webhook",
		"/api/v1/payments/midtrans/webhook/",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			router, _, _ := newTestRouter(t)
			request := httptest.NewRequest(
				http.MethodPost,
				path,
				bytes.NewBufferString(`{
			"order_id":"TRX-TEST-123",
			"transaction_status":"settlement",
			"gross_amount":"30000.00",
			"signature_key":"provider-field-is-not-trusted-directly"
		}`),
			)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("webhook status = %d: %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestMidtransWebhookAllowsOnlyPOSTOnBothPathForms(t *testing.T) {
	router, _, _ := newTestRouter(t)
	for _, path := range []string{
		"/api/v1/payments/midtrans/webhook",
		"/api/v1/payments/midtrans/webhook/",
	} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusMethodNotAllowed {
			t.Fatalf("GET %s status = %d; want 405", path, response.Code)
		}
		if allow := response.Header().Get("Allow"); allow != http.MethodPost {
			t.Fatalf("GET %s Allow = %q; want POST", path, allow)
		}
	}
}

func TestMidtransWebhookTrailingSlashAliasIsExact(t *testing.T) {
	router, _, _ := newTestRouter(t)
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/payments/midtrans/webhook/unexpected",
		bytes.NewBufferString(`{"order_id":"TRX-TEST-123"}`),
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("unexpected descendant path status = %d; want 404", response.Code)
	}
}

func TestMidtransWebhookRejectsMalformedBody(t *testing.T) {
	router, _, _ := newTestRouter(t)
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/payments/midtrans/webhook",
		bytes.NewBufferString(`{"order_id":`),
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("webhook status = %d: %s", response.Code, response.Body.String())
	}
	assertStructuredError(t, response)
}

func TestMidtransWebhookLogsVerifiedOrderAndTransactionStatus(t *testing.T) {
	var logs bytes.Buffer
	previousWriter := log.Writer()
	previousFlags := log.Flags()
	previousPrefix := log.Prefix()
	log.SetOutput(&logs)
	log.SetFlags(0)
	log.SetPrefix("")
	t.Cleanup(func() {
		log.SetOutput(previousWriter)
		log.SetFlags(previousFlags)
		log.SetPrefix(previousPrefix)
	})

	router, _, _ := newTestRouter(t)
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/payments/midtrans/webhook",
		bytes.NewBufferString(`{"order_id":"TRX-TEST-123","transaction_status":"pending"}`),
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("webhook status = %d: %s", response.Code, response.Body.String())
	}

	const expected = "[WEBHOOK] Order ID: TRX-TEST-123 status updated to: settlement"
	if !strings.Contains(logs.String(), expected) {
		t.Fatalf("webhook log = %q; want it to contain %q", logs.String(), expected)
	}
}

func TestMidtransWebhookBroadcastsVerifiedSettlement(t *testing.T) {
	hub := realtime.NewPaymentHub()
	subscription := hub.Subscribe("TRX-TEST-123")
	defer subscription.Close()
	handler := NewPaymentHandler(&testPaymentService{}, hub)
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/payments/midtrans/webhook",
		bytes.NewBufferString(`{"order_id":"TRX-TEST-123","transaction_status":"pending"}`),
	)
	response := httptest.NewRecorder()
	handler.MidtransWebhook(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("webhook status = %d: %s", response.Code, response.Body.String())
	}

	select {
	case event := <-subscription.Events:
		if event.OrderID != "TRX-TEST-123" ||
			event.TransactionStatus != "settlement" ||
			event.PaymentStatus != models.PaymentStatusPaid {
			t.Fatalf("broadcast event = %+v", event)
		}
	case <-time.After(time.Second):
		t.Fatal("verified settlement was not broadcast")
	}
}
