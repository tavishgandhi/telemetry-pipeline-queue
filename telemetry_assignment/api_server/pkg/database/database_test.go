package database

import (
	"testing"
)

func TestNewMySQLConnection(t *testing.T) {
	t.Run("InvalidConnection", func(t *testing.T) {
		// Test with invalid connection parameters
		_, err := NewMySQLConnection("invalid-host", "3306", "user", "pass", "db")
		if err == nil {
			t.Error("Expected error for invalid connection, got nil")
		}
	})

	t.Run("ValidFormatButNonExistentDB", func(t *testing.T) {
		// Test with valid format but non-existent database
		_, err := NewMySQLConnection("localhost", "3306", "testuser", "testpass", "nonexistent")

		// This should fail (expected)
		if err != nil {
			t.Logf("Expected error when database is not available: %v", err)
		} else {
			t.Log("Connection succeeded (MySQL might be running)")
		}
	})

	t.Run("EmptyParameters", func(t *testing.T) {
		// Test with empty parameters
		_, err := NewMySQLConnection("", "", "", "", "")
		if err == nil {
			t.Error("Expected error for empty parameters, got nil")
		}
	})
}

func TestDatabaseStruct(t *testing.T) {
	t.Run("CreateDatabaseStruct", func(t *testing.T) {
		db := &Database{
			DB: nil, // We can't create a real connection in unit tests
		}

		if db.DB != nil {
			t.Error("Expected DB to be nil")
		}
	})
}

// Note: Testing GetAllGPUs and GetGPUTelemetry would require a real database connection
// or sophisticated mocking. For basic unit tests, we're focusing on the simpler functions.

func TestDatabaseConnectionString(t *testing.T) {
	t.Run("DSNFormat", func(t *testing.T) {
		// We can't directly test the internal DSN format without modifying the function,
		// but we can test that the function handles various parameter combinations

		testCases := []struct {
			name      string
			host      string
			port      string
			user      string
			password  string
			dbname    string
			shouldErr bool
		}{
			{
				name:      "ValidParameters",
				host:      "localhost",
				port:      "3306",
				user:      "user",
				password:  "pass",
				dbname:    "db",
				shouldErr: true, // Will error due to no real DB
			},
			{
				name:      "InvalidHost",
				host:      "999.999.999.999",
				port:      "3306",
				user:      "user",
				password:  "pass",
				dbname:    "db",
				shouldErr: true,
			},
			{
				name:      "InvalidPort",
				host:      "localhost",
				port:      "99999",
				user:      "user",
				password:  "pass",
				dbname:    "db",
				shouldErr: true,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := NewMySQLConnection(tc.host, tc.port, tc.user, tc.password, tc.dbname)

				if tc.shouldErr && err == nil {
					t.Errorf("Expected error for %s, got nil", tc.name)
				}
				if !tc.shouldErr && err != nil {
					t.Errorf("Expected no error for %s, got %v", tc.name, err)
				}
			})
		}
	})
}
