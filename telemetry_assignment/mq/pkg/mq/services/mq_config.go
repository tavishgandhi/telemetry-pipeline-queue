package services

import (
	"log"
	"time"

	"github.com/tavishgandhi/mq/utility"
)

type Config struct {
	Addr             string
	BatchSize        int
	BatchInterval    time.Duration
	DeliveryInterval time.Duration
	RetryTimeout     time.Duration
	Workers          int
}

func LoadConfig() Config {
	cfg := Config{
		Addr:             utility.GetEnvAsString("MQ_ADDR", ":8080"),
		BatchSize:        utility.GetEnvAsInt("MQ_BATCH_SIZE", 20),                        // This indicates max messages per batch
		BatchInterval:    utility.GetEnvAsDuration("MQ_BATCH_INTERVAL", 2*time.Second),    // Interval to check & create batches
		DeliveryInterval: utility.GetEnvAsDuration("MQ_DELIVERY_INTERVAL", 2*time.Second), // Interval to check & deliver batches
		RetryTimeout:     utility.GetEnvAsDuration("MQ_RETRY_TIMEOUT", 5*time.Second),
		Workers:          utility.GetEnvAsInt("MQ_WORKERS", 5),
	}

	log.Printf("Configuration loaded: %+v", cfg)
	return cfg
}
