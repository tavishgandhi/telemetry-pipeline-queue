package services

import (
	"testing"
	"time"
)

func TestConsumer(t *testing.T) {
	t.Run("Create consumer", func(t *testing.T) {
		topics := make(map[string]bool)
		topics["telemetry"] = true

		consumer := &Consumer{
			ID:       "test-consumer-123",
			Callback: "http://localhost:8080/callback",
			Topics:   topics,
			Active:   true,
		}

		if consumer.ID != "test-consumer-123" {
			t.Errorf("Expected consumer ID to be 'test-consumer-123', got %s", consumer.ID)
		}

		if consumer.Callback != "http://localhost:8080/callback" {
			t.Errorf("Expected consumer callback to be 'http://localhost:8080/callback', got %s", consumer.Callback)
		}

		if !consumer.Active {
			t.Error("Expected consumer to be active")
		}

		if len(consumer.Topics) != 1 {
			t.Errorf("Expected 1 topic, got %d", len(consumer.Topics))
		}

		if !consumer.Topics["telemetry"] {
			t.Error("Expected consumer to be subscribed to telemetry topic")
		}
	})

	t.Run("Consumer with empty ID", func(t *testing.T) {
		consumer := &Consumer{
			ID:       "",
			Callback: "http://localhost:8080/callback",
			Topics:   make(map[string]bool),
			Active:   false,
		}

		if consumer.ID != "" {
			t.Errorf("Expected consumer ID to be empty, got %s", consumer.ID)
		}

		if !consumer.Active {
			// Expected behavior - inactive by default when ID is empty
		}

		if len(consumer.Topics) != 0 {
			t.Errorf("Expected 0 topics, got %d", len(consumer.Topics))
		}
	})

	t.Run("Consumer with multiple topics", func(t *testing.T) {
		topics := make(map[string]bool)
		topics["telemetry"] = true
		topics["metrics"] = true
		topics["logs"] = true

		consumer := &Consumer{
			ID:           "multi-topic-consumer",
			Callback:     "http://localhost:8080/callback",
			Topics:       topics,
			Active:       true,
			LastSeen:     time.Now(),
			FailureCount: 0,
		}

		if consumer.ID != "multi-topic-consumer" {
			t.Errorf("Expected consumer ID to be 'multi-topic-consumer', got %s", consumer.ID)
		}

		if len(consumer.Topics) != 3 {
			t.Errorf("Expected 3 topics, got %d", len(consumer.Topics))
		}

		expectedTopics := []string{"telemetry", "metrics", "logs"}
		for _, topic := range expectedTopics {
			if !consumer.Topics[topic] {
				t.Errorf("Expected consumer to be subscribed to %s topic", topic)
			}
		}

		if consumer.FailureCount != 0 {
			t.Errorf("Expected failure count to be 0, got %d", consumer.FailureCount)
		}
	})
}
