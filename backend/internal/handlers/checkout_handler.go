package handlers

import (
	"context"
	"net/http"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/middleware"
	"kopicok/backend/internal/models"
	"kopicok/backend/internal/services"
)

type CheckoutService interface {
	Create(ctx context.Context, input models.CheckoutInput, cashier models.User) (services.CheckoutResult, error)
}

type CheckoutHandler struct{ checkout CheckoutService }

func NewCheckoutHandler(checkout CheckoutService) *CheckoutHandler {
	return &CheckoutHandler{checkout: checkout}
}

func (h *CheckoutHandler) Create(w http.ResponseWriter, r *http.Request) {
	cashier, ok := middleware.UserFromContext(r.Context())
	if !ok {
		httpjson.WriteError(w, http.StatusUnauthorized, "token autentikasi diperlukan")
		return
	}
	var input models.CheckoutInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, "format transaksi tidak valid")
		return
	}
	input.IdempotencyKey = r.Header.Get("Idempotency-Key")
	result, err := h.checkout.Create(r.Context(), input, cashier)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if result.Replayed {
		w.Header().Set("Idempotent-Replayed", "true")
		httpjson.Write(w, http.StatusOK, result.Transaction)
		return
	}
	httpjson.Write(w, http.StatusCreated, result.Transaction)
}
