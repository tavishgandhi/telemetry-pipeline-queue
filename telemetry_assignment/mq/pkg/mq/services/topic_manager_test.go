package services

import (
	"sync"
	"testing"
)

func TestTopicManager(t *testing.T) {
	t.Run("Create new topic manager", func(t *testing.T) {
		tm := &TopicManager{
			Topics: make(map[string]*Topic),
			mu:     sync.RWMutex{},
		}

		if tm.Topics == nil {
			t.Error("Expected Topics map to be initialized")
		}
	})

	t.Run("Topic manager with empty map", func(t *testing.T) {
		tm := &TopicManager{
			Topics: make(map[string]*Topic),
			mu:     sync.RWMutex{},
		}

		if len(tm.Topics) != 0 {
			t.Errorf("Expected empty Topics map, got %d topics", len(tm.Topics))
		}
	})

	t.Run("Topic manager mutex initialization", func(t *testing.T) {
		tm := &TopicManager{
			Topics: make(map[string]*Topic),
			mu:     sync.RWMutex{},
		}

		// Basic test that mutex can be used (no deadlock)
		tm.mu.Lock()
		topicCount := len(tm.Topics)
		tm.mu.Unlock()

		tm.mu.RLock()
		_ = len(tm.Topics)
		tm.mu.RUnlock()

		if topicCount != 0 {
			t.Errorf("Expected 0 topics, got %d", topicCount)
		}
	})
}
