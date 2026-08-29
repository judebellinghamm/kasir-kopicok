package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"kopicok/backend/internal/models"
)

func TestAnalyticsHandlerReturnsSummary(t *testing.T) {
	productID := int64(17)
	expected := models.AnalyticsSummary{
		TotalRevenue:      275_000,
		TotalTransactions: 12,
		Periods: models.AnalyticsPeriods{
			Today:     models.AnalyticsPeriod{Revenue: 75_000, Transactions: 3},
			ThisWeek:  models.AnalyticsPeriod{Revenue: 175_000, Transactions: 8},
			ThisMonth: models.AnalyticsPeriod{Revenue: 275_000, Transactions: 12},
		},
		RevenueLast7Days: []models.DailyRevenue{
			{Date: "2026-08-26", Revenue: 125_000},
			{Date: "2026-08-27", Revenue: 150_000},
		},
		TopSellingProducts: []models.TopSellingProduct{{
			ProductID: &productID, ProductName: "Kopi Susu", QuantitySold: 9, Revenue: 162_000,
		}},
	}
	handler := NewAnalyticsHandler(&analyticsHandlerService{summary: expected})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/analytics", nil)
	response := httptest.NewRecorder()
	handler.Get(response, request)

	assertStatus(t, response, http.StatusOK)
	var actual models.AnalyticsSummary
	decodeResponse(t, response, &actual)
	if actual.TotalRevenue != expected.TotalRevenue || actual.TotalTransactions != expected.TotalTransactions {
		t.Fatalf("unexpected analytics totals: %+v", actual)
	}
	if len(actual.TopSellingProducts) != 1 || actual.TopSellingProducts[0].ProductName != "Kopi Susu" {
		t.Fatalf("unexpected top products: %+v", actual.TopSellingProducts)
	}
	if len(actual.RevenueLast7Days) != 2 || actual.RevenueLast7Days[1].Revenue != 150_000 {
		t.Fatalf("unexpected daily revenue: %+v", actual.RevenueLast7Days)
	}
}

func TestAnalyticsHandlerReturnsStructuredError(t *testing.T) {
	handler := NewAnalyticsHandler(&analyticsHandlerService{err: errors.New("database unavailable")})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/analytics", nil)
	response := httptest.NewRecorder()
	handler.Get(response, request)

	assertStatus(t, response, http.StatusInternalServerError)
	assertStructuredError(t, response)
}

type analyticsHandlerService struct {
	summary models.AnalyticsSummary
	err     error
}

func (s *analyticsHandlerService) GetSummary(_ context.Context) (models.AnalyticsSummary, error) {
	return s.summary, s.err
}
