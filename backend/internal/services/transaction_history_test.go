package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"kopicok/backend/internal/models"
)

func TestTransactionHistoryServiceList(t *testing.T) {
	startDate := time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2026, time.August, 31, 23, 59, 59, 0, time.UTC)
	repository := &transactionHistoryServiceRepository{
		items: []models.TransactionListItem{{ID: 2, OrderID: "TRX-002", TotalAmount: 45_000}},
		total: 12,
	}
	service := NewTransactionHistoryService(repository)

	page, err := service.List(context.Background(), models.TransactionPagination{
		Limit:     5,
		Offset:    5,
		StartDate: &startDate,
		EndDate:   &endDate,
	})
	if err != nil {
		t.Fatalf("list transaction history: %v", err)
	}
	if repository.pagination.Limit != 5 || repository.pagination.Offset != 5 {
		t.Fatalf("pagination was not forwarded: %+v", repository.pagination)
	}
	if repository.pagination.StartDate != &startDate || repository.pagination.EndDate != &endDate {
		t.Fatalf("date range was not forwarded: %+v", repository.pagination)
	}
	if len(page.Data) != 1 || page.Data[0].OrderID != "TRX-002" {
		t.Fatalf("unexpected transaction page: %+v", page)
	}
	if page.Pagination.Total != 12 || !page.Pagination.HasMore {
		t.Fatalf("unexpected pagination metadata: %+v", page.Pagination)
	}
}

func TestTransactionHistoryServicePaginationValidation(t *testing.T) {
	startDate := time.Date(2026, time.August, 2, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2026, time.August, 1, 23, 59, 59, 0, time.UTC)
	tests := []struct {
		name       string
		pagination models.TransactionPagination
	}{
		{name: "zero limit", pagination: models.TransactionPagination{Limit: 0}},
		{name: "limit too large", pagination: models.TransactionPagination{Limit: 101}},
		{name: "negative offset", pagination: models.TransactionPagination{Limit: 20, Offset: -1}},
		{name: "reversed date range", pagination: models.TransactionPagination{Limit: 20, StartDate: &startDate, EndDate: &endDate}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &transactionHistoryServiceRepository{}
			service := NewTransactionHistoryService(repository)
			_, err := service.List(context.Background(), test.pagination)
			var validationError *ValidationError
			if !errors.As(err, &validationError) {
				t.Fatalf("expected validation error, got %v", err)
			}
			if repository.listCalls != 0 {
				t.Fatalf("repository was called for invalid pagination")
			}
		})
	}
}

func TestTransactionHistoryServiceFindByID(t *testing.T) {
	repository := &transactionHistoryServiceRepository{
		detail: models.TransactionDetail{
			Transaction: models.Transaction{ID: 7, TransactionNumber: "TRX-007"},
			Items:       []models.TransactionItem{},
		},
	}
	service := NewTransactionHistoryService(repository)

	detail, err := service.FindByID(context.Background(), 7)
	if err != nil {
		t.Fatalf("find transaction history detail: %v", err)
	}
	if repository.detailID != 7 || detail.TransactionNumber != "TRX-007" {
		t.Fatalf("unexpected transaction detail: %+v", detail)
	}
}

type transactionHistoryServiceRepository struct {
	items      []models.TransactionListItem
	total      int64
	detail     models.TransactionDetail
	err        error
	pagination models.TransactionPagination
	detailID   int64
	listCalls  int
}

func (r *transactionHistoryServiceRepository) List(
	_ context.Context,
	pagination models.TransactionPagination,
) ([]models.TransactionListItem, int64, error) {
	r.listCalls++
	r.pagination = pagination
	return r.items, r.total, r.err
}

func (r *transactionHistoryServiceRepository) FindByID(
	_ context.Context,
	id int64,
) (models.TransactionDetail, error) {
	r.detailID = id
	return r.detail, r.err
}
