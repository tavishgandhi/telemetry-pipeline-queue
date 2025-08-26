package services

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
)

type BatchCreator struct {
	TopicMgr  *TopicManager
	BatchSize int
	Interval  time.Duration
}

func (bc *BatchCreator) Run(ctx context.Context) {
	log.Println("Batch creator started...")
	ticker := time.NewTicker(bc.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			bc.createBatches()
		}
	}
}

func (bc *BatchCreator) createBatches() {
	for _, topic := range bc.TopicMgr.GetAllTopics() {
		for {
			msgs := make([]*Message, 0, bc.BatchSize)

			// Drain up to BatchSize messages
			for i := 0; i < bc.BatchSize; i++ {
				select {
				case msg := <-topic.Queue:
					msgs = append(msgs, msg)
				default:
					// no more messages in channel
					break
				}
			}

			if len(msgs) == 0 {
				// No messages to form a batch
				break
			}
			log.Println("Formed batch of size", len(msgs), "for topic", topic.Name)
			batch := &Batch{
				ID:                uuid.New().String(),
				Messages:          msgs,
				Topic:             topic.Name,
				VisibilityTimeout: time.Now(),
				Acked:             false,
				CreatedAt:         time.Now(),
			}

			topic.mu.Lock()
			if topic.Batches == nil {
				topic.Batches = make(map[string]*Batch)
			}
			topic.Batches[batch.ID] = batch
			topic.mu.Unlock()
		}
	}
}
