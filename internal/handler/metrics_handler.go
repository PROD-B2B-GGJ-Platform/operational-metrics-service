package handler

import (
	"encoding/json"
	"net/http"

	"github.com/PROD-B2B-GGJ-Platform/operational-metrics-service/internal/service"
)

type MetricsHandler struct {
	service *service.OperationalMetricsService
}

func NewMetricsHandler(svc *service.OperationalMetricsService) *MetricsHandler {
	return &MetricsHandler{service: svc}
}

func (h *MetricsHandler) GetSystemMetrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.service.GetSystemMetrics(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (h *MetricsHandler) GetServiceMetrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.service.GetServiceMetrics(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

