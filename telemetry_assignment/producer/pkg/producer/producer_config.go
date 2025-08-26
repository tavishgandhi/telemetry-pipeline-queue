package producer

import (
	"encoding/json"
	"os"
	"time"
)

type ProducerConfig struct {
	StreamerID string `json:"streamer_id"`
	CSVFile    string `json:"csv_file"`
	MQEndpoint string `json:"mq_endpoint"`
	Interval   string `json:"interval"`
	Topic      string `json:"topic"`
}

func LoadConfig(path string) (ProducerConfig, time.Duration, error) {
	file, err := os.Open(path)
	if err != nil {
		return ProducerConfig{}, 0, err
	}
	defer file.Close()

	var cfg ProducerConfig
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return ProducerConfig{}, 0, err
	}

	// Override MQ endpoint from environment variable if provided
	if mqEndpoint := os.Getenv("MQ_ENDPOINT"); mqEndpoint != "" {
		cfg.MQEndpoint = mqEndpoint
	}
	// Override interval from environment variable if provided
	// Interval defines the sleep duration between sending each message
	if interval := os.Getenv("INTERVAL"); interval != "" {
		cfg.Interval = interval
	}

	// parse interval string into time.Duration
	interval, err := time.ParseDuration(cfg.Interval)
	if err != nil {
		return ProducerConfig{}, 0, err
	}

	return cfg, interval, nil
}
