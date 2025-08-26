package services

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBatch(t *testing.T) {
	t.Run("Create batch", func(t *testing.T) {
		messages := []*Message{
			{
				ID:        uuid.New().String(),
				Timestamp: time.Now(),
				Payload: map[string]interface{}{
					"timestamp":   "2025-08-26T10:30:00Z",
					"metric_name": "cpu_usage",
					"gpu_id":      "gpu-001",
					"device":      "/dev/nvidia0",
					"uuid":        "550e8400-e29b-41d4-a716-446655440000",
					"model_name":  "NVIDIA RTX 4090",
					"hostname":    "worker-node-01",
					"container":   "telemetry-collector",
					"pod":         "telemetry-pod-123",
					"namespace":   "monitoring",
					"value":       75.5,
					"labels_raw":  `{"environment":"production","zone":"us-west-1"}`,
				},
			},
		}

		batch := &Batch{
			ID:        uuid.New().String(),
			Messages:  messages,
			Topic:     "telemetry",
			Acked:     false,
			CreatedAt: time.Now(),
		}

		if batch.ID == "" {
			t.Error("Expected batch to have an ID")
		}

		if len(batch.Messages) != 1 {
			t.Errorf("Expected 1 message, got %d", len(batch.Messages))
		}

		if batch.Topic != "telemetry" {
			t.Errorf("Expected topic to be 'telemetry', got %s", batch.Topic)
		}

		if batch.Acked {
			t.Error("Expected batch to not be acked initially")
		}

		if batch.CreatedAt.IsZero() {
			t.Error("Expected batch to have creation time")
		}
	})

	t.Run("Mark batch as acked", func(t *testing.T) {
		batch := &Batch{
			ID:        uuid.New().String(),
			Messages:  []*Message{},
			Topic:     "telemetry",
			Acked:     false,
			CreatedAt: time.Now(),
		}

		if batch.Acked {
			t.Error("Expected batch to not be acked initially")
		}

		batch.MarkAcked()

		if !batch.Acked {
			t.Error("Expected batch to be acked after calling MarkAcked")
		}
	})

	t.Run("Reserve batch", func(t *testing.T) {
		batch := &Batch{
			ID:        uuid.New().String(),
			Messages:  []*Message{},
			Topic:     "telemetry",
			Acked:     false,
			CreatedAt: time.Now(),
		}

		consumerID := "test-consumer-123"
		retryAfter := 30 * time.Second

		if batch.ReservedBy != "" {
			t.Error("Expected batch to not be reserved initially")
		}

		batch.Reserve(consumerID, retryAfter)

		if batch.ReservedBy != consumerID {
			t.Errorf("Expected batch to be reserved by %s, got %s", consumerID, batch.ReservedBy)
		}

		if batch.VisibilityTimeout.IsZero() {
			t.Error("Expected batch to have visibility timeout set")
		}
	})

	t.Run("Batch with multiple messages", func(t *testing.T) {
		messages := []*Message{
			{
				ID:        uuid.New().String(),
				Timestamp: time.Now(),
				Payload: map[string]interface{}{
					"timestamp":   "2025-08-26T10:30:00Z",
					"metric_name": "cpu_usage",
					"gpu_id":      "gpu-001",
					"device":      "/dev/nvidia0",
					"uuid":        "550e8400-e29b-41d4-a716-446655440000",
					"model_name":  "NVIDIA RTX 4090",
					"hostname":    "worker-node-01",
					"container":   "telemetry-collector",
					"pod":         "telemetry-pod-123",
					"namespace":   "monitoring",
					"value":       75.5,
					"labels_raw":  `{"environment":"production","zone":"us-west-1"}`,
				},
			},
			{
				ID:        uuid.New().String(),
				Timestamp: time.Now(),
				Payload: map[string]interface{}{
					"timestamp":   "2025-08-26T10:31:00Z",
					"metric_name": "memory_usage",
					"gpu_id":      "gpu-002",
					"device":      "/dev/nvidia1",
					"uuid":        "550e8400-e29b-41d4-a716-446655440001",
					"model_name":  "NVIDIA RTX 4090",
					"hostname":    "worker-node-02",
					"container":   "telemetry-collector",
					"pod":         "telemetry-pod-124",
					"namespace":   "monitoring",
					"value":       85.2,
					"labels_raw":  `{"environment":"production","zone":"us-west-2"}`,
				},
			},
			{
				ID:        uuid.New().String(),
				Timestamp: time.Now(),
				Payload: map[string]interface{}{
					"timestamp":   "2025-08-26T10:32:00Z",
					"metric_name": "disk_usage",
					"gpu_id":      "gpu-003",
					"device":      "/dev/nvidia2",
					"uuid":        "550e8400-e29b-41d4-a716-446655440002",
					"model_name":  "NVIDIA RTX 4090",
					"hostname":    "worker-node-03",
					"container":   "telemetry-collector",
					"pod":         "telemetry-pod-125",
					"namespace":   "monitoring",
					"value":       45.8,
					"labels_raw":  `{"environment":"production","zone":"us-east-1"}`,
				},
			},
		}

		batch := &Batch{
			ID:        uuid.New().String(),
			Messages:  messages,
			Topic:     "telemetry",
			Acked:     false,
			CreatedAt: time.Now(),
		}

		if len(batch.Messages) != 3 {
			t.Errorf("Expected 3 messages, got %d", len(batch.Messages))
		}

		// Verify each message has unique ID
		messageIDs := make(map[string]bool)
		for _, msg := range batch.Messages {
			if messageIDs[msg.ID] {
				t.Errorf("Duplicate message ID found: %s", msg.ID)
			}
			messageIDs[msg.ID] = true
		}
	})
}
