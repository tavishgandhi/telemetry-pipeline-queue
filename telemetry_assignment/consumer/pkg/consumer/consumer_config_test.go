package consumer

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Test with default values (no environment variables set)
	t.Run("DefaultValues", func(t *testing.T) {
		// Clear environment variables
		os.Unsetenv("MYSQL_DSN")
		os.Unsetenv("MQ_URL")
		os.Unsetenv("CALLBACK_ADDR")
		os.Unsetenv("PORT")

		config := LoadConfig()

		expectedDefaults := ConsumerConfig{
			MQURL:       "http://localhost:8080",
			CallbackURL: "http://localhost:9000/callback",
			DBURL:       "user:pass@tcp(localhost:3306)/gpu",
			Port:        "9000",
		}

		if config.MQURL != expectedDefaults.MQURL {
			t.Errorf("Expected MQURL %s, got %s", expectedDefaults.MQURL, config.MQURL)
		}
		if config.CallbackURL != expectedDefaults.CallbackURL {
			t.Errorf("Expected CallbackURL %s, got %s", expectedDefaults.CallbackURL, config.CallbackURL)
		}
		if config.DBURL != expectedDefaults.DBURL {
			t.Errorf("Expected DBURL %s, got %s", expectedDefaults.DBURL, config.DBURL)
		}
		if config.Port != expectedDefaults.Port {
			t.Errorf("Expected Port %s, got %s", expectedDefaults.Port, config.Port)
		}
	})

	// Test with environment variables set
	t.Run("EnvironmentVariables", func(t *testing.T) {
		// Set environment variables
		os.Setenv("MYSQL_DSN", "testuser:testpass@tcp(testhost:3306)/testdb")
		os.Setenv("MQ_URL", "http://test-mq:8080")
		os.Setenv("CALLBACK_ADDR", "http://test-consumer:9090/callback")
		os.Setenv("PORT", "9090")

		config := LoadConfig()

		if config.MQURL != "http://test-mq:8080" {
			t.Errorf("Expected MQURL from env var, got %s", config.MQURL)
		}
		if config.CallbackURL != "http://test-consumer:9090/callback" {
			t.Errorf("Expected CallbackURL from env var, got %s", config.CallbackURL)
		}
		if config.DBURL != "testuser:testpass@tcp(testhost:3306)/testdb" {
			t.Errorf("Expected DBURL from env var, got %s", config.DBURL)
		}
		if config.Port != "9090" {
			t.Errorf("Expected Port from env var, got %s", config.Port)
		}

		// Clean up
		os.Unsetenv("MYSQL_DSN")
		os.Unsetenv("MQ_URL")
		os.Unsetenv("CALLBACK_ADDR")
		os.Unsetenv("PORT")
	})
}

func TestGetEnv(t *testing.T) {
	// Test with existing environment variable
	t.Run("ExistingEnvVar", func(t *testing.T) {
		os.Setenv("TEST_VAR", "test_value")
		result := getEnv("TEST_VAR", "default_value")
		if result != "test_value" {
			t.Errorf("Expected test_value, got %s", result)
		}
		os.Unsetenv("TEST_VAR")
	})

	// Test with non-existing environment variable (should return default)
	t.Run("NonExistingEnvVar", func(t *testing.T) {
		os.Unsetenv("NON_EXISTING_VAR")
		result := getEnv("NON_EXISTING_VAR", "default_value")
		if result != "default_value" {
			t.Errorf("Expected default_value, got %s", result)
		}
	})

	// Test with empty environment variable (should return default)
	t.Run("EmptyEnvVar", func(t *testing.T) {
		os.Setenv("EMPTY_VAR", "")
		result := getEnv("EMPTY_VAR", "default_value")
		if result != "default_value" {
			t.Errorf("Expected default_value for empty env var, got %s", result)
		}
		os.Unsetenv("EMPTY_VAR")
	})
}
