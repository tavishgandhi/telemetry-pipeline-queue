package consumer

import (
	"log"
	"os"
)

type ConsumerConfig struct {
	MQURL       string `json:"mq_url"`
	CallbackURL string `json:"callback_url"`
	DBURL       string `json:"db_url"` // MySQL DSN: "user:pass@tcp(localhost:3306)/gpu"
	Port        string `json:"port"`
}

func LoadConfig() ConsumerConfig {
	// Read config from environment variables using helper function
	dbDSN := getEnv("MYSQL_DSN", "user:pass@tcp(localhost:3306)/gpu")
	mqURL := getEnv("MQ_URL", "http://localhost:8080")
	callbackAddr := getEnv("CALLBACK_ADDR", "http://localhost:9000/callback")
	port := getEnv("PORT", "9000")

	cfg := ConsumerConfig{
		MQURL:       mqURL,
		CallbackURL: callbackAddr,
		DBURL:       dbDSN,
		Port:        port,
	}

	log.Printf("Loaded config from environment: MQURL=%s, CallbackURL=%s, Port=%s",
		cfg.MQURL, cfg.CallbackURL, cfg.Port)
	// Don't log DBURL as it contains credentials

	return cfg
}

// Helper function similar to getEnv in main.go for consistency
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
