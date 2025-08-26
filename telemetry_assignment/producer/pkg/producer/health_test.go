package producer

import (
	"testing"
)

func TestNewHealthChecker(t *testing.T) {
	health := NewHealthChecker("http://localhost:8080")

	if health.MQEndpoint != "http://localhost:8080" {
		t.Errorf("Expected MQEndpoint 'http://localhost:8080', got '%s'", health.MQEndpoint)
	}
	if health.MaxFails != 3 {
		t.Errorf("Expected MaxFails 3, got %d", health.MaxFails)
	}
	if health.Client == nil {
		t.Error("Expected Client to be initialized, got nil")
	}
	if health.FailCount != 0 {
		t.Errorf("Expected initial FailCount 0, got %d", health.FailCount)
	}
}
