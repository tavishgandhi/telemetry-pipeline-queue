package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tavishgandhi/mq/pkg/mq/broker"
)

func TestPublishHandler(t *testing.T) {
	// Create a test broker
	testBroker := broker.NewBroker(10, 2*time.Second, 1*time.Second, 5*time.Second, 3)

	// Create handler
	handler := PublishHandler(testBroker)

	tests := []struct {
		name           string
		method         string
		path           string
		payload        interface{}
		expectedStatus int
	}{
		{
			name:   "Valid publish request",
			method: "POST",
			path:   "/publish/test-topic",
			payload: map[string]interface{}{
				"timestamp":   "2024-01-01T10:00:00Z",
				"metric_name": "gpu_usage",
				"gpu_id":      "gpu-0",
				"device":      "nvidia",
				"uuid":        "550e8400-e29b-41d4-a716-446655440000",
				"model_name":  "RTX 4090",
				"hostname":    "gpu-server-01",
				"container":   "telemetry-collector",
				"pod":         "telemetry-pod-123",
				"namespace":   "monitoring",
				"value":       85.5,
				"labels_raw":  "instance=gpu-0,job=gpu-metrics",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid method",
			method:         "GET",
			path:           "/publish/test-topic",
			payload:        nil,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "Invalid JSON payload",
			method:         "POST",
			path:           "/publish/test-topic",
			payload:        "invalid-json",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body bytes.Buffer
			if tt.payload != nil {
				if str, ok := tt.payload.(string); ok {
					body.WriteString(str)
				} else {
					json.NewEncoder(&body).Encode(tt.payload)
				}
			}

			req := httptest.NewRequest(tt.method, tt.path, &body)
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}
		})
	}
}

func TestPublishHandlerErrorCases(t *testing.T) {
	// Create a test broker
	testBroker := broker.NewBroker(10, 2*time.Second, 1*time.Second, 5*time.Second, 3)

	t.Run("Publish handler with invalid path", func(t *testing.T) {
		handler := PublishHandler(testBroker)

		// Path without topic name
		req := httptest.NewRequest("POST", "/publish/", bytes.NewBufferString("{}"))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status %d for invalid path, got %d", http.StatusBadRequest, rr.Code)
		}
	})

	t.Run("Large payload handling", func(t *testing.T) {
		handler := PublishHandler(testBroker)

		// Create a large payload
		largePayload := map[string]interface{}{
			"timestamp":   "2024-01-01T10:00:00Z",
			"metric_name": "gpu_memory_usage",
			"gpu_id":      "gpu-1",
			"device":      "nvidia",
			"uuid":        "550e8400-e29b-41d4-a716-446655440001",
			"model_name":  "RTX 4090",
			"hostname":    "gpu-server-02",
			"container":   "telemetry-collector",
			"pod":         "telemetry-pod-456",
			"namespace":   "monitoring",
			"value":       75.2,
			"labels_raw":  "instance=gpu-1,job=gpu-metrics",
			"large_data":  make([]byte, 1024*1024), // 1MB of additional data
		}

		body := bytes.Buffer{}
		json.NewEncoder(&body).Encode(largePayload)

		req := httptest.NewRequest("POST", "/publish/test-topic", &body)
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		// Should handle large payloads gracefully
		if rr.Code != http.StatusOK {
			t.Errorf("Expected to handle large payload, got status %d", rr.Code)
		}
	})

	t.Run("Multiple messages to same topic", func(t *testing.T) {
		handler := PublishHandler(testBroker)

		// Send multiple messages to the same topic
		for i := 0; i < 5; i++ {
			payload := map[string]interface{}{
				"timestamp":   "2024-01-01T10:00:00Z",
				"metric_name": "cpu_usage",
				"gpu_id":      fmt.Sprintf("gpu-%d", i),
				"device":      "nvidia",
				"uuid":        fmt.Sprintf("550e8400-e29b-41d4-a716-44665544000%d", i),
				"model_name":  "RTX 4090",
				"hostname":    "cpu-server-01",
				"container":   "telemetry-collector",
				"pod":         fmt.Sprintf("telemetry-pod-%d", i),
				"namespace":   "monitoring",
				"value":       float64(i * 10),
				"labels_raw":  fmt.Sprintf("instance=cpu-%d,job=cpu-metrics", i),
			}

			body := bytes.Buffer{}
			json.NewEncoder(&body).Encode(payload)

			req := httptest.NewRequest("POST", "/publish/cpu-metrics", &body)
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Errorf("Expected status %d for message %d, got %d", http.StatusOK, i, rr.Code)
			}
		}
	})

	t.Run("Empty topic name", func(t *testing.T) {
		handler := PublishHandler(testBroker)

		payload := map[string]interface{}{
			"timestamp":   "2024-01-01T10:00:00Z",
			"metric_name": "test_metric",
			"gpu_id":      "gpu-test",
			"device":      "nvidia",
			"uuid":        "550e8400-e29b-41d4-a716-446655440099",
			"model_name":  "RTX 4090",
			"hostname":    "test-server",
			"container":   "test-container",
			"pod":         "test-pod",
			"namespace":   "test",
			"value":       42.0,
			"labels_raw":  "instance=test,job=test-metrics",
		}

		body := bytes.Buffer{}
		json.NewEncoder(&body).Encode(payload)

		req := httptest.NewRequest("POST", "/publish/", &body)
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status %d for empty topic, got %d", http.StatusBadRequest, rr.Code)
		}
	})
}
