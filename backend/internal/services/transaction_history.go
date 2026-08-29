package services

import (
	"context"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/repository"
)

const maxTransactionHistoryLimit int64 = 100

type TransactionHistoryService struct {
	transactions repository.TransactionHistoryRepository
}

func NewTransactionHistoryService(transactions repository.TransactionHistoryRepository) *TransactionHistoryService {
	return &TransactionHistoryService{transactions: transactions}
}

func (s *TransactionHistoryService) List(
	ctx context.Context,
	pagination models.TransactionPagination,
) (models.TransactionPage, error) {
	if pagination.Limit <= 0 || pagination.Limit > maxTransactionHistoryLimit {
		return models.TransactionPage{}, &ValidationError{Message: "limit harus antara 1 dan 100"}
	}
	if pagination.Offset < 0 {
		return models.TransactionPage{}, &ValidationError{Message: "offset tidak boleh negatif"}
	}
	if pagination.StartDate != nil && pagination.EndDate != nil && pagination.StartDate.After(*pagination.EndDate) {
		return models.TransactionPage{}, &ValidationError{Message: "start_date tidak boleh setelah end_date"}
	}

	transactions, total, err := s.transactions.List(ctx, pagination)
	if err != nil {
		return models.TransactionPage{}, err
	}

	remaining := total - pagination.Offset
	hasMore := remaining > 0 && int64(len(transactions)) < remaining
	return models.TransactionPage{
		Data: transactions,
		Pagination: models.TransactionPageMetadata{
			Limit:   pagination.Limit,
			Offset:  pagination.Offset,
			Total:   total,
			HasMore: hasMore,
		},
	}, nil
}

func (s *TransactionHistoryService) FindByID(ctx context.Context, id int64) (models.TransactionDetail, error) {
	if id <= 0 {
		return models.TransactionDetail{}, &ValidationError{Message: "id harus berupa angka positif"}
	}
	return s.transactions.FindByID(ctx, id)
}
