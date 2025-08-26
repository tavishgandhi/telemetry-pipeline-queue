package services

import (
	"testing"
	"time"
)

func TestConsumerManager(t *testing.T) {
	t.Run("Create new consumer manager", func(t *testing.T) {
		cm := NewConsumerManager()

		if cm == nil {
			t.Fatal("Expected consumer manager to be created")
		}

		if cm.consumers == nil {
			t.Error("Expected consumers map to be initialized")
		}

		if len(cm.consumers) != 0 {
			t.Errorf("Expected empty consumers map, got %d consumers", len(cm.consumers))
		}
	})

	t.Run("Consumer manager initialization", func(t *testing.T) {
		cm := &ConsumerManager{
			consumers: make(map[string]*Consumer),
		}

		if cm.consumers == nil {
			t.Error("Expected consumers map to be initialized")
		}

		if len(cm.consumers) != 0 {
			t.Errorf("Expected 0 consumers, got %d", len(cm.consumers))
		}
	})

	t.Run("Consumer manager with manual consumer creation", func(t *testing.T) {
		cm := NewConsumerManager()

		// Manually add a consumer to test the structure
		consumer := &Consumer{
			ID:           "test-consumer-123",
			Callback:     "http://localhost:8080/callback",
			Topics:       map[string]bool{"telemetry": true},
			LastSeen:     time.Now(),
			Active:       true,
			FailureCount: 0,
		}

		// Simulate adding consumer (we're just testing the structure)
		cm.consumers[consumer.ID] = consumer

		if len(cm.consumers) != 1 {
			t.Errorf("Expected 1 consumer, got %d", len(cm.consumers))
		}

		storedConsumer := cm.consumers["test-consumer-123"]
		if storedConsumer == nil {
			t.Error("Expected consumer to be stored")
		}

		if storedConsumer.ID != "test-consumer-123" {
			t.Errorf("Expected consumer ID to be 'test-consumer-123', got %s", storedConsumer.ID)
		}

		if storedConsumer.Callback != "http://localhost:8080/callback" {
			t.Errorf("Expected callback to be 'http://localhost:8080/callback', got %s", storedConsumer.Callback)
		}

		if !storedConsumer.Active {
			t.Error("Expected consumer to be active")
		}

		if storedConsumer.FailureCount != 0 {
			t.Errorf("Expected failure count to be 0, got %d", storedConsumer.FailureCount)
		}
	})

	t.Run("Consumer manager mutex initialization", func(t *testing.T) {
		cm := NewConsumerManager()

		// Basic test that mutex can be used (no deadlock)
		cm.mu.Lock()
		consumerCount := len(cm.consumers)
		cm.mu.Unlock()

		cm.mu.RLock()
		_ = len(cm.consumers)
		cm.mu.RUnlock()

		if consumerCount != 0 {
			t.Errorf("Expected 0 consumers, got %d", consumerCount)
		}
	})
}
