package database

import "os"

// DatabaseConfig holds the configuration for database connection
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

// LoadDatabaseConfig loads database configuration from environment variables with defaults
func LoadDatabaseConfig() *DatabaseConfig {
	return &DatabaseConfig{
		Host:     getEnv("MYSQL_HOST", "mysql-service"),
		Port:     getEnv("MYSQL_PORT", "3306"),
		User:     getEnv("MYSQL_USER", "mquser"),
		Password: getEnv("MYSQL_PASSWORD", "mqpassword"),
		Database: getEnv("MYSQL_DATABASE", "gpu"),
	}
}

// getEnv returns the value of an environment variable or a default value if not set
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// NewMySQLConnectionFromConfig creates a new database connection using the provided config
func NewMySQLConnectionFromConfig(config *DatabaseConfig) (*Database, error) {
	return NewMySQLConnection(config.Host, config.Port, config.User, config.Password, config.Database)
}
