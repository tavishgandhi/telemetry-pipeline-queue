package producer

import (
	"testing"
)

func TestNewPublisher(t *testing.T) {
	publisher := NewPublisher("http://localhost:8080", "test-topic")

	if publisher.MQEndpoint != "http://localhost:8080" {
		t.Errorf("Expected MQEndpoint 'http://localhost:8080', got '%s'", publisher.MQEndpoint)
	}
	if publisher.Topic != "test-topic" {
		t.Errorf("Expected Topic 'test-topic', got '%s'", publisher.Topic)
	}
	if publisher.Client == nil {
		t.Error("Expected Client to be initialized, got nil")
	}
}
