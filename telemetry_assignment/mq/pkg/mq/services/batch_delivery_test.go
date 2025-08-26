package services

import (
	"sync"
	"testing"
	"time"
)

func TestBatchDeliveryService(t *testing.T) {
	t.Run("Create new batch delivery service", func(t *testing.T) {
		topicMgr := &TopicManager{
			Topics: make(map[string]*Topic),
			mu:     sync.RWMutex{},
		}

		interval := 5 * time.Second
		retryTimeout := 30 * time.Second
		workers := 3

		bds := NewBatchDeliveryService(topicMgr, interval, retryTimeout, workers)

		if bds == nil {
			t.Fatal("Expected batch delivery service to be created")
		}

		if bds.TopicMgr != topicMgr {
			t.Error("Expected topic manager to be set correctly")
		}

		if bds.Interval != interval {
			t.Errorf("Expected interval to be %v, got %v", interval, bds.Interval)
		}

		if bds.RetryTimeout != retryTimeout {
			t.Errorf("Expected retry timeout to be %v, got %v", retryTimeout, bds.RetryTimeout)
		}

		if bds.httpClient == nil {
			t.Error("Expected HTTP client to be initialized")
		}
	})

	t.Run("Create delivery task", func(t *testing.T) {
		topic := &Topic{
			Name:      "telemetry",
			Queue:     make(chan *Message, 100),
			Consumers: []*Consumer{},
			Batches:   make(map[string]*Batch),
		}

		consumer := &Consumer{
			ID:       "test-consumer",
			Callback: "http://localhost:8080/callback",
			Topics:   map[string]bool{"telemetry": true},
			Active:   true,
		}

		batch := &Batch{
			ID:        "test-batch-123",
			Messages:  []*Message{},
			Topic:     "telemetry",
			Acked:     false,
			CreatedAt: time.Now(),
		}

		task := DeliveryTask{
			Topic:    topic,
			Batch:    batch,
			Consumer: consumer,
		}

		if task.Topic.Name != "telemetry" {
			t.Errorf("Expected topic name to be 'telemetry', got %s", task.Topic.Name)
		}

		if task.Batch.ID != "test-batch-123" {
			t.Errorf("Expected batch ID to be 'test-batch-123', got %s", task.Batch.ID)
		}

		if task.Consumer.ID != "test-consumer" {
			t.Errorf("Expected consumer ID to be 'test-consumer', got %s", task.Consumer.ID)
		}
	})

	t.Run("Batch delivery service with different parameters", func(t *testing.T) {
		topicMgr := &TopicManager{
			Topics: make(map[string]*Topic),
			mu:     sync.RWMutex{},
		}

		// Test with different parameters
		interval := 10 * time.Second
		retryTimeout := 60 * time.Second
		workers := 5

		bds := NewBatchDeliveryService(topicMgr, interval, retryTimeout, workers)

		if bds.Interval != interval {
			t.Errorf("Expected interval to be %v, got %v", interval, bds.Interval)
		}

		if bds.RetryTimeout != retryTimeout {
			t.Errorf("Expected retry timeout to be %v, got %v", retryTimeout, bds.RetryTimeout)
		}
	})
}
