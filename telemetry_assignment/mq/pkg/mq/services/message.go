package services

import "time"

// Message represents a telemetry message from producers
type Message struct {
	ID        string      `json:"id"`
	Timestamp time.Time   `json:"timestamp"`
	Payload   interface{} `json:"payload"` // can be raw JSON from producer
}
