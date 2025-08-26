package services

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMessage(t *testing.T) {
	t.Run("Create message with payload", func(t *testing.T) {
		payload := map[string]interface{}{
			"metric_name": "cpu_usage",
			"value":       75.5,
		}

		msg := &Message{
			ID:        uuid.New().String(),
			Timestamp: time.Now(),
			Payload:   payload,
		}

		if msg.ID == "" {
			t.Error("Expected message to have an ID")
		}

		if msg.Payload == nil {
			t.Error("Expected message to have payload")
		}

		if msg.Timestamp.IsZero() {
			t.Error("Expected message to have timestamp")
		}

		// Verify payload content
		payloadMap := msg.Payload.(map[string]interface{})
		if payloadMap["metric_name"] != "cpu_usage" {
			t.Errorf("Expected metric_name to be 'cpu_usage', got %v", payloadMap["metric_name"])
		}

		if payloadMap["value"] != 75.5 {
			t.Errorf("Expected value to be 75.5, got %v", payloadMap["value"])
		}
	})

	t.Run("Message with nil payload", func(t *testing.T) {
		msg := &Message{
			ID:        uuid.New().String(),
			Timestamp: time.Now(),
			Payload:   nil,
		}

		if msg.ID == "" {
			t.Error("Expected message to have an ID")
		}

		if msg.Payload != nil {
			t.Error("Expected payload to be nil")
		}
	})

	t.Run("Message timestamp is recent", func(t *testing.T) {
		before := time.Now()
		msg := &Message{
			ID:        uuid.New().String(),
			Timestamp: time.Now(),
			Payload:   map[string]interface{}{"test": "data"},
		}
		after := time.Now()

		if msg.Timestamp.Before(before) || msg.Timestamp.After(after) {
			t.Error("Expected message timestamp to be between before and after test execution")
		}
	})
}
