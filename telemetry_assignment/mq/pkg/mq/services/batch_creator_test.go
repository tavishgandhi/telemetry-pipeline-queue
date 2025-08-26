package services

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBatchCreator(t *testing.T) {
	t.Run("Create batch creator with valid configuration", func(t *testing.T) {
		topicMgr := &TopicManager{
			Topics: make(map[string]*Topic),
			mu:     sync.RWMutex{},
		}

		batchSize := 5
		interval := 100 * time.Millisecond

		bc := &BatchCreator{
			TopicMgr:  topicMgr,
			BatchSize: batchSize,
			Interval:  interval,
		}

		if bc.TopicMgr != topicMgr {
			t.Error("Expected topic manager to be set correctly")
		}

		if bc.BatchSize != batchSize {
			t.Errorf("Expected batch size to be %d, got %d", batchSize, bc.BatchSize)
		}

		if bc.Interval != interval {
			t.Errorf("Expected interval to be %v, got %v", interval, bc.Interval)
		}
	})

	t.Run("Test batch creation with messages in topic", func(t *testing.T) {
		// Create topic manager with a topic containing messages
		topicMgr := &TopicManager{
			Topics: make(map[string]*Topic),
			mu:     sync.RWMutex{},
		}

		// Create a topic with messages
		topic := &Topic{
			Name:      "telemetry",
			Queue:     make(chan *Message, 100),
			Consumers: []*Consumer{},
			Batches:   make(map[string]*Batch),
			mu:        sync.RWMutex{},
		}

		// Add some test messages to the topic queue
		for i := 0; i < 3; i++ {
			msg := &Message{
				ID:        uuid.New().String(),
				Timestamp: time.Now(),
				Payload: map[string]interface{}{
					"metric_name": "cpu_usage",
					"value":       float64(i * 10),
					"gpu_id":      "gpu-001",
				},
			}
			topic.Queue <- msg
		}

		topicMgr.Topics["telemetry"] = topic

		bc := &BatchCreator{
			TopicMgr:  topicMgr,
			BatchSize: 2, // Smaller batch size to test partial batching
			Interval:  100 * time.Millisecond,
		}

		// Test that we can create the batch creator
		if bc.BatchSize != 2 {
			t.Errorf("Expected batch size to be 2, got %d", bc.BatchSize)
		}

		// Verify topic has messages before batch creation
		if len(topic.Queue) != 3 {
			t.Errorf("Expected 3 messages in topic queue, got %d", len(topic.Queue))
		}

		// Call createBatches to process messages
		bc.createBatches()

		// Verify batches were created
		topic.mu.RLock()
		batchCount := len(topic.Batches)
		topic.mu.RUnlock()

		if batchCount == 0 {
			t.Error("Expected at least one batch to be created")
		}

		// Verify messages were consumed from queue
		remainingMessages := len(topic.Queue)
		if remainingMessages >= 3 {
			t.Errorf("Expected messages to be consumed from queue, still have %d messages", remainingMessages)
		}
	})

	t.Run("Test batch creation with empty topic", func(t *testing.T) {
		topicMgr := &TopicManager{
			Topics: make(map[string]*Topic),
			mu:     sync.RWMutex{},
		}

		// Create empty topic
		topic := &Topic{
			Name:      "empty-topic",
			Queue:     make(chan *Message, 100),
			Consumers: []*Consumer{},
			Batches:   make(map[string]*Batch),
			mu:        sync.RWMutex{},
		}

		topicMgr.Topics["empty-topic"] = topic

		bc := &BatchCreator{
			TopicMgr:  topicMgr,
			BatchSize: 5,
			Interval:  100 * time.Millisecond,
		}

		// Verify topic is empty
		if len(topic.Queue) != 0 {
			t.Errorf("Expected empty topic queue, got %d messages", len(topic.Queue))
		}

		// Call createBatches - should not create any batches
		bc.createBatches()

		// Verify no batches were created
		topic.mu.RLock()
		batchCount := len(topic.Batches)
		topic.mu.RUnlock()

		if batchCount != 0 {
			t.Errorf("Expected no batches to be created for empty topic, got %d", batchCount)
		}
	})

	t.Run("Test batch creation with exact batch size", func(t *testing.T) {
		topicMgr := &TopicManager{
			Topics: make(map[string]*Topic),
			mu:     sync.RWMutex{},
		}

		topic := &Topic{
			Name:      "telemetry",
			Queue:     make(chan *Message, 100),
			Consumers: []*Consumer{},
			Batches:   make(map[string]*Batch),
			mu:        sync.RWMutex{},
		}

		batchSize := 3
		// Add exactly batch size number of messages
		for i := 0; i < batchSize; i++ {
			msg := &Message{
				ID:        uuid.New().String(),
				Timestamp: time.Now(),
				Payload: map[string]interface{}{
					"metric_name": "memory_usage",
					"value":       float64(i * 20),
					"gpu_id":      "gpu-002",
				},
			}
			topic.Queue <- msg
		}

		topicMgr.Topics["telemetry"] = topic

		bc := &BatchCreator{
			TopicMgr:  topicMgr,
			BatchSize: batchSize,
			Interval:  100 * time.Millisecond,
		}

		bc.createBatches()

		// Should create exactly one batch
		topic.mu.RLock()
		batchCount := len(topic.Batches)
		topic.mu.RUnlock()

		if batchCount != 1 {
			t.Errorf("Expected exactly 1 batch to be created, got %d", batchCount)
		}

		// Queue should be empty
		if len(topic.Queue) != 0 {
			t.Errorf("Expected empty queue after batch creation, got %d messages", len(topic.Queue))
		}
	})
}
