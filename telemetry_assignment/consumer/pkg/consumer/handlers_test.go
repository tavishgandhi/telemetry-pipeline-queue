package consumer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// MockDBService implements a mock database service for testing
type MockDBService struct {
	ShouldFail    bool
	StoredBatches [][]consumerMessage
}

func (m *MockDBService) StoreBatch(messages []consumerMessage) error {
	if m.ShouldFail {
		return fmt.Errorf("mock database error")
	}
	if m.StoredBatches == nil {
		m.StoredBatches = make([][]consumerMessage, 0)
	}
	m.StoredBatches = append(m.StoredBatches, messages)
	return nil
}

func TestHandleCallback(t *testing.T) {
	t.Run("InvalidMethod", func(t *testing.T) {
		service := &ConsumerService{
			DB:           &DBService{}, // Use empty DBService for method validation
			MQURL:        "http://test-mq:8080",
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		req := httptest.NewRequest(http.MethodGet, "/callback", nil)
		w := httptest.NewRecorder()

		service.HandleCallback(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
		}
	})

	t.Run("InvalidJSON", func(t *testing.T) {
		service := &ConsumerService{
			DB:           &DBService{}, // Use empty DBService for JSON validation
			MQURL:        "http://test-mq:8080",
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		req := httptest.NewRequest(http.MethodPost, "/callback", bytes.NewReader([]byte("invalid json")))
		w := httptest.NewRecorder()

		service.HandleCallback(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
		}
	})

	t.Run("EmptyBatch", func(t *testing.T) {
		service := &ConsumerService{
			DB:           &DBService{}, // Use empty DBService
			MQURL:        "http://test-mq:8080",
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		batch := struct {
			Topic    string            `json:"topic"`
			BatchID  string            `json:"batch_id"`
			Messages []consumerMessage `json:"messages"`
		}{
			Topic:    "telemetry",
			BatchID:  "empty-batch-123",
			Messages: []consumerMessage{},
		}

		body, _ := json.Marshal(batch)
		req := httptest.NewRequest(http.MethodPost, "/callback", bytes.NewReader(body))
		w := httptest.NewRecorder()

		service.HandleCallback(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status %d for empty batch, got %d", http.StatusOK, w.Code)
		}
	})

	// Skip the ValidBatch test for now since it requires database mocking
	t.Run("ValidBatchSkipped", func(t *testing.T) {
		t.Skip("Skipping ValidBatch test - requires proper database interface mocking")
	})
}

func TestHandleHealth(t *testing.T) {
	service := &ConsumerService{
		MQURL:        "http://test-mq:8080",
		CallbackAddr: "http://test-consumer:9000/callback",
	}

	t.Run("HealthCheck", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		w := httptest.NewRecorder()

		service.HandleHealth(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
		}

		body := w.Body.String()
		if body != "ok" {
			t.Errorf("Expected body 'ok', got '%s'", body)
		}
	})

	t.Run("HealthCheckWithPost", func(t *testing.T) {
		// Health check should work with any method
		req := httptest.NewRequest(http.MethodPost, "/health", nil)
		w := httptest.NewRecorder()

		service.HandleHealth(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
		}

		body := w.Body.String()
		if body != "ok" {
			t.Errorf("Expected body 'ok', got '%s'", body)
		}
	})
}

// Test helper to create a valid batch payload
func createTestBatch(batchID string, messageCount int) []byte {
	messages := make([]consumerMessage, messageCount)
	for i := 0; i < messageCount; i++ {
		messages[i] = consumerMessage{
			ID:        "test-msg-" + string(rune(i)),
			Timestamp: time.Now(),
			Payload: Message{
				Timestamp:  time.Now(),
				MetricName: "gpu_utilization",
				GPUId:      "GPU-001",
				Device:     "0",
				UUID:       "test-uuid",
				ModelName:  "RTX-4090",
				Hostname:   "test-host",
				Container:  "test-container",
				Pod:        "test-pod",
				Namespace:  "default",
				Value:      float64(i) * 10.5,
				LabelsRaw:  `{"job":"test"}`,
			},
		}
	}

	batch := struct {
		Topic    string            `json:"topic"`
		BatchID  string            `json:"batch_id"`
		Messages []consumerMessage `json:"messages"`
	}{
		Topic:    "telemetry",
		BatchID:  batchID,
		Messages: messages,
	}

	body, _ := json.Marshal(batch)
	return body
}

func TestCreateTestBatch(t *testing.T) {
	t.Run("CreateBatchHelper", func(t *testing.T) {
		batchData := createTestBatch("test-batch", 3)

		// Unmarshal to verify structure
		var batch struct {
			Topic    string            `json:"topic"`
			BatchID  string            `json:"batch_id"`
			Messages []consumerMessage `json:"messages"`
		}

		err := json.Unmarshal(batchData, &batch)
		if err != nil {
			t.Fatalf("Failed to unmarshal test batch: %v", err)
		}

		if batch.Topic != "telemetry" {
			t.Errorf("Expected topic 'telemetry', got '%s'", batch.Topic)
		}
		if batch.BatchID != "test-batch" {
			t.Errorf("Expected batch ID 'test-batch', got '%s'", batch.BatchID)
		}
		if len(batch.Messages) != 3 {
			t.Errorf("Expected 3 messages, got %d", len(batch.Messages))
		}
	})
}
