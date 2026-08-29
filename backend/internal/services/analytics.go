package services

import (
	"context"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/repository"
)

type AnalyticsService struct {
	analytics repository.AnalyticsRepository
}

func NewAnalyticsService(analytics repository.AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{analytics: analytics}
}

func (s *AnalyticsService) GetSummary(ctx context.Context) (models.AnalyticsSummary, error) {
	return s.analytics.GetSummary(ctx)
}
