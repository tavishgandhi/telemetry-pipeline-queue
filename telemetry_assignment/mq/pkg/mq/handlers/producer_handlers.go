package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/tavishgandhi/mq/pkg/mq/broker"
	"github.com/tavishgandhi/mq/pkg/mq/services"

	"github.com/google/uuid"
)

// TelemetryMessage represents the expected telemetry data structure from producers
type TelemetryMessage struct {
	Timestamp  time.Time `json:"timestamp"`
	MetricName string    `json:"metric_name"`
	GPUId      string    `json:"gpu_id"`
	Device     string    `json:"device"`
	UUID       string    `json:"uuid"`
	ModelName  string    `json:"model_name"`
	Hostname   string    `json:"hostname"`
	Container  string    `json:"container"`
	Pod        string    `json:"pod"`
	Namespace  string    `json:"namespace"`
	Value      float64   `json:"value"`
	LabelsRaw  string    `json:"labels_raw"`
}

type publishRequest TelemetryMessage

type publishResponse struct {
	MessageID string `json:"message_id"`
	Topic     string `json:"topic"`
}

func PublishHandler(b *broker.Broker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// URL: /publish/{topic}
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/publish/"), "/")
		if len(parts) == 0 || parts[0] == "" {
			http.Error(w, "topic required", http.StatusBadRequest)
			return
		}
		topicName := parts[0]

		var req publishRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		log.Printf("Telemetry message received for topic %s: metric=%s, device=%s, value=%f",
			topicName, req.MetricName, req.Device, req.Value)

		msg := &services.Message{
			ID:        uuid.New().String(),
			Timestamp: req.Timestamp,
			Payload:   req, // Contains structured telemetry data
		}

		b.TopicMgr.AddMessage(topicName, msg)

		writeJSON(w, http.StatusOK, publishResponse{
			MessageID: msg.ID,
			Topic:     topicName,
		})
	}
}
