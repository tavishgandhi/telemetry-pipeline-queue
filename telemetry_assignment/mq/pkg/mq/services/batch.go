package services

import (
	"sync"
	"time"
)

type Batch struct {
	ID                string
	Messages          []*Message
	Topic             string
	Acked             bool
	CreatedAt         time.Time
	VisibilityTimeout time.Time
	ReservedBy        string // consumer ID
	mu                sync.Mutex
}

func (b *Batch) MarkAcked() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Acked = true
}

func (b *Batch) Reserve(consumerID string, retryAfter time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ReservedBy = consumerID
	// The VisibilityTimeout ensures that batch won't be visible until the timeout
	// Essentially, it gives the consumer some time to process before it can be retried
	b.VisibilityTimeout = time.Now().Add(retryAfter)
}

func (b *Batch) ClearReservation() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ReservedBy = ""
}
