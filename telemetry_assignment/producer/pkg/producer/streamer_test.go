package producer

import (
	"testing"
	"time"
)

func TestNewStreamer(t *testing.T) {
	streamer := NewStreamer("test-id", "test.csv", "http://localhost:8080", "test-topic", time.Second)

	if streamer.ID != "test-id" {
		t.Errorf("Expected ID 'test-id', got '%s'", streamer.ID)
	}
	if streamer.SourceFile != "test.csv" {
		t.Errorf("Expected SourceFile 'test.csv', got '%s'", streamer.SourceFile)
	}
	if streamer.Interval != time.Second {
		t.Errorf("Expected Interval 1s, got %v", streamer.Interval)
	}
	if streamer.Publisher == nil {
		t.Error("Expected Publisher to be initialized, got nil")
	}
	if streamer.Health == nil {
		t.Error("Expected Health to be initialized, got nil")
	}
}
