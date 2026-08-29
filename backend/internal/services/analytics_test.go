package services

import (
	"context"
	"errors"
	"testing"

	"kopicok/backend/internal/models"
)

func TestAnalyticsServiceReturnsRepositoryProjection(t *testing.T) {
	expected := models.AnalyticsSummary{TotalRevenue: 99_000, TotalTransactions: 4}
	repository := &analyticsServiceRepository{summary: expected}
	service := NewAnalyticsService(repository)

	actual, err := service.GetSummary(context.Background())
	if err != nil {
		t.Fatalf("get summary: %v", err)
	}
	if actual.TotalRevenue != expected.TotalRevenue || actual.TotalTransactions != expected.TotalTransactions {
		t.Fatalf("unexpected analytics summary: %+v", actual)
	}
}

func TestAnalyticsServicePreservesRepositoryError(t *testing.T) {
	expectedErr := errors.New("query failed")
	service := NewAnalyticsService(&analyticsServiceRepository{err: expectedErr})

	_, err := service.GetSummary(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

type analyticsServiceRepository struct {
	summary models.AnalyticsSummary
	err     error
}

func (r *analyticsServiceRepository) GetSummary(_ context.Context) (models.AnalyticsSummary, error) {
	return r.summary, r.err
}
