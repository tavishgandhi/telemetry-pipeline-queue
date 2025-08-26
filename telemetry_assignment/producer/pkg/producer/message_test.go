package producer

import (
	"testing"
	"time"
)

func TestMessage(t *testing.T) {
	msg := Message{
		Timestamp:  time.Now(),
		MetricName: "gpu_utilization",
		GPUId:      "gpu-0",
		Device:     "Tesla V100",
		UUID:       "test-uuid",
		ModelName:  "Tesla V100-SXM2-16GB",
		Hostname:   "worker-1",
		Container:  "gpu-container",
		Pod:        "gpu-pod",
		Namespace:  "default",
		Value:      75.5,
		LabelsRaw:  "test=label",
	}

	// Test that message fields are set correctly
	if msg.MetricName != "gpu_utilization" {
		t.Errorf("Expected MetricName 'gpu_utilization', got '%s'", msg.MetricName)
	}
	if msg.GPUId != "gpu-0" {
		t.Errorf("Expected GPUId 'gpu-0', got '%s'", msg.GPUId)
	}
	if msg.Value != 75.5 {
		t.Errorf("Expected Value 75.5, got %f", msg.Value)
	}
}
