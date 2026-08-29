package handlers

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/middleware"
	"kopicok/backend/internal/models"
	"kopicok/backend/internal/realtime"
)

const (
	paymentSocketWriteTimeout = 5 * time.Second
	paymentSocketPongTimeout  = 60 * time.Second
	paymentSocketPingInterval = 25 * time.Second
	paymentSocketMaxLifetime  = 15 * time.Minute
)

var paymentSocketUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	Subprotocols:    []string{middleware.WebSocketAuthProtocol},
	// Authentication uses an explicit JWT subprotocol rather than ambient
	// cookies, so cross-origin deployments remain protected by bearer auth.
	CheckOrigin: func(*http.Request) bool { return true },
}

func (h *PaymentHandler) PaymentStatusSocket(w http.ResponseWriter, r *http.Request) {
	if !websocket.IsWebSocketUpgrade(r) {
		httpjson.WriteError(w, http.StatusBadRequest, "permintaan upgrade WebSocket tidak valid")
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		httpjson.WriteError(w, http.StatusUnauthorized, "token autentikasi diperlukan")
		return
	}
	orderID := r.PathValue("order_id")
	if _, err := h.payments.GetPaymentStatus(r.Context(), orderID, user); err != nil {
		writeDomainError(w, err)
		return
	}

	// Subscribe before the second snapshot read. A webhook arriving between
	// authorization and upgrade is then either reflected in the snapshot or
	// queued in this subscription, so a fast settlement cannot be missed.
	subscription := h.events.Subscribe(orderID)
	defer subscription.Close()
	snapshot, err := h.payments.GetPaymentStatus(r.Context(), orderID, user)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	connection, err := paymentSocketUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer connection.Close()
	defer func() {
		_ = connection.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, "payment watch closed"),
			time.Now().Add(paymentSocketWriteTimeout),
		)
	}()

	initialEvent := realtime.PaymentEvent{
		Type:              realtime.PaymentEventTypeStatus,
		OrderID:           snapshot.OrderID,
		TransactionStatus: snapshot.TransactionStatus,
		PaymentStatus:     snapshot.PaymentStatus,
	}
	if err := writePaymentEvent(connection, initialEvent); err != nil || isTerminalPaymentStatus(initialEvent.PaymentStatus) {
		return
	}
	servePaymentSocket(r, connection, subscription.Events)
}

func servePaymentSocket(
	r *http.Request,
	connection *websocket.Conn,
	events <-chan realtime.PaymentEvent,
) {
	connection.SetReadLimit(1024)
	_ = connection.SetReadDeadline(time.Now().Add(paymentSocketPongTimeout))
	connection.SetPongHandler(func(string) error {
		return connection.SetReadDeadline(time.Now().Add(paymentSocketPongTimeout))
	})

	disconnected := make(chan struct{})
	go func() {
		defer close(disconnected)
		for {
			if _, _, err := connection.NextReader(); err != nil {
				return
			}
		}
	}()

	pingTicker := time.NewTicker(paymentSocketPingInterval)
	defer pingTicker.Stop()
	lifetime := time.NewTimer(paymentSocketMaxLifetime)
	defer lifetime.Stop()

	for {
		select {
		case event, ok := <-events:
			if !ok || writePaymentEvent(connection, event) != nil || isTerminalPaymentStatus(event.PaymentStatus) {
				return
			}
		case <-pingTicker.C:
			if err := connection.WriteControl(
				websocket.PingMessage,
				nil,
				time.Now().Add(paymentSocketWriteTimeout),
			); err != nil {
				return
			}
		case <-disconnected:
			return
		case <-lifetime.C:
			return
		case <-r.Context().Done():
			return
		}
	}
}

func writePaymentEvent(connection *websocket.Conn, event realtime.PaymentEvent) error {
	if err := connection.SetWriteDeadline(time.Now().Add(paymentSocketWriteTimeout)); err != nil {
		return err
	}
	return connection.WriteJSON(event)
}

func isTerminalPaymentStatus(status models.PaymentStatus) bool {
	return status == models.PaymentStatusPaid ||
		status == models.PaymentStatusFailed ||
		status == models.PaymentStatusExpired ||
		status == models.PaymentStatusCancelled ||
		status == models.PaymentStatusRefunded
}
