package producer

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file for testing
	configContent := `{
		"streamer_id": "test-producer",
		"csv_file": "test.csv",
		"mq_endpoint": "http://localhost:8080",
		"interval": "2s",
		"topic": "test-topic"
	}`

	tmpFile, err := os.CreateTemp("", "test_config_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Test loading config
	cfg, interval, err := LoadConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	// Verify config values
	if cfg.StreamerID != "test-producer" {
		t.Errorf("Expected StreamerID 'test-producer', got '%s'", cfg.StreamerID)
	}
	if cfg.MQEndpoint != "http://localhost:8080" {
		t.Errorf("Expected MQEndpoint 'http://localhost:8080', got '%s'", cfg.MQEndpoint)
	}
	if interval != 2*time.Second {
		t.Errorf("Expected interval 2s, got %v", interval)
	}
}

func TestLoadConfigWithEnvOverride(t *testing.T) {
	// Set environment variable
	os.Setenv("MQ_ENDPOINT", "http://env-mq:9090")
	defer os.Unsetenv("MQ_ENDPOINT")

	// Create a temporary config file
	configContent := `{
		"streamer_id": "test-producer",
		"csv_file": "test.csv",
		"mq_endpoint": "http://localhost:8080",
		"interval": "1s",
		"topic": "test-topic"
	}`

	tmpFile, err := os.CreateTemp("", "test_config_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Test loading config with env override
	cfg, _, err := LoadConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	// Verify env variable overrode config file
	if cfg.MQEndpoint != "http://env-mq:9090" {
		t.Errorf("Expected MQEndpoint 'http://env-mq:9090', got '%s'", cfg.MQEndpoint)
	}
}

func TestLoadConfigInvalidInterval(t *testing.T) {
	// Create config with invalid interval
	configContent := `{
		"streamer_id": "test-producer",
		"csv_file": "test.csv",
		"mq_endpoint": "http://localhost:8080",
		"interval": "invalid-duration",
		"topic": "test-topic"
	}`

	tmpFile, err := os.CreateTemp("", "test_config_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Test should fail with invalid interval
	_, _, err = LoadConfig(tmpFile.Name())
	if err == nil {
		t.Error("Expected error for invalid interval, got nil")
	}
}
