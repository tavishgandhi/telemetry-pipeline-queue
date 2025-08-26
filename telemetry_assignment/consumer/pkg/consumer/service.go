package consumer

import "time"

// Represents the payload inside MQ message
type consumerMessage struct {
	ID        string    `json:"id"`
	Payload   Message   `json:"payload"`
	Timestamp time.Time `json:"timestamp"`
}

// Message represents the actual telemetry data point (matches producer structure)
type Message struct {
	Timestamp          time.Time `json:"timestamp"`
	MetricName         string    `json:"metric_name"`
	GPUId              string    `json:"gpu_id"`
	Device             string    `json:"device"`
	UUID               string    `json:"uuid"`
	ModelName          string    `json:"model_name"`
	Hostname           string    `json:"hostname"`
	Container          string    `json:"container"`
	Pod                string    `json:"pod"`
	Namespace          string    `json:"namespace"`
	Value              float64   `json:"value"`
	LabelsRaw          string    `json:"labels_raw"`
	ProcessedTimestamp time.Time `json:"processed_timestamp"`
}

// Service that ties DB, MQ and HTTP callback
type ConsumerService struct {
	DB           *DBService
	MQURL        string
	CallbackAddr string
}
