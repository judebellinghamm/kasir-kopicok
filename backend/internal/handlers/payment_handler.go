package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/models"
	"kopicok/backend/internal/realtime"
	"kopicok/backend/internal/services"
)

type PaymentService interface {
	HandleMidtransNotification(ctx context.Context, orderID string) (services.MidtransNotificationResult, error)
	GetPaymentStatus(ctx context.Context, orderID string, user models.User) (services.PaymentStatusSnapshot, error)
}

type PaymentHandler struct {
	payments PaymentService
	events   *realtime.PaymentHub
}

func NewPaymentHandler(payments PaymentService, events *realtime.PaymentHub) *PaymentHandler {
	if events == nil {
		events = realtime.NewPaymentHub()
	}
	return &PaymentHandler{payments: payments, events: events}
}

type midtransNotification struct {
	OrderID string `json:"order_id"`
}

func (h *PaymentHandler) MidtransWebhook(w http.ResponseWriter, r *http.Request) {
	var notification midtransNotification
	if err := decodeWebhookJSON(w, r, &notification); err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, "format webhook Midtrans tidak valid")
		return
	}
	result, err := h.payments.HandleMidtransNotification(r.Context(), notification.OrderID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	log.Printf(
		"[WEBHOOK] Order ID: %s status updated to: %s",
		notification.OrderID,
		result.TransactionStatus,
	)
	h.events.Publish(realtime.PaymentEvent{
		Type:              realtime.PaymentEventTypeStatus,
		OrderID:           notification.OrderID,
		TransactionStatus: result.TransactionStatus,
		PaymentStatus:     result.PaymentStatus,
	})
	httpjson.Write(w, http.StatusOK, struct {
		Received      bool                 `json:"received"`
		PaymentStatus models.PaymentStatus `json:"payment_status"`
	}{Received: true, PaymentStatus: result.PaymentStatus})
}

// Midtrans sends a richer payload than the one field required here. Unknown
// fields are intentionally accepted, while size and single-object limits stay
// enforced.
func decodeWebhookJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain exactly one JSON object")
	}
	return nil
}
