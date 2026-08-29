package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"kopicok/backend/internal/middleware"
	"kopicok/backend/internal/models"
	"kopicok/backend/internal/realtime"
)

func TestPaymentStatusSocketAuthenticatesAndSendsInitialSnapshot(t *testing.T) {
	router, tokens, users := newTestRouter(t)
	server := httptest.NewServer(router)
	defer server.Close()

	token := generateTestToken(t, tokens, users.byID[2])
	dialer := websocket.Dialer{
		HandshakeTimeout: 3 * time.Second,
		Subprotocols:     []string{middleware.WebSocketAuthProtocol, token},
	}
	webSocketURL := "ws" + strings.TrimPrefix(server.URL, "http") +
		"/api/v1/ws/payments/TRX-TEST-123"
	connection, response, err := dialer.Dial(webSocketURL, nil)
	if err != nil {
		if response != nil {
			t.Fatalf("dial payment WebSocket status = %d: %v", response.StatusCode, err)
		}
		t.Fatalf("dial payment WebSocket: %v", err)
	}
	defer connection.Close()
	if connection.Subprotocol() != middleware.WebSocketAuthProtocol {
		t.Fatalf("negotiated subprotocol = %q", connection.Subprotocol())
	}

	_ = connection.SetReadDeadline(time.Now().Add(3 * time.Second))
	var event realtime.PaymentEvent
	if err := connection.ReadJSON(&event); err != nil {
		t.Fatalf("read initial payment event: %v", err)
	}
	if event.Type != realtime.PaymentEventTypeStatus ||
		event.OrderID != "TRX-TEST-123" ||
		event.TransactionStatus != "pending" ||
		event.PaymentStatus != models.PaymentStatusPending {
		t.Fatalf("initial payment event = %+v", event)
	}
}

func TestPaymentStatusSocketRejectsMissingToken(t *testing.T) {
	router, _, _ := newTestRouter(t)
	server := httptest.NewServer(router)
	defer server.Close()

	webSocketURL := "ws" + strings.TrimPrefix(server.URL, "http") +
		"/api/v1/ws/payments/TRX-TEST-123"
	connection, response, err := websocket.DefaultDialer.Dial(webSocketURL, nil)
	if connection != nil {
		_ = connection.Close()
	}
	if err == nil || response == nil || response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing-token dial response = %+v, error = %v; want 401", response, err)
	}
}
