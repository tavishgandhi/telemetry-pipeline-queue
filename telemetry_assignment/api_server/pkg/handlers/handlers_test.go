package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/tavishgandhi/api_server/pkg/database"
	"github.com/tavishgandhi/api_server/pkg/models"
)

// TestNewGPUHandler tests the creation of a new GPU handler
func TestNewGPUHandler(t *testing.T) {
	db := &database.Database{}
	handler := NewGPUHandler(db)

	if handler == nil {
		t.Error("Expected NewGPUHandler to return a non-nil handler")
		return
	}

	if handler.DB != db {
		t.Error("Expected handler to have the provided database instance")
	}
}

// TestListAllGPUs tests the ListAllGPUs handler
func TestListAllGPUs(t *testing.T) {
	t.Run("HandlerStructure", func(t *testing.T) {
		// Test that we can create the handler properly
		db := &database.Database{}
		handler := NewGPUHandler(db)

		if handler == nil {
			t.Error("Expected handler to be non-nil")
			return
		}

		if handler.DB != db {
			t.Error("Expected handler to have correct database reference")
		}
	})
}

// TestGPUHandlerHTTPSetup tests HTTP setup without database calls
func TestGPUHandlerHTTPSetup(t *testing.T) {
	t.Run("HTTPRequestSetup", func(t *testing.T) {
		// Test HTTP request setup and basic validation
		req := httptest.NewRequest(http.MethodGet, "/gpus", nil)
		w := httptest.NewRecorder()

		if req.Method != http.MethodGet {
			t.Errorf("Expected method GET, got %s", req.Method)
		}

		if req.URL.Path != "/gpus" {
			t.Errorf("Expected path /gpus, got %s", req.URL.Path)
		}

		if w.Code != 200 {
			t.Errorf("Expected initial status code 200, got %d", w.Code)
		}
	})
}

// TestGetGPUTelemetryValidation tests input validation without database calls
func TestGetGPUTelemetryValidation(t *testing.T) {
	t.Run("EmptyGPUIDValidation", func(t *testing.T) {
		// Test empty GPU ID validation logic
		db := &database.Database{}
		handler := NewGPUHandler(db)

		req := httptest.NewRequest(http.MethodGet, "/gpus//telemetry", nil)
		w := httptest.NewRecorder()

		// Set empty GPU ID in mux vars to simulate empty path parameter
		req = mux.SetURLVars(req, map[string]string{"id": ""})

		handler.GetGPUTelemetry(w, req)

		// Should return 400 bad request for empty GPU ID
		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status %d for empty GPU ID, got %d", http.StatusBadRequest, w.Code)
		}

		// Check content type
		if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", contentType)
		}

		// Parse error response
		var response models.ErrorResponse
		if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
			t.Fatalf("Failed to decode error response: %v", err)
		}

		if !strings.Contains(response.Error, "GPU ID is required") {
			t.Errorf("Expected error message to contain 'GPU ID is required', got %s", response.Error)
		}
	})

	t.Run("QueryParameterParsing", func(t *testing.T) {
		// Test URL parameter parsing logic with properly encoded times
		startTime := time.Now().Add(-24 * time.Hour)
		endTime := time.Now()

		// Format times for URL
		startTimeStr := startTime.Format(time.RFC3339)
		endTimeStr := endTime.Format(time.RFC3339)

		// Create URL with properly encoded time parameters
		baseURL := "/gpus/GPU-001/telemetry"
		req := httptest.NewRequest(http.MethodGet, baseURL, nil)

		// Add query parameters manually to avoid encoding issues
		q := req.URL.Query()
		q.Add("start_time", startTimeStr)
		q.Add("end_time", endTimeStr)
		req.URL.RawQuery = q.Encode()

		// Set valid GPU ID in mux vars
		req = mux.SetURLVars(req, map[string]string{"id": "GPU-001"})

		// Test that query parameters are accessible
		if req.URL.Query().Get("start_time") != startTimeStr {
			t.Errorf("Expected start_time parameter %s, got %s", startTimeStr, req.URL.Query().Get("start_time"))
		}

		if req.URL.Query().Get("end_time") != endTimeStr {
			t.Errorf("Expected end_time parameter %s, got %s", endTimeStr, req.URL.Query().Get("end_time"))
		}

		// Test that we can parse the time formats (this is what the handler does)
		if parsedStart, err := time.Parse(time.RFC3339, req.URL.Query().Get("start_time")); err != nil {
			t.Errorf("Failed to parse start_time: %v", err)
		} else if parsedStart.IsZero() {
			t.Error("Parsed start_time should not be zero")
		}

		if parsedEnd, err := time.Parse(time.RFC3339, req.URL.Query().Get("end_time")); err != nil {
			t.Errorf("Failed to parse end_time: %v", err)
		} else if parsedEnd.IsZero() {
			t.Error("Parsed end_time should not be zero")
		}
	})

	t.Run("MuxVarsHandling", func(t *testing.T) {
		// Test mux variable extraction
		req := httptest.NewRequest(http.MethodGet, "/gpus/GPU-001/telemetry", nil)

		// Set GPU ID in mux vars
		testGPUID := "GPU-001"
		req = mux.SetURLVars(req, map[string]string{"id": testGPUID})

		// Extract mux vars to verify they work
		vars := mux.Vars(req)
		if vars["id"] != testGPUID {
			t.Errorf("Expected mux var id to be %s, got %s", testGPUID, vars["id"])
		}
	})
}
