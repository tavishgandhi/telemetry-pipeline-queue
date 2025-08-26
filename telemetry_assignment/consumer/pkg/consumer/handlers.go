package consumer

import (
	"encoding/json"
	"log"
	"net/http"
)

// Endpoint to receive batch from MQ
func (c *ConsumerService) HandleCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var batch struct {
		Topic    string            `json:"topic"`
		BatchID  string            `json:"batch_id"`
		Messages []consumerMessage `json:"messages"`
	}

	if err := json.NewDecoder(r.Body).Decode(&batch); err != nil {
		log.Println("Invalid batch payload:", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	log.Println("Received batch:", batch.BatchID, " with ", len(batch.Messages), "messages")

	// Debug: Log the first message to see field values
	if len(batch.Messages) > 0 {
		log.Printf("First message content: %+v", batch.Messages[0])
	}

	if len(batch.Messages) == 0 {
		log.Println("Warning: Received batch with no messages")
		w.WriteHeader(http.StatusOK)
		return
	}

	if err := c.DB.StoreBatch(batch.Messages); err != nil {
		log.Println("Failed to store batch:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	log.Println("Successfully stored", len(batch.Messages), "messages to database")

	// Acknowledge MQ asynchronously
	go c.AckMQ(batch.Topic, batch.BatchID)

	w.WriteHeader(http.StatusOK)
}

// Simple health endpoint
func (c *ConsumerService) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}
