package services

import (
	"log"
	"sync"
	"time"
)

// Consumer represents a registered consumer
type Consumer struct {
	ID           string
	Callback     string
	Topics       map[string]bool
	LastSeen     time.Time
	Active       bool
	FailureCount int
	mu           sync.RWMutex
}

// ConsumerManager manages all consumers
type ConsumerManager struct {
	consumers map[string]*Consumer
	mu        sync.RWMutex
}

func NewConsumerManager() *ConsumerManager {
	return &ConsumerManager{
		consumers: make(map[string]*Consumer),
	}
}

// Register adds a consumer to the manager with optimized locking
func (cm *ConsumerManager) Register(id, callback string, topics []string) *Consumer {
	// Input validation
	if id == "" || callback == "" {
		return nil // or return error in production
	}

	// First, try to find existing consumer with read lock
	cm.mu.RLock()
	existingConsumer, exists := cm.consumers[id]
	cm.mu.RUnlock()

	if exists {
		// Consumer exists, just update topics and metadata
		return cm.updateExistingConsumer(existingConsumer, callback, topics)
	}

	// Consumer doesn't exist, create new one with write lock
	return cm.createNewConsumer(id, callback, topics)
}

// Helper method to update existing consumer
func (cm *ConsumerManager) updateExistingConsumer(consumer *Consumer, callback string, topics []string) *Consumer {
	// Update consumer fields with proper locking
	consumer.mu.Lock()
	defer consumer.mu.Unlock()

	// Update metadata
	consumer.Callback = callback
	consumer.LastSeen = time.Now()
	consumer.Active = true
	consumer.FailureCount = 0 // Reset on re-registration

	// Add new topics (merge with existing)
	for _, topic := range topics {
		consumer.Topics[topic] = true
	}

	return consumer
}

// Helper method to create new consumer
func (cm *ConsumerManager) createNewConsumer(id, callback string, topics []string) *Consumer {
	// Use write lock only when creating new consumer
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Double-check pattern: another goroutine might have created it
	if existingConsumer, exists := cm.consumers[id]; exists {
		// Release write lock and update existing consumer
		cm.mu.Unlock()
		return cm.updateExistingConsumer(existingConsumer, callback, topics)
	}

	// Create new consumer with pre-allocated topics map
	topicsMap := make(map[string]bool, len(topics))
	for _, topic := range topics {
		topicsMap[topic] = true
	}

	log.Printf("Registering new consumer: %s for topics: %v", id, topics)
	log.Printf("Consumer registered with callback: %s", callback)

	consumer := &Consumer{
		ID:           id,
		Callback:     callback,
		Topics:       topicsMap,
		Active:       true,
		LastSeen:     time.Now(),
		FailureCount: 0,
	}

	cm.consumers[id] = consumer
	return consumer
}

func (c *Consumer) IncrementFailure() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.FailureCount++
	log.Println("Increment count for consumer: ", c.Callback, ". Failure count for consumer:", c.FailureCount)

	// if c.FailureCount > 3 || time.Since(c.LastSeen) > 20*time.Second {
	// 	c.Active = false
	// 	log.Println("Marking consumer as inactive:", c.Callback)
	// }
	if c.FailureCount > 3 {
		c.Active = false
		log.Println("Marking consumer as inactive:", c.Callback)
	}
}

func (c *Consumer) ResetFailures() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.FailureCount = 0
	c.LastSeen = time.Now()
	c.Active = true
}

func (c *Consumer) IsActive() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Active
}

// GetActiveConsumers returns all active consumers for a topic
func (cm *ConsumerManager) GetActiveConsumers(topic string) []*Consumer {
	// Since its Get request, use read lock for concurrent access
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var active []*Consumer
	for _, c := range cm.consumers {
		// mutexes only protect the specific data structure
		// they're embedded in, not nested or referenced data structures.
		// Thus Lock the consumer while accessing its fields
		// Use read lock since we're only reading consumer fields
		c.mu.RLock()
		if c.Active && c.Topics[topic] {
			active = append(active, c)
		}
		c.mu.RUnlock()
	}
	return active
}

// MarkInactive marks a consumer as inactive
func (cm *ConsumerManager) MarkInactive(id string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if c, ok := cm.consumers[id]; ok {
		c.mu.Lock() // Write lock since we're modifying Active field
		c.Active = false
		c.mu.Unlock()
	}
}

// UpdateHeartbeat updates consumer's last seen time
func (cm *ConsumerManager) UpdateHeartbeat(consumerID string) bool {
	cm.mu.RLock()
	consumer, exists := cm.consumers[consumerID]
	cm.mu.RUnlock()

	if !exists {
		return false
	}

	consumer.mu.Lock()
	consumer.LastSeen = time.Now()
	if !consumer.Active {
		consumer.Active = true // Reactivate if updating heartbeat
	}
	consumer.mu.Unlock()

	return true
}
