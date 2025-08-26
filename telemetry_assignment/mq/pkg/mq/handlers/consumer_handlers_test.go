package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tavishgandhi/mq/pkg/mq/broker"
)

func TestRegisterConsumerHandler(t *testing.T) {
	// Create a test broker
	testBroker := broker.NewBroker(10, 2*time.Second, 1*time.Second, 5*time.Second, 3)

	// Create handler
	handler := RegisterConsumerHandler(testBroker)

	tests := []struct {
		name           string
		method         string
		payload        interface{}
		expectedStatus int
	}{
		{
			name:   "Valid consumer registration",
			method: "POST",
			payload: map[string]interface{}{
				"id":       "test-consumer-1",
				"callback": "http://localhost:8081/callback",
				"topics":   []string{"topic1", "topic2"},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid method",
			method:         "GET",
			payload:        nil,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:   "Missing required fields",
			method: "POST",
			payload: map[string]interface{}{
				"id": "test-consumer-2",
				// missing callback and topics
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid JSON payload",
			method:         "POST",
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

			req := httptest.NewRequest(tt.method, "/register", &body)
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			// For successful registration, verify response contains consumer info
			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.NewDecoder(rr.Body).Decode(&response)
				if err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				if response["id"] == nil {
					t.Error("Expected response to contain consumer ID")
				}
			}
		})
	}
}

func TestAckHandler(t *testing.T) {
	// Create a test broker
	testBroker := broker.NewBroker(10, 2*time.Second, 1*time.Second, 5*time.Second, 3)

	// Create handler
	handler := AckHandler(testBroker)

	tests := []struct {
		name           string
		method         string
		payload        interface{}
		expectedStatus int
	}{
		{
			name:   "Valid ack request",
			method: "POST",
			payload: map[string]interface{}{
				"topic":    "test-topic",
				"batch_id": "batch-123",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid method",
			method:         "GET",
			payload:        nil,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:   "Missing required fields",
			method: "POST",
			payload: map[string]interface{}{
				"topic": "test-topic",
				// missing batch_id
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid JSON payload",
			method:         "POST",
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

			req := httptest.NewRequest(tt.method, "/ack", &body)
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			// For successful ack, verify response
			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.NewDecoder(rr.Body).Decode(&response)
				if err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				if response["status"] != "ok" {
					t.Errorf("Expected status 'ok', got %v", response["status"])
				}
			}
		})
	}
}

func TestConsumerHandlerErrorCases(t *testing.T) {
	// Create a test broker
	testBroker := broker.NewBroker(10, 2*time.Second, 1*time.Second, 5*time.Second, 3)

	t.Run("Register consumer without ID", func(t *testing.T) {
		handler := RegisterConsumerHandler(testBroker)

		payload := map[string]interface{}{
			"callback": "http://localhost:8081/callback",
			"topics":   []string{"topic1"},
		}

		body := bytes.Buffer{}
		json.NewEncoder(&body).Encode(payload)

		req := httptest.NewRequest("POST", "/register", &body)
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		// Should still work as ID is auto-generated
		if rr.Code != http.StatusOK {
			t.Errorf("Expected status %d for auto-generated ID, got %d", http.StatusOK, rr.Code)
		}

		var response map[string]interface{}
		err := json.NewDecoder(rr.Body).Decode(&response)
		if err != nil {
			t.Errorf("Failed to decode response: %v", err)
		}

		if response["id"] == nil || response["id"] == "" {
			t.Error("Expected auto-generated ID in response")
		}
	})

	t.Run("Register consumer with empty topics", func(t *testing.T) {
		handler := RegisterConsumerHandler(testBroker)

		payload := map[string]interface{}{
			"id":       "test-consumer",
			"callback": "http://localhost:8081/callback",
			"topics":   []string{},
		}

		body := bytes.Buffer{}
		json.NewEncoder(&body).Encode(payload)

		req := httptest.NewRequest("POST", "/register", &body)
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status %d for empty topics, got %d", http.StatusBadRequest, rr.Code)
		}
	})
}
