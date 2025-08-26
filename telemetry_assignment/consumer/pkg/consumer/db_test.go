package consumer

import (
	"testing"
	"time"
)

func TestNewDBService(t *testing.T) {
	// Test with invalid DSN (should fail)
	t.Run("InvalidDSN", func(t *testing.T) {
		_, err := NewDBService("invalid_dsn")
		if err == nil {
			t.Error("Expected error for invalid DSN, got nil")
		}
	})

	// Test with valid DSN format but non-existent database
	t.Run("ValidDSNFormat", func(t *testing.T) {
		// This will create a connection but ping will likely fail
		dsn := "user:pass@tcp(localhost:3306)/nonexistent"
		db, err := NewDBService(dsn)

		// Connection creation might succeed, but ping should fail
		// We're testing that the function handles the error gracefully
		if err != nil {
			// This is expected if MySQL is not running
			t.Logf("Expected error when MySQL is not available: %v", err)
		} else {
			// If it succeeds (MySQL is running), clean up
			if db != nil && db.DB != nil {
				db.DB.Close()
			}
		}
	})
}

func TestStoreBatch(t *testing.T) {
	// Create a mock DBService for testing
	// Note: This test requires a real database connection for full testing
	t.Run("EmptyBatch", func(t *testing.T) {
		// We can't easily test this without a real DB connection
		// This is a placeholder for when you have a test database
		t.Skip("Skipping database test - requires test database setup")

		// Example of how you would test with a real DB:
		// db, err := NewDBService("test_user:test_pass@tcp(localhost:3306)/test_db")
		// if err != nil {
		//     t.Skip("Test database not available")
		// }
		// defer db.DB.Close()
		//
		// err = db.StoreBatch([]consumerMessage{})
		// if err != nil {
		//     t.Errorf("StoreBatch failed for empty batch: %v", err)
		// }
	})

	t.Run("ValidMessages", func(t *testing.T) {
		t.Skip("Skipping database test - requires test database setup")

		// Example test data
		messages := []consumerMessage{
			{
				ID:        "test-id-1",
				Timestamp: time.Now(),
				Payload: Message{
					Timestamp:  time.Now(),
					MetricName: "gpu_utilization",
					GPUId:      "GPU-001",
					Device:     "0",
					UUID:       "test-uuid",
					ModelName:  "RTX-4090",
					Hostname:   "test-host",
					Container:  "test-container",
					Pod:        "test-pod",
					Namespace:  "default",
					Value:      85.5,
					LabelsRaw:  `{"job":"test"}`,
				},
			},
		}

		// This would test with a real database:
		// err := db.StoreBatch(messages)
		// if err != nil {
		//     t.Errorf("StoreBatch failed: %v", err)
		// }
		_ = messages // Silence unused variable warning
	})
}

// Test helper function to create mock telemetry data
func createMockTelemetryMessage(gpuId string, value float64) consumerMessage {
	return consumerMessage{
		ID:        "test-id-" + gpuId,
		Timestamp: time.Now(),
		Payload: Message{
			Timestamp:  time.Now(),
			MetricName: "gpu_utilization",
			GPUId:      gpuId,
			Device:     "0",
			UUID:       "test-uuid-" + gpuId,
			ModelName:  "RTX-4090",
			Hostname:   "test-host",
			Container:  "test-container",
			Pod:        "test-pod",
			Namespace:  "default",
			Value:      value,
			LabelsRaw:  `{"job":"test"}`,
		},
	}
}

func TestCreateMockTelemetryMessage(t *testing.T) {
	// Test the helper function
	t.Run("CreateMockMessage", func(t *testing.T) {
		msg := createMockTelemetryMessage("GPU-001", 75.5)

		if msg.Payload.GPUId != "GPU-001" {
			t.Errorf("Expected GPU-001, got %s", msg.Payload.GPUId)
		}
		if msg.Payload.Value != 75.5 {
			t.Errorf("Expected 75.5, got %f", msg.Payload.Value)
		}
		if msg.Payload.MetricName != "gpu_utilization" {
			t.Errorf("Expected gpu_utilization, got %s", msg.Payload.MetricName)
		}
		if msg.ID != "test-id-GPU-001" {
			t.Errorf("Expected test-id-GPU-001, got %s", msg.ID)
		}
	})
}
