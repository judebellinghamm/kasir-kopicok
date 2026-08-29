package handlers

import (
	"context"
	"net/http"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/models"
)

type CashierService interface {
	List(ctx context.Context) ([]models.User, error)
	FindByID(ctx context.Context, id int64) (models.User, error)
	Create(ctx context.Context, input models.CashierCreateInput) (models.User, error)
	Update(ctx context.Context, id int64, input models.CashierUpdateInput) (models.User, error)
	Deactivate(ctx context.Context, id int64) error
}

type CashierHandler struct{ cashiers CashierService }

func NewCashierHandler(cashiers CashierService) *CashierHandler {
	return &CashierHandler{cashiers: cashiers}
}

func (h *CashierHandler) List(w http.ResponseWriter, r *http.Request) {
	cashiers, err := h.cashiers.List(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpjson.Write(w, http.StatusOK, cashiers)
}

func (h *CashierHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	cashier, err := h.cashiers.FindByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpjson.Write(w, http.StatusOK, cashier)
}

func (h *CashierHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input models.CashierCreateInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, "format akun kasir tidak valid")
		return
	}
	cashier, err := h.cashiers.Create(r.Context(), input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpjson.Write(w, http.StatusCreated, cashier)
}

func (h *CashierHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var input models.CashierUpdateInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, "format akun kasir tidak valid")
		return
	}
	cashier, err := h.cashiers.Update(r.Context(), id, input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpjson.Write(w, http.StatusOK, cashier)
}

func (h *CashierHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.cashiers.Deactivate(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
