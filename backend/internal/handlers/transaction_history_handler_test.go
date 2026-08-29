package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/repository"
)

func TestTransactionHistoryHandlerListUsesDefaults(t *testing.T) {
	service := &transactionHistoryHandlerService{
		page: models.TransactionPage{
			Data:       []models.TransactionListItem{},
			Pagination: models.TransactionPageMetadata{Limit: 20},
		},
	}
	handler := NewTransactionHistoryHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/transactions", nil)
	response := httptest.NewRecorder()

	handler.List(response, request)

	assertStatus(t, response, http.StatusOK)
	if service.pagination.Limit != 20 || service.pagination.Offset != 0 {
		t.Fatalf("unexpected default pagination: %+v", service.pagination)
	}
}

func TestTransactionHistoryHandlerListParsesPagination(t *testing.T) {
	service := &transactionHistoryHandlerService{page: models.TransactionPage{Data: []models.TransactionListItem{}}}
	handler := NewTransactionHistoryHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/transactions?limit=25&offset=50", nil)
	response := httptest.NewRecorder()

	handler.List(response, request)

	assertStatus(t, response, http.StatusOK)
	if service.pagination.Limit != 25 || service.pagination.Offset != 50 {
		t.Fatalf("unexpected parsed pagination: %+v", service.pagination)
	}
}

func TestTransactionHistoryHandlerListParsesDateRange(t *testing.T) {
	service := &transactionHistoryHandlerService{page: models.TransactionPage{Data: []models.TransactionListItem{}}}
	handler := NewTransactionHistoryHandler(service)
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/admin/transactions?start_date=2026-08-01&end_date=2026-08-28",
		nil,
	)
	response := httptest.NewRecorder()

	handler.List(response, request)

	assertStatus(t, response, http.StatusOK)
	if service.pagination.StartDate == nil || service.pagination.EndDate == nil {
		t.Fatalf("date range was not forwarded: %+v", service.pagination)
	}
	if got := service.pagination.StartDate.Format(time.RFC3339Nano); got != "2026-08-01T00:00:00+07:00" {
		t.Fatalf("unexpected start_date boundary: %s", got)
	}
	if got := service.pagination.EndDate.Format(time.RFC3339Nano); got != "2026-08-28T23:59:59.999999+07:00" {
		t.Fatalf("unexpected end_date boundary: %s", got)
	}
}

func TestTransactionHistoryHandlerRejectsMalformedPagination(t *testing.T) {
	for _, target := range []string{
		"/api/v1/admin/transactions?limit=abc",
		"/api/v1/admin/transactions?offset=",
		"/api/v1/admin/transactions?limit=10&limit=20",
	} {
		t.Run(target, func(t *testing.T) {
			service := &transactionHistoryHandlerService{}
			handler := NewTransactionHistoryHandler(service)
			request := httptest.NewRequest(http.MethodGet, target, nil)
			response := httptest.NewRecorder()

			handler.List(response, request)

			assertStatus(t, response, http.StatusBadRequest)
			assertStructuredError(t, response)
			if service.listCalls != 0 {
				t.Fatalf("service was called for malformed pagination")
			}
		})
	}
}

func TestTransactionHistoryHandlerRejectsInvalidDateRange(t *testing.T) {
	for _, target := range []string{
		"/api/v1/admin/transactions?start_date=28-08-2026",
		"/api/v1/admin/transactions?end_date=2026-02-30",
		"/api/v1/admin/transactions?start_date=",
		"/api/v1/admin/transactions?start_date=2026-08-01&start_date=2026-08-02",
		"/api/v1/admin/transactions?start_date=2026-08-29&end_date=2026-08-28",
	} {
		t.Run(target, func(t *testing.T) {
			service := &transactionHistoryHandlerService{}
			handler := NewTransactionHistoryHandler(service)
			request := httptest.NewRequest(http.MethodGet, target, nil)
			response := httptest.NewRecorder()

			handler.List(response, request)

			assertStatus(t, response, http.StatusBadRequest)
			assertStructuredError(t, response)
			if service.listCalls != 0 {
				t.Fatal("service was called for invalid date range")
			}
		})
	}
}

func TestTransactionHistoryHandlerGetReturnsDetail(t *testing.T) {
	service := &transactionHistoryHandlerService{
		detail: models.TransactionDetail{
			Transaction: models.Transaction{ID: 9, TransactionNumber: "TRX-009"},
			Items:       []models.TransactionItem{},
		},
	}
	handler := NewTransactionHistoryHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/transactions/9", nil)
	request.SetPathValue("id", "9")
	response := httptest.NewRecorder()

	handler.Get(response, request)

	assertStatus(t, response, http.StatusOK)
	if service.detailID != 9 {
		t.Fatalf("expected detail id 9, got %d", service.detailID)
	}
}

func TestTransactionHistoryHandlerReturnsStructuredErrors(t *testing.T) {
	t.Run("list repository failure", func(t *testing.T) {
		handler := NewTransactionHistoryHandler(&transactionHistoryHandlerService{err: errors.New("database unavailable")})
		response := httptest.NewRecorder()
		handler.List(response, httptest.NewRequest(http.MethodGet, "/api/v1/admin/transactions", nil))
		assertStatus(t, response, http.StatusInternalServerError)
		assertStructuredError(t, response)
	})

	t.Run("detail not found", func(t *testing.T) {
		handler := NewTransactionHistoryHandler(&transactionHistoryHandlerService{err: repository.ErrTransactionNotFound})
		request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/transactions/999", nil)
		request.SetPathValue("id", "999")
		response := httptest.NewRecorder()
		handler.Get(response, request)
		assertStatus(t, response, http.StatusNotFound)
		assertStructuredError(t, response)
	})
}

type transactionHistoryHandlerService struct {
	page       models.TransactionPage
	detail     models.TransactionDetail
	err        error
	pagination models.TransactionPagination
	detailID   int64
	listCalls  int
}

func (s *transactionHistoryHandlerService) List(
	_ context.Context,
	pagination models.TransactionPagination,
) (models.TransactionPage, error) {
	s.listCalls++
	s.pagination = pagination
	return s.page, s.err
}

func (s *transactionHistoryHandlerService) FindByID(
	_ context.Context,
	id int64,
) (models.TransactionDetail, error) {
	s.detailID = id
	return s.detail, s.err
}
