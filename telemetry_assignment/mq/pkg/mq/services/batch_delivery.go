package services

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type DeliveryTask struct {
	Topic    *Topic
	Batch    *Batch
	Consumer *Consumer
}

type BatchDeliveryService struct {
	TopicMgr     *TopicManager
	Interval     time.Duration
	RetryTimeout time.Duration
	taskQueue    chan DeliveryTask
	httpClient   *http.Client
}

// NewBatchDeliveryService with worker pool
func NewBatchDeliveryService(topicMgr *TopicManager, interval, retry time.Duration, workers int) *BatchDeliveryService {
	bd := &BatchDeliveryService{
		TopicMgr:     topicMgr,
		Interval:     interval,
		RetryTimeout: retry,
		taskQueue:    make(chan DeliveryTask, 1000),
		httpClient:   &http.Client{Timeout: 5 * time.Second}, // simple pooled client
	}
	bd.startWorkers(workers) // The workers listen on the taskQueue
	return bd
}

func (bd *BatchDeliveryService) Run(ctx context.Context) {
	ticker := time.NewTicker(bd.Interval)
	defer ticker.Stop()
	log.Println("Batch delivery service started...")
	for {
		select {
		case <-ctx.Done():
			close(bd.taskQueue)
			return
		case <-ticker.C:
			bd.deliverBatches()
		}
	}
}

// Scan topics and enqueue tasks
func (bd *BatchDeliveryService) deliverBatches() {
	now := time.Now()

	for _, topic := range bd.TopicMgr.GetAllTopics() {
		topic.mu.Lock()

		for _, batch := range topic.Batches {
			if batch.Acked {
				delete(topic.Batches, batch.ID)
				continue
			}
			if now.Before(batch.VisibilityTimeout) || batch.ReservedBy != "" {
				continue
			}

			consumer := topic.nextActiveConsumer()
			if consumer == nil {
				log.Println("No active consumer for topic:", topic.Name)
				batch.VisibilityTimeout = now.Add(bd.RetryTimeout)
				continue
			}

			log.Println("Reserving batch", batch.ID, "for consumer", consumer.ID, "on topic", topic.Name)
			batch.Reserve(consumer.ID, bd.RetryTimeout)

			select {
			case bd.taskQueue <- DeliveryTask{Topic: topic, Batch: batch, Consumer: consumer}:
			default:
				// queue full → release reservation
				batch.ClearReservation()
				topic.mu.Unlock()
				return
			}
		}
		topic.mu.Unlock()
	}
}

func (bd *BatchDeliveryService) startWorkers(workerCount int) {
	for i := 0; i < workerCount; i++ {
		go func() {
			for task := range bd.taskQueue {
				log.Println("Worker processing batch", task.Batch.ID, "for consumer", task.Consumer.ID)
				bd.deliverToConsumer(task)
			}
		}()
	}
}

func (bd *BatchDeliveryService) deliverToConsumer(task DeliveryTask) {
	if !task.Consumer.IsActive() {
		task.Batch.ClearReservation()
		return
	}

	// Create a comprehensive payload with batch metadata
	payload := struct {
		BatchID  string     `json:"batch_id"`
		Topic    string     `json:"topic"`
		Messages []*Message `json:"messages"`
	}{
		BatchID:  task.Batch.ID,
		Topic:    task.Batch.Topic,
		Messages: task.Batch.Messages,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Failed to marshal payload for batch %s: %v", task.Batch.ID, err)
		task.Batch.ClearReservation()
		return
	}

	req, err := http.NewRequest(http.MethodPost, task.Consumer.Callback, bytes.NewReader(payloadBytes))
	if err != nil {
		log.Printf("Failed to create request for consumer %s: %v", task.Consumer.ID, err)
		task.Batch.ClearReservation()
		return
	}
	req.Header.Set("Content-Type", "application/json")

	log.Printf("Delivering batch %s (topic: %s, %d messages) to consumer %s at %s",
		task.Batch.ID, task.Batch.Topic, len(task.Batch.Messages), task.Consumer.ID, task.Consumer.Callback)

	resp, err := bd.httpClient.Do(req)
	if err != nil {
		log.Printf("HTTP request failed for consumer %s, batch %s: %v", task.Consumer.ID, task.Batch.ID, err)
		task.Consumer.IncrementFailure()
		task.Batch.ClearReservation()
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("Consumer %s returned non-success status %d for batch %s", task.Consumer.ID, resp.StatusCode, task.Batch.ID)
		task.Consumer.IncrementFailure()
		task.Batch.ClearReservation()
		return
	}

	log.Printf("Successfully delivered batch %s to consumer %s", task.Batch.ID, task.Consumer.ID)
	task.Consumer.ResetFailures()
	// ack will be handled separately via HandleAck()
}

func (bd *BatchDeliveryService) HandleAck(topicName, batchID string) {
	topic := bd.TopicMgr.GetTopic(topicName)
	if topic == nil {
		return
	}
	topic.mu.Lock()
	defer topic.mu.Unlock()

	if batch, ok := topic.Batches[batchID]; ok {
		log.Println("Handling ack for batch", batchID, "on topic", topicName)
		batch.MarkAcked()
		delete(topic.Batches, batchID)
	}
}
