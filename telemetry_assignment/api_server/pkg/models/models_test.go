package models

import (
	"testing"
	"time"
)

func TestGPUStruct(t *testing.T) {
	t.Run("CreateGPU", func(t *testing.T) {
		now := time.Now()

		gpu := GPU{
			ID:                 "GPU-001",
			Device:             "/dev/nvidia0",
			UUID:               "test-uuid-123",
			ModelName:          "Tesla V100",
			Hostname:           "worker-node-1",
			ProcessedTimestamp: now,
		}

		// Test field values
		if gpu.ID != "GPU-001" {
			t.Errorf("Expected ID 'GPU-001', got '%s'", gpu.ID)
		}
		if gpu.Device != "/dev/nvidia0" {
			t.Errorf("Expected Device '/dev/nvidia0', got '%s'", gpu.Device)
		}
		if gpu.UUID != "test-uuid-123" {
			t.Errorf("Expected UUID 'test-uuid-123', got '%s'", gpu.UUID)
		}
		if gpu.ModelName != "Tesla V100" {
			t.Errorf("Expected ModelName 'Tesla V100', got '%s'", gpu.ModelName)
		}
		if gpu.Hostname != "worker-node-1" {
			t.Errorf("Expected Hostname 'worker-node-1', got '%s'", gpu.Hostname)
		}
		if gpu.ProcessedTimestamp.IsZero() {
			t.Error("Expected ProcessedTimestamp to be set")
		}
	})

	t.Run("EmptyGPU", func(t *testing.T) {
		gpu := GPU{}

		// Test that empty struct has zero values
		if gpu.ID != "" {
			t.Errorf("Expected empty ID, got '%s'", gpu.ID)
		}
		if gpu.Device != "" {
			t.Errorf("Expected empty Device, got '%s'", gpu.Device)
		}
		if !gpu.ProcessedTimestamp.IsZero() {
			t.Error("Expected ProcessedTimestamp to be zero")
		}
	})
}

func TestTelemetryStruct(t *testing.T) {
	t.Run("CreateTelemetry", func(t *testing.T) {
		now := time.Now()

		telemetry := Telemetry{
			ID:                 1,
			Timestamp:          now,
			MetricName:         "gpu_utilization",
			GpuID:              "GPU-001",
			Device:             "/dev/nvidia0",
			UUID:               "test-uuid-123",
			ModelName:          "Tesla V100",
			Hostname:           "worker-node-1",
			Container:          "ml-training",
			Pod:                "training-pod-1",
			Namespace:          "ml-namespace",
			Value:              85.5,
			LabelsRaw:          `{"job":"training"}`,
			ProcessedTimestamp: now,
		}

		// Test all fields
		if telemetry.ID != 1 {
			t.Errorf("Expected ID 1, got %d", telemetry.ID)
		}
		if telemetry.MetricName != "gpu_utilization" {
			t.Errorf("Expected MetricName 'gpu_utilization', got '%s'", telemetry.MetricName)
		}
		if telemetry.GpuID != "GPU-001" {
			t.Errorf("Expected GpuID 'GPU-001', got '%s'", telemetry.GpuID)
		}
		if telemetry.Device != "/dev/nvidia0" {
			t.Errorf("Expected Device '/dev/nvidia0', got '%s'", telemetry.Device)
		}
		if telemetry.UUID != "test-uuid-123" {
			t.Errorf("Expected UUID 'test-uuid-123', got '%s'", telemetry.UUID)
		}
		if telemetry.ModelName != "Tesla V100" {
			t.Errorf("Expected ModelName 'Tesla V100', got '%s'", telemetry.ModelName)
		}
		if telemetry.Hostname != "worker-node-1" {
			t.Errorf("Expected Hostname 'worker-node-1', got '%s'", telemetry.Hostname)
		}
		if telemetry.Container != "ml-training" {
			t.Errorf("Expected Container 'ml-training', got '%s'", telemetry.Container)
		}
		if telemetry.Pod != "training-pod-1" {
			t.Errorf("Expected Pod 'training-pod-1', got '%s'", telemetry.Pod)
		}
		if telemetry.Namespace != "ml-namespace" {
			t.Errorf("Expected Namespace 'ml-namespace', got '%s'", telemetry.Namespace)
		}
		if telemetry.Value != 85.5 {
			t.Errorf("Expected Value 85.5, got %f", telemetry.Value)
		}
		if telemetry.LabelsRaw != `{"job":"training"}` {
			t.Errorf("Expected LabelsRaw JSON, got '%s'", telemetry.LabelsRaw)
		}
		if telemetry.Timestamp.IsZero() {
			t.Error("Expected Timestamp to be set")
		}
		if telemetry.ProcessedTimestamp.IsZero() {
			t.Error("Expected ProcessedTimestamp to be set")
		}
	})

	t.Run("EmptyTelemetry", func(t *testing.T) {
		telemetry := Telemetry{}

		// Test that empty struct has zero values
		if telemetry.ID != 0 {
			t.Errorf("Expected ID 0, got %d", telemetry.ID)
		}
		if telemetry.MetricName != "" {
			t.Errorf("Expected empty MetricName, got '%s'", telemetry.MetricName)
		}
		if telemetry.Value != 0 {
			t.Errorf("Expected Value 0, got %f", telemetry.Value)
		}
		if !telemetry.Timestamp.IsZero() {
			t.Error("Expected Timestamp to be zero")
		}
	})
}

func TestErrorResponseStruct(t *testing.T) {
	t.Run("CreateErrorResponse", func(t *testing.T) {
		errorResp := ErrorResponse{
			Error: "Something went wrong",
		}

		if errorResp.Error != "Something went wrong" {
			t.Errorf("Expected Error 'Something went wrong', got '%s'", errorResp.Error)
		}
	})

	t.Run("EmptyErrorResponse", func(t *testing.T) {
		errorResp := ErrorResponse{}

		if errorResp.Error != "" {
			t.Errorf("Expected empty Error, got '%s'", errorResp.Error)
		}
	})
}

func TestTelemetryQueryParamsStruct(t *testing.T) {
	t.Run("CreateTelemetryQueryParams", func(t *testing.T) {
		startTime := time.Now().Add(-24 * time.Hour)
		endTime := time.Now()

		params := TelemetryQueryParams{
			StartTime: &startTime,
			EndTime:   &endTime,
		}

		if params.StartTime == nil {
			t.Error("Expected StartTime to be set")
		}
		if params.EndTime == nil {
			t.Error("Expected EndTime to be set")
		}
		if params.StartTime.After(*params.EndTime) {
			t.Error("StartTime should be before EndTime")
		}
	})

	t.Run("EmptyTelemetryQueryParams", func(t *testing.T) {
		params := TelemetryQueryParams{}

		if params.StartTime != nil {
			t.Error("Expected StartTime to be nil")
		}
		if params.EndTime != nil {
			t.Error("Expected EndTime to be nil")
		}
	})

	t.Run("NilTimePointers", func(t *testing.T) {
		params := TelemetryQueryParams{
			StartTime: nil,
			EndTime:   nil,
		}

		if params.StartTime != nil {
			t.Error("Expected StartTime to be nil")
		}
		if params.EndTime != nil {
			t.Error("Expected EndTime to be nil")
		}
	})
}

// Test helper functions for creating test data
func TestCreateTestGPU(t *testing.T) {
	t.Run("HelperFunction", func(t *testing.T) {
		gpu := createTestGPU("GPU-999", "RTX-4090", "test-host")

		if gpu.ID != "GPU-999" {
			t.Errorf("Expected ID 'GPU-999', got '%s'", gpu.ID)
		}
		if gpu.ModelName != "RTX-4090" {
			t.Errorf("Expected ModelName 'RTX-4090', got '%s'", gpu.ModelName)
		}
		if gpu.Hostname != "test-host" {
			t.Errorf("Expected Hostname 'test-host', got '%s'", gpu.Hostname)
		}
		if gpu.Device == "" {
			t.Error("Expected Device to be set")
		}
		if gpu.UUID == "" {
			t.Error("Expected UUID to be set")
		}
	})
}

func TestCreateTestTelemetry(t *testing.T) {
	t.Run("HelperFunction", func(t *testing.T) {
		telemetry := createTestTelemetry(1, "GPU-555", "memory_usage", 2048.0)

		if telemetry.ID != 1 {
			t.Errorf("Expected ID 1, got %d", telemetry.ID)
		}
		if telemetry.GpuID != "GPU-555" {
			t.Errorf("Expected GpuID 'GPU-555', got '%s'", telemetry.GpuID)
		}
		if telemetry.MetricName != "memory_usage" {
			t.Errorf("Expected MetricName 'memory_usage', got '%s'", telemetry.MetricName)
		}
		if telemetry.Value != 2048.0 {
			t.Errorf("Expected Value 2048.0, got %f", telemetry.Value)
		}
	})
}

// Helper functions for creating test data
func createTestGPU(id, modelName, hostname string) GPU {
	return GPU{
		ID:                 id,
		Device:             "/dev/nvidia0",
		UUID:               "test-uuid-" + id,
		ModelName:          modelName,
		Hostname:           hostname,
		ProcessedTimestamp: time.Now(),
	}
}

func createTestTelemetry(id int, gpuID, metricName string, value float64) Telemetry {
	return Telemetry{
		ID:                 id,
		Timestamp:          time.Now(),
		MetricName:         metricName,
		GpuID:              gpuID,
		Device:             "/dev/nvidia0",
		UUID:               "test-uuid",
		ModelName:          "Test-GPU",
		Hostname:           "test-host",
		Container:          "test-container",
		Pod:                "test-pod",
		Namespace:          "test-namespace",
		Value:              value,
		LabelsRaw:          `{"test":"true"}`,
		ProcessedTimestamp: time.Now(),
	}
}
