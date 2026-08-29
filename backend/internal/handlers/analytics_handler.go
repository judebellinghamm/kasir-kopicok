package handlers

import (
	"context"
	"log"
	"net/http"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/models"
)

type AnalyticsService interface {
	GetSummary(ctx context.Context) (models.AnalyticsSummary, error)
}

type AnalyticsHandler struct {
	analytics AnalyticsService
}

func NewAnalyticsHandler(analytics AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analytics: analytics}
}

func (h *AnalyticsHandler) Get(w http.ResponseWriter, r *http.Request) {
	summary, err := h.analytics.GetSummary(r.Context())
	if err != nil {
		log.Printf("analytics summary failed: %v", err)
		httpjson.WriteError(w, http.StatusInternalServerError, "analytics tidak dapat dimuat")
		return
	}

	httpjson.Write(w, http.StatusOK, summary)
}
