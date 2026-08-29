package handlers

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/models"
)

const (
	defaultTransactionHistoryLimit  int64 = 20
	defaultTransactionHistoryOffset int64 = 0
	transactionDateLayout                 = "2006-01-02"
)

var transactionHistoryLocation = time.FixedZone("Asia/Jakarta", 7*60*60)

type TransactionHistoryService interface {
	List(ctx context.Context, pagination models.TransactionPagination) (models.TransactionPage, error)
	FindByID(ctx context.Context, id int64) (models.TransactionDetail, error)
}

type TransactionHistoryHandler struct {
	transactions TransactionHistoryService
}

func NewTransactionHistoryHandler(transactions TransactionHistoryService) *TransactionHistoryHandler {
	return &TransactionHistoryHandler{transactions: transactions}
}

func (h *TransactionHistoryHandler) List(w http.ResponseWriter, r *http.Request) {
	pagination, ok := transactionPagination(w, r)
	if !ok {
		return
	}

	page, err := h.transactions.List(r.Context(), pagination)
	if err != nil {
		log.Printf("transaction history list failed: %v", err)
		writeDomainError(w, err)
		return
	}

	httpjson.Write(w, http.StatusOK, page)
}

func (h *TransactionHistoryHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	detail, err := h.transactions.FindByID(r.Context(), id)
	if err != nil {
		log.Printf("transaction history detail failed id=%d: %v", id, err)
		writeDomainError(w, err)
		return
	}

	httpjson.Write(w, http.StatusOK, detail)
}

func transactionPagination(w http.ResponseWriter, r *http.Request) (models.TransactionPagination, bool) {
	query := r.URL.Query()
	limit, ok := paginationValue(w, query["limit"], "limit", defaultTransactionHistoryLimit)
	if !ok {
		return models.TransactionPagination{}, false
	}
	offset, ok := paginationValue(w, query["offset"], "offset", defaultTransactionHistoryOffset)
	if !ok {
		return models.TransactionPagination{}, false
	}
	startDate, ok := transactionDateValue(w, query["start_date"], "start_date")
	if !ok {
		return models.TransactionPagination{}, false
	}
	endDate, ok := transactionDateValue(w, query["end_date"], "end_date")
	if !ok {
		return models.TransactionPagination{}, false
	}
	if startDate != nil && endDate != nil && startDate.After(*endDate) {
		httpjson.WriteError(w, http.StatusBadRequest, "start_date tidak boleh setelah end_date")
		return models.TransactionPagination{}, false
	}
	if endDate != nil {
		// PostgreSQL timestamps have microsecond precision. Store the inclusive
		// end-of-day boundary so a BETWEEN clause includes the complete end date.
		inclusiveEnd := endDate.AddDate(0, 0, 1).Add(-time.Microsecond)
		endDate = &inclusiveEnd
	}

	return models.TransactionPagination{
		Limit:     limit,
		Offset:    offset,
		StartDate: startDate,
		EndDate:   endDate,
	}, true
}

func paginationValue(w http.ResponseWriter, values []string, name string, defaultValue int64) (int64, bool) {
	if len(values) == 0 {
		return defaultValue, true
	}
	if len(values) != 1 || values[0] == "" {
		httpjson.WriteError(w, http.StatusBadRequest, name+" harus berupa angka")
		return 0, false
	}
	value, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, name+" harus berupa angka")
		return 0, false
	}
	return value, true
}

func transactionDateValue(w http.ResponseWriter, values []string, name string) (*time.Time, bool) {
	if len(values) == 0 {
		return nil, true
	}
	if len(values) != 1 || values[0] == "" {
		httpjson.WriteError(w, http.StatusBadRequest, name+" harus berformat YYYY-MM-DD")
		return nil, false
	}
	value, err := time.ParseInLocation(transactionDateLayout, values[0], transactionHistoryLocation)
	if err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, name+" harus berformat YYYY-MM-DD")
		return nil, false
	}
	return &value, true
}
