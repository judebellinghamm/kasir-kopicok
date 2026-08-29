package repository

import (
	"testing"
	"time"

	"kopicok/backend/internal/models"
)

func TestTransactionHistoryDateFilter(t *testing.T) {
	startDate := time.Date(2026, time.August, 1, 0, 0, 0, 0, time.FixedZone("Asia/Jakarta", 7*60*60))
	endDate := time.Date(2026, time.August, 31, 23, 59, 59, 999_999_000, startDate.Location())

	tests := []struct {
		name       string
		pagination models.TransactionPagination
		clause     string
		argCount   int
	}{
		{name: "without dates", pagination: models.TransactionPagination{}, clause: "", argCount: 0},
		{
			name:       "start date only",
			pagination: models.TransactionPagination{StartDate: &startDate},
			clause:     " WHERE created_at >= $1",
			argCount:   1,
		},
		{
			name:       "end date only",
			pagination: models.TransactionPagination{EndDate: &endDate},
			clause:     " WHERE created_at <= $1",
			argCount:   1,
		},
		{
			name:       "inclusive range",
			pagination: models.TransactionPagination{StartDate: &startDate, EndDate: &endDate},
			clause:     " WHERE created_at BETWEEN $1 AND $2",
			argCount:   2,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clause, arguments := transactionHistoryDateFilter(test.pagination)
			if clause != test.clause {
				t.Fatalf("clause = %q; want %q", clause, test.clause)
			}
			if len(arguments) != test.argCount {
				t.Fatalf("argument count = %d; want %d", len(arguments), test.argCount)
			}
		})
	}
}
