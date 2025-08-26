package consumer

import (
	"testing"
	"time"
)

func TestConsumerMessage(t *testing.T) {
	t.Run("CreateConsumerMessage", func(t *testing.T) {
		now := time.Now()

		msg := consumerMessage{
			ID:        "test-msg-123",
			Timestamp: now,
			Payload: Message{
				Timestamp:          now,
				MetricName:         "gpu_utilization",
				GPUId:              "GPU-001",
				Device:             "0",
				UUID:               "test-uuid",
				ModelName:          "RTX-4090",
				Hostname:           "test-host",
				Container:          "test-container",
				Pod:                "test-pod",
				Namespace:          "default",
				Value:              85.5,
				LabelsRaw:          `{"job":"test"}`,
				ProcessedTimestamp: now,
			},
		}

		// Test field values
		if msg.ID != "test-msg-123" {
			t.Errorf("Expected ID 'test-msg-123', got '%s'", msg.ID)
		}
		if msg.Payload.MetricName != "gpu_utilization" {
			t.Errorf("Expected MetricName 'gpu_utilization', got '%s'", msg.Payload.MetricName)
		}
		if msg.Payload.GPUId != "GPU-001" {
			t.Errorf("Expected GPUId 'GPU-001', got '%s'", msg.Payload.GPUId)
		}
		if msg.Payload.Value != 85.5 {
			t.Errorf("Expected Value 85.5, got %f", msg.Payload.Value)
		}
	})
}

func TestMessage(t *testing.T) {
	t.Run("CreateMessage", func(t *testing.T) {
		now := time.Now()

		msg := Message{
			Timestamp:          now,
			MetricName:         "gpu_memory",
			GPUId:              "GPU-002",
			Device:             "1",
			UUID:               "gpu-uuid-002",
			ModelName:          "GTX-1080",
			Hostname:           "worker-node-2",
			Container:          "ml-training",
			Pod:                "training-pod-2",
			Namespace:          "ml-namespace",
			Value:              1024.0,
			LabelsRaw:          `{"tier":"production","env":"staging"}`,
			ProcessedTimestamp: now,
		}

		// Test all fields
		if msg.MetricName != "gpu_memory" {
			t.Errorf("Expected MetricName 'gpu_memory', got '%s'", msg.MetricName)
		}
		if msg.GPUId != "GPU-002" {
			t.Errorf("Expected GPUId 'GPU-002', got '%s'", msg.GPUId)
		}
		if msg.Device != "1" {
			t.Errorf("Expected Device '1', got '%s'", msg.Device)
		}
		if msg.UUID != "gpu-uuid-002" {
			t.Errorf("Expected UUID 'gpu-uuid-002', got '%s'", msg.UUID)
		}
		if msg.ModelName != "GTX-1080" {
			t.Errorf("Expected ModelName 'GTX-1080', got '%s'", msg.ModelName)
		}
		if msg.Hostname != "worker-node-2" {
			t.Errorf("Expected Hostname 'worker-node-2', got '%s'", msg.Hostname)
		}
		if msg.Container != "ml-training" {
			t.Errorf("Expected Container 'ml-training', got '%s'", msg.Container)
		}
		if msg.Pod != "training-pod-2" {
			t.Errorf("Expected Pod 'training-pod-2', got '%s'", msg.Pod)
		}
		if msg.Namespace != "ml-namespace" {
			t.Errorf("Expected Namespace 'ml-namespace', got '%s'", msg.Namespace)
		}
		if msg.Value != 1024.0 {
			t.Errorf("Expected Value 1024.0, got %f", msg.Value)
		}
		if msg.LabelsRaw != `{"tier":"production","env":"staging"}` {
			t.Errorf("Expected LabelsRaw JSON, got '%s'", msg.LabelsRaw)
		}
	})

	t.Run("MessageFieldTypes", func(t *testing.T) {
		now := time.Now()

		msg := Message{
			Timestamp:          now,
			MetricName:         "test_metric",
			GPUId:              "GPU-000",
			Device:             "0",
			UUID:               "test-uuid",
			ModelName:          "Test-GPU",
			Hostname:           "test-host",
			Container:          "test-container",
			Pod:                "test-pod",
			Namespace:          "test-ns",
			Value:              99.99,
			LabelsRaw:          "{}",
			ProcessedTimestamp: now,
		}

		// Test that timestamp fields are time.Time
		if msg.Timestamp.IsZero() {
			t.Error("Timestamp should not be zero")
		}
		if msg.ProcessedTimestamp.IsZero() {
			t.Error("ProcessedTimestamp should not be zero")
		}

		// Test that string fields can handle empty values
		msg.LabelsRaw = ""
		if msg.LabelsRaw != "" {
			t.Errorf("Expected empty LabelsRaw, got '%s'", msg.LabelsRaw)
		}
	})
}

func TestConsumerService(t *testing.T) {
	t.Run("CreateConsumerService", func(t *testing.T) {
		mockDB := &DBService{}

		service := &ConsumerService{
			DB:           mockDB,
			MQURL:        "http://test-mq:8080",
			CallbackAddr: "http://test-consumer:9000/callback",
		}

		if service.DB != mockDB {
			t.Error("DB service not set correctly")
		}
		if service.MQURL != "http://test-mq:8080" {
			t.Errorf("Expected MQURL 'http://test-mq:8080', got '%s'", service.MQURL)
		}
		if service.CallbackAddr != "http://test-consumer:9000/callback" {
			t.Errorf("Expected CallbackAddr 'http://test-consumer:9000/callback', got '%s'", service.CallbackAddr)
		}
	})

	t.Run("ConsumerServiceFieldTypes", func(t *testing.T) {
		service := &ConsumerService{}

		// Test that fields can be nil/empty initially
		if service.DB != nil {
			t.Error("DB should be nil initially")
		}
		if service.MQURL != "" {
			t.Error("MQURL should be empty initially")
		}
		if service.CallbackAddr != "" {
			t.Error("CallbackAddr should be empty initially")
		}
	})
}

// Test helper functions for creating test data
func TestCreateTestConsumerMessage(t *testing.T) {
	t.Run("HelperFunction", func(t *testing.T) {
		msg := createTestConsumerMessage("test-id", "GPU-999", 42.0)

		if msg.ID != "test-id" {
			t.Errorf("Expected ID 'test-id', got '%s'", msg.ID)
		}
		if msg.Payload.GPUId != "GPU-999" {
			t.Errorf("Expected GPUId 'GPU-999', got '%s'", msg.Payload.GPUId)
		}
		if msg.Payload.Value != 42.0 {
			t.Errorf("Expected Value 42.0, got %f", msg.Payload.Value)
		}
		if msg.Payload.MetricName != "gpu_utilization" {
			t.Errorf("Expected MetricName 'gpu_utilization', got '%s'", msg.Payload.MetricName)
		}
	})
}

func TestCreateTestMessage(t *testing.T) {
	t.Run("HelperFunction", func(t *testing.T) {
		msg := createTestMessage("memory_usage", "GPU-555", 2048.0)

		if msg.MetricName != "memory_usage" {
			t.Errorf("Expected MetricName 'memory_usage', got '%s'", msg.MetricName)
		}
		if msg.GPUId != "GPU-555" {
			t.Errorf("Expected GPUId 'GPU-555', got '%s'", msg.GPUId)
		}
		if msg.Value != 2048.0 {
			t.Errorf("Expected Value 2048.0, got %f", msg.Value)
		}
	})
}

// Helper functions for creating test data
func createTestConsumerMessage(id, gpuId string, value float64) consumerMessage {
	return consumerMessage{
		ID:        id,
		Timestamp: time.Now(),
		Payload: Message{
			Timestamp:          time.Now(),
			MetricName:         "gpu_utilization",
			GPUId:              gpuId,
			Device:             "0",
			UUID:               "test-uuid",
			ModelName:          "Test-GPU",
			Hostname:           "test-host",
			Container:          "test-container",
			Pod:                "test-pod",
			Namespace:          "default",
			Value:              value,
			LabelsRaw:          `{"test":"true"}`,
			ProcessedTimestamp: time.Now(),
		},
	}
}

func createTestMessage(metricName, gpuId string, value float64) Message {
	return Message{
		Timestamp:          time.Now(),
		MetricName:         metricName,
		GPUId:              gpuId,
		Device:             "0",
		UUID:               "test-uuid",
		ModelName:          "Test-GPU",
		Hostname:           "test-host",
		Container:          "test-container",
		Pod:                "test-pod",
		Namespace:          "default",
		Value:              value,
		LabelsRaw:          `{"test":"true"}`,
		ProcessedTimestamp: time.Now(),
	}
}
