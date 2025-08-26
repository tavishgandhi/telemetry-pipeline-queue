package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/tavishgandhi/mq/pkg/mq/broker"

	"github.com/google/uuid"
)

type registerRequest struct {
	ID       string   `json:"id,omitempty"`
	Callback string   `json:"callback"`
	Topics   []string `json:"topics"`
}

type registerResponse struct {
	ID string `json:"id"`
}

func RegisterConsumerHandler(b *broker.Broker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req registerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if req.Callback == "" || len(req.Topics) == 0 {
			http.Error(w, "callback and topics required", http.StatusBadRequest)
			return
		}

		id := req.ID
		if id == "" {
			id = uuid.New().String()
		}

		consumer := b.RegisterConsumer(id, req.Callback, req.Topics)
		consumer.Active = true
		consumer.LastSeen = time.Now()

		writeJSON(w, http.StatusOK, registerResponse{ID: id})
	}
}

type ackRequest struct {
	Topic   string `json:"topic"`
	BatchID string `json:"batch_id"`
}

func AckHandler(b *broker.Broker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req ackRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if req.Topic == "" || req.BatchID == "" {
			http.Error(w, "topic and batch_id required", http.StatusBadRequest)
			return
		}

		b.Ack(req.Topic, req.BatchID)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}
