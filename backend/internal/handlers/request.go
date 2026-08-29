package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/money"
	"kopicok/backend/internal/repository"
	"kopicok/backend/internal/services"
)

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	// Database identifiers use PostgreSQL SERIAL (signed 32-bit integers).
	// Parse with the same bit size so oversized numeric input is rejected at
	// the HTTP boundary instead of reaching pgx and becoming a database error.
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id <= 0 {
		httpjson.WriteError(w, http.StatusBadRequest, "id harus berupa angka positif dalam rentang integer")
		return 0, false
	}

	return id, true
}

func writeDomainError(w http.ResponseWriter, err error) {
	var validationError *services.ValidationError
	switch {
	case errors.As(err, &validationError):
		httpjson.WriteError(w, http.StatusBadRequest, validationError.Message)
	case errors.Is(err, repository.ErrCategoryNotFound):
		httpjson.WriteError(w, http.StatusNotFound, "kategori tidak ditemukan")
	case errors.Is(err, repository.ErrProductNotFound):
		httpjson.WriteError(w, http.StatusNotFound, "produk tidak ditemukan")
	case errors.Is(err, repository.ErrCashierNotFound):
		httpjson.WriteError(w, http.StatusNotFound, "kasir tidak ditemukan")
	case errors.Is(err, repository.ErrLoginIdentifierInUse):
		httpjson.WriteError(w, http.StatusConflict, "login_identifier sudah digunakan")
	case errors.Is(err, repository.ErrCategoryInUse):
		httpjson.WriteError(w, http.StatusConflict, "kategori masih digunakan oleh produk")
	case errors.Is(err, repository.ErrProductUnavailable):
		httpjson.WriteError(w, http.StatusConflict, "produk sedang tidak tersedia")
	case errors.Is(err, repository.ErrInsufficientStock):
		httpjson.WriteError(w, http.StatusConflict, "stok produk tidak mencukupi")
	case errors.Is(err, repository.ErrInsufficientPayment):
		httpjson.WriteError(w, http.StatusUnprocessableEntity, "uang tunai yang diterima kurang dari total transaksi")
	case errors.Is(err, repository.ErrUnexpectedCash):
		httpjson.WriteError(w, http.StatusBadRequest, "cash_received harus 0 untuk pembayaran non-tunai")
	case errors.Is(err, repository.ErrIdempotencyConflict):
		httpjson.WriteError(w, http.StatusConflict, "Idempotency-Key sudah digunakan untuk transaksi berbeda")
	case errors.Is(err, repository.ErrTransactionNotFound):
		httpjson.WriteError(w, http.StatusNotFound, "transaksi tidak ditemukan")
	case errors.Is(err, services.ErrPaymentGatewayUnavailable):
		httpjson.WriteError(w, http.StatusBadGateway, "layanan Midtrans tidak tersedia; coba lagi dengan Idempotency-Key yang sama")
	case errors.Is(err, services.ErrPaymentWatchForbidden):
		httpjson.WriteError(w, http.StatusForbidden, "transaksi ini tidak dapat dipantau oleh akun kasir tersebut")
	case errors.Is(err, services.ErrMidtransOrderMismatch), errors.Is(err, services.ErrMidtransAmountMismatch):
		httpjson.WriteError(w, http.StatusConflict, "data pembayaran Midtrans tidak cocok dengan transaksi")
	case errors.Is(err, services.ErrUnsupportedPaymentState):
		httpjson.WriteError(w, http.StatusUnprocessableEntity, "status pembayaran Midtrans belum didukung")
	case errors.Is(err, money.ErrOverflow):
		httpjson.WriteError(w, http.StatusUnprocessableEntity, "nilai transaksi melampaui batas yang didukung")
	default:
		httpjson.WriteError(w, http.StatusInternalServerError, "permintaan gagal diproses")
	}
}
