package services

import (
	"log"
	"sync"
)

type Topic struct {
	Name       string
	Queue      chan *Message // buffered channel instead of slice
	Consumers  []*Consumer
	RoundRobin int
	Batches    map[string]*Batch
	mu         sync.RWMutex
}

type TopicManager struct {
	Topics map[string]*Topic
	mu     sync.RWMutex
}

func NewTopicManager() *TopicManager {
	return &TopicManager{
		Topics: make(map[string]*Topic),
	}
}

func (tm *TopicManager) GetAllTopics() []*Topic {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	topics := make([]*Topic, 0, len(tm.Topics))
	for _, t := range tm.Topics {
		topics = append(topics, t)
	}
	return topics
}

func (t *Topic) nextActiveConsumer() *Consumer {
	lenCons := len(t.Consumers)
	for i := 0; i < lenCons; i++ {
		idx := (t.RoundRobin + i) % lenCons
		c := t.Consumers[idx]
		if c.IsActive() {
			t.RoundRobin = (idx + 1) % lenCons
			return c
		}
	}
	return nil
}

func (tm *TopicManager) GetTopic(name string) *Topic {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.Topics[name]
}

func (tm *TopicManager) GetOrCreateTopic(name string) *Topic {
	// Try with read lock first
	tm.mu.RLock()
	topic, exists := tm.Topics[name]
	tm.mu.RUnlock()

	if exists {
		return topic
	}

	// Need to create
	tm.mu.Lock()
	defer tm.mu.Unlock()

	topic, exists = tm.Topics[name]
	if !exists {
		// Channel buffer capacity decision:
		// ~17 msg/sec at peak → 1000 msgs/minute → safe to buffer a few minutes worth
		// Choose 5000 (≈ 5 minutes buffer) so producers don't block often.
		topic = &Topic{
			Name:    name,
			Queue:   make(chan *Message, 5000),
			Batches: make(map[string]*Batch),
		}
		tm.Topics[name] = topic
	}
	return topic
}

// AddConsumer safely adds a consumer to this topic
func (t *Topic) AddConsumer(c *Consumer) {
	log.Println("Adding consumer", c.ID, "to topic", t.Name)
	t.mu.Lock()
	defer t.mu.Unlock()

	// avoid duplicates
	for _, existing := range t.Consumers {
		if existing.ID == c.ID {
			return
		}
	}
	t.Consumers = append(t.Consumers, c)
}

// AddMessage adds a message to a topic queue
func (tm *TopicManager) AddMessage(topicName string, msg *Message) {
	topic := tm.GetOrCreateTopic(topicName)

	select {
	case topic.Queue <- msg:
		log.Println("Message enqueued to topic:", topicName)
		// successfully enqueued
	default:
		// Overflow handling:
		// With 5000 buffer and ~17 msg/sec, overflow only if consumers are completely stuck for ~5 minutes.
		// Strategy: drop oldest message (non-blocking), then enqueue new one.
		select {
		case <-topic.Queue: // remove one old
			topic.Queue <- msg
		default:
			// if even drop fails, just skip (queue is stuck)
		}
	}
}
