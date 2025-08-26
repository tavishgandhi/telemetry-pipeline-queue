package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/tavishgandhi/api_server/pkg/database"
	"github.com/tavishgandhi/api_server/pkg/models"
)

type GPUHandler struct {
	DB *database.Database
}

func NewGPUHandler(db *database.Database) *GPUHandler {
	return &GPUHandler{DB: db}
}

// ListAllGPUs godoc
// @Summary List all GPUs
// @Description Get all GPUs with their latest telemetry data, grouped by GPU ID
// @Tags gpus
// @Accept json
// @Produce json
// @Success 200 {array} models.GPU
// @Failure 500 {object} models.ErrorResponse
// @Router /gpus [get]
func (h *GPUHandler) ListAllGPUs(w http.ResponseWriter, r *http.Request) {
	gpus, err := h.DB.GetAllGPUs()
	if err != nil {
		h.sendError(w, "Failed to fetch GPUs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(gpus)
}

// GetGPUTelemetry godoc
// @Summary Get telemetry data for a specific GPU
// @Description Get telemetry data for a specific GPU with optional time filtering
// @Tags gpus
// @Accept json
// @Produce json
// @Param id path string true "GPU ID"
// @Param start_time query string false "Start time filter (RFC3339 format)"
// @Param end_time query string false "End time filter (RFC3339 format)"
// @Success 200 {array} models.Telemetry
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /gpus/{id}/telemetry [get]
func (h *GPUHandler) GetGPUTelemetry(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	gpuID := vars["id"]

	if gpuID == "" {
		h.sendError(w, "GPU ID is required", http.StatusBadRequest)
		return
	}

	// Parse query parameters for time filters
	var startTime, endTime *time.Time

	if startStr := r.URL.Query().Get("start_time"); startStr != "" {
		if t, err := time.Parse(time.RFC3339, startStr); err == nil {
			startTime = &t
		}
	}

	if endStr := r.URL.Query().Get("end_time"); endStr != "" {
		if t, err := time.Parse(time.RFC3339, endStr); err == nil {
			endTime = &t
		}
	}

	telemetry, err := h.DB.GetTelemetryByGPU(gpuID, startTime, endTime)
	if err != nil {
		h.sendError(w, "Failed to fetch telemetry data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(telemetry)
}

func (h *GPUHandler) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(models.ErrorResponse{Error: message})
}
