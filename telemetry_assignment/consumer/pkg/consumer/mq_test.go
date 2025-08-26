package consumer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegisterWithMQ(t *testing.T) {
	t.Run("SuccessfulRegistration", func(t *testing.T) {
		// Create a mock MQ server
		mockMQ := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/register" {
				t.Errorf("Expected path '/register', got '%s'", r.URL.Path)
			}
			if r.Method != http.MethodPost {
				t.Errorf("Expected POST method, got '%s'", r.Method)
			}
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("Expected Content-Type 'application/json', got '%s'", r.Header.Get("Content-Type"))
			}

			// Parse the request body
			var payload map[string]interface{}
			err := json.NewDecoder(r.Body).Decode(&payload)
			if err != nil {
				t.Errorf("Failed to decode request body: %v", err)
			}

			// Verify payload structure
			if payload["callback"] != "http://test-consumer:9000/callback" {
				t.Errorf("Expected callback URL, got %v", payload["callback"])
			}

			topics, ok := payload["topics"].([]interface{})
			if !ok || len(topics) != 1 || topics[0] != "telemetry" {
				t.Errorf("Expected topics ['telemetry'], got %v", payload["topics"])
			}

			w.WriteHeader(http.StatusOK)
		}))
		defer mockMQ.Close()

		service := &ConsumerService{
			MQURL:        mockMQ.URL,
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		err := service.RegisterWithMQ()
		if err != nil {
			t.Errorf("Expected successful registration, got error: %v", err)
		}
	})

	t.Run("MQServerError", func(t *testing.T) {
		// Create a mock MQ server that returns an error
		mockMQ := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer mockMQ.Close()

		service := &ConsumerService{
			MQURL:        mockMQ.URL,
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		err := service.RegisterWithMQ()
		if err == nil {
			t.Error("Expected error for server error response, got nil")
		}
		if !strings.Contains(err.Error(), "register failed with status: 500") {
			t.Errorf("Expected status error message, got: %v", err)
		}
	})

	t.Run("MQServerNotFound", func(t *testing.T) {
		// Create a mock MQ server that returns 404
		mockMQ := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer mockMQ.Close()

		service := &ConsumerService{
			MQURL:        mockMQ.URL,
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		err := service.RegisterWithMQ()
		if err == nil {
			t.Error("Expected error for 404 response, got nil")
		}
	})

	t.Run("NetworkError", func(t *testing.T) {
		service := &ConsumerService{
			MQURL:        "http://non-existent-server:99999",
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		err := service.RegisterWithMQ()
		if err == nil {
			t.Error("Expected network error, got nil")
		}
	})
}

func TestAckMQ(t *testing.T) {
	t.Run("SuccessfulAck", func(t *testing.T) {
		// Create a mock MQ server
		mockMQ := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/ack" {
				t.Errorf("Expected path '/ack', got '%s'", r.URL.Path)
			}
			if r.Method != http.MethodPost {
				t.Errorf("Expected POST method, got '%s'", r.Method)
			}

			// Parse the request body
			var payload map[string]interface{}
			err := json.NewDecoder(r.Body).Decode(&payload)
			if err != nil {
				t.Errorf("Failed to decode request body: %v", err)
			}

			// Verify payload structure
			if payload["topic"] != "telemetry" {
				t.Errorf("Expected topic 'telemetry', got %v", payload["topic"])
			}
			if payload["batch_id"] != "test-batch-123" {
				t.Errorf("Expected batch_id 'test-batch-123', got %v", payload["batch_id"])
			}

			w.WriteHeader(http.StatusOK)
		}))
		defer mockMQ.Close()

		service := &ConsumerService{
			MQURL:        mockMQ.URL,
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		// AckMQ doesn't return an error, so we just call it
		// This test verifies the request is made correctly
		service.AckMQ("telemetry", "test-batch-123")
	})

	t.Run("MQServerError", func(t *testing.T) {
		// Create a mock MQ server that returns an error
		mockMQ := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer mockMQ.Close()

		service := &ConsumerService{
			MQURL:        mockMQ.URL,
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		// AckMQ logs errors but doesn't return them
		// This test ensures the method handles errors gracefully
		service.AckMQ("telemetry", "test-batch-123")
	})

	t.Run("NetworkError", func(t *testing.T) {
		service := &ConsumerService{
			MQURL:        "http://non-existent-server:99999",
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		// AckMQ should handle network errors gracefully
		service.AckMQ("telemetry", "test-batch-123")
	})
}

// Test helper to verify MQ registration payload
func TestMQRegistrationPayload(t *testing.T) {
	t.Run("VerifyPayloadStructure", func(t *testing.T) {
		// Test the payload structure manually
		payload := map[string]interface{}{
			"callback": "http://test-consumer:9000/callback",
			"topics":   []string{"telemetry"},
		}

		data, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("Failed to marshal payload: %v", err)
		}

		// Verify we can unmarshal it back
		var decoded map[string]interface{}
		err = json.Unmarshal(data, &decoded)
		if err != nil {
			t.Fatalf("Failed to unmarshal payload: %v", err)
		}

		if decoded["callback"] != "http://test-consumer:9000/callback" {
			t.Errorf("Expected callback URL, got %v", decoded["callback"])
		}

		topics, ok := decoded["topics"].([]interface{})
		if !ok {
			t.Fatalf("Topics is not an array: %v", decoded["topics"])
		}
		if len(topics) != 1 || topics[0] != "telemetry" {
			t.Errorf("Expected topics ['telemetry'], got %v", topics)
		}
	})
}

// Test helper to verify MQ ack payload
func TestMQAckPayload(t *testing.T) {
	t.Run("VerifyAckPayloadStructure", func(t *testing.T) {
		// Test the ack payload structure manually
		payload := map[string]interface{}{
			"topic":    "telemetry",
			"batch_id": "test-batch-123",
		}

		data, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("Failed to marshal ack payload: %v", err)
		}

		// Verify we can unmarshal it back
		var decoded map[string]interface{}
		err = json.Unmarshal(data, &decoded)
		if err != nil {
			t.Fatalf("Failed to unmarshal ack payload: %v", err)
		}

		if decoded["topic"] != "telemetry" {
			t.Errorf("Expected topic 'telemetry', got %v", decoded["topic"])
		}
		if decoded["batch_id"] != "test-batch-123" {
			t.Errorf("Expected batch_id 'test-batch-123', got %v", decoded["batch_id"])
		}
	})
}
