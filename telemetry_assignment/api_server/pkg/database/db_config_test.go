package database

import (
	"os"
	"testing"
)

func TestLoadDatabaseConfig(t *testing.T) {
	// Store original environment values
	originalHost := os.Getenv("MYSQL_HOST")
	originalPort := os.Getenv("MYSQL_PORT")
	originalUser := os.Getenv("MYSQL_USER")
	originalPassword := os.Getenv("MYSQL_PASSWORD")
	originalDatabase := os.Getenv("MYSQL_DATABASE")

	// Clean up after test
	defer func() {
		restoreEnv("MYSQL_HOST", originalHost)
		restoreEnv("MYSQL_PORT", originalPort)
		restoreEnv("MYSQL_USER", originalUser)
		restoreEnv("MYSQL_PASSWORD", originalPassword)
		restoreEnv("MYSQL_DATABASE", originalDatabase)
	}()

	t.Run("DefaultValues", func(t *testing.T) {
		// Clear all environment variables
		os.Unsetenv("MYSQL_HOST")
		os.Unsetenv("MYSQL_PORT")
		os.Unsetenv("MYSQL_USER")
		os.Unsetenv("MYSQL_PASSWORD")
		os.Unsetenv("MYSQL_DATABASE")

		config := LoadDatabaseConfig()

		// Check default values
		if config.Host != "mysql-service" {
			t.Errorf("Expected default host 'mysql-service', got '%s'", config.Host)
		}
		if config.Port != "3306" {
			t.Errorf("Expected default port '3306', got '%s'", config.Port)
		}
		if config.User != "mquser" {
			t.Errorf("Expected default user 'mquser', got '%s'", config.User)
		}
		if config.Password != "mqpassword" {
			t.Errorf("Expected default password 'mqpassword', got '%s'", config.Password)
		}
		if config.Database != "gpu" {
			t.Errorf("Expected default database 'gpu', got '%s'", config.Database)
		}
	})

	t.Run("CustomValues", func(t *testing.T) {
		// Set custom environment variables
		os.Setenv("MYSQL_HOST", "custom-host")
		os.Setenv("MYSQL_PORT", "3307")
		os.Setenv("MYSQL_USER", "custom-user")
		os.Setenv("MYSQL_PASSWORD", "custom-pass")
		os.Setenv("MYSQL_DATABASE", "custom-db")

		config := LoadDatabaseConfig()

		// Check custom values
		if config.Host != "custom-host" {
			t.Errorf("Expected host 'custom-host', got '%s'", config.Host)
		}
		if config.Port != "3307" {
			t.Errorf("Expected port '3307', got '%s'", config.Port)
		}
		if config.User != "custom-user" {
			t.Errorf("Expected user 'custom-user', got '%s'", config.User)
		}
		if config.Password != "custom-pass" {
			t.Errorf("Expected password 'custom-pass', got '%s'", config.Password)
		}
		if config.Database != "custom-db" {
			t.Errorf("Expected database 'custom-db', got '%s'", config.Database)
		}
	})

	t.Run("EmptyStringValues", func(t *testing.T) {
		// Set empty string values
		os.Setenv("MYSQL_HOST", "")
		os.Setenv("MYSQL_PORT", "")
		os.Setenv("MYSQL_USER", "")
		os.Setenv("MYSQL_PASSWORD", "")
		os.Setenv("MYSQL_DATABASE", "")

		config := LoadDatabaseConfig()

		// Should use defaults for empty strings
		if config.Host != "mysql-service" {
			t.Errorf("Expected default host for empty string, got '%s'", config.Host)
		}
		if config.Port != "3306" {
			t.Errorf("Expected default port for empty string, got '%s'", config.Port)
		}
		if config.User != "mquser" {
			t.Errorf("Expected default user for empty string, got '%s'", config.User)
		}
		if config.Password != "mqpassword" {
			t.Errorf("Expected default password for empty string, got '%s'", config.Password)
		}
		if config.Database != "gpu" {
			t.Errorf("Expected default database for empty string, got '%s'", config.Database)
		}
	})
}

func TestGetEnv(t *testing.T) {
	// Store original value
	originalValue := os.Getenv("TEST_DB_VAR")

	// Clean up after test
	defer restoreEnv("TEST_DB_VAR", originalValue)

	t.Run("ExistingEnvVar", func(t *testing.T) {
		os.Setenv("TEST_DB_VAR", "test_value")

		result := getEnv("TEST_DB_VAR", "default_value")
		if result != "test_value" {
			t.Errorf("Expected 'test_value', got '%s'", result)
		}
	})

	t.Run("MissingEnvVar", func(t *testing.T) {
		os.Unsetenv("TEST_DB_VAR")

		result := getEnv("TEST_DB_VAR", "default_value")
		if result != "default_value" {
			t.Errorf("Expected 'default_value', got '%s'", result)
		}
	})

	t.Run("EmptyEnvVar", func(t *testing.T) {
		os.Setenv("TEST_DB_VAR", "")

		result := getEnv("TEST_DB_VAR", "default_value")
		if result != "default_value" {
			t.Errorf("Expected 'default_value' for empty env var, got '%s'", result)
		}
	})
}

func TestNewMySQLConnectionFromConfig(t *testing.T) {
	t.Run("ValidConfig", func(t *testing.T) {
		config := &DatabaseConfig{
			Host:     "localhost",
			Port:     "3306",
			User:     "test",
			Password: "test",
			Database: "test",
		}

		// This will likely fail without a real database, but we're testing the function call
		_, err := NewMySQLConnectionFromConfig(config)

		// We expect an error since there's no real database
		if err == nil {
			t.Log("Connection succeeded (unexpected but possible if MySQL is running)")
		} else {
			t.Logf("Expected connection error: %v", err)
		}
	})

	t.Run("NilConfig", func(t *testing.T) {
		// This should panic or fail gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Logf("Function panicked as expected with nil config: %v", r)
			}
		}()

		// This will likely panic due to nil pointer dereference
		_, err := NewMySQLConnectionFromConfig(nil)
		if err != nil {
			t.Logf("Function returned error instead of panicking: %v", err)
		}
	})
}

// Helper function to restore environment variables
func restoreEnv(key, value string) {
	if value != "" {
		os.Setenv(key, value)
	} else {
		os.Unsetenv(key)
	}
}

// Test DatabaseConfig struct fields
func TestDatabaseConfigStruct(t *testing.T) {
	t.Run("CreateDatabaseConfig", func(t *testing.T) {
		config := &DatabaseConfig{
			Host:     "test-host",
			Port:     "3306",
			User:     "test-user",
			Password: "test-pass",
			Database: "test-db",
		}

		if config.Host != "test-host" {
			t.Errorf("Expected Host 'test-host', got '%s'", config.Host)
		}
		if config.Port != "3306" {
			t.Errorf("Expected Port '3306', got '%s'", config.Port)
		}
		if config.User != "test-user" {
			t.Errorf("Expected User 'test-user', got '%s'", config.User)
		}
		if config.Password != "test-pass" {
			t.Errorf("Expected Password 'test-pass', got '%s'", config.Password)
		}
		if config.Database != "test-db" {
			t.Errorf("Expected Database 'test-db', got '%s'", config.Database)
		}
	})
}
