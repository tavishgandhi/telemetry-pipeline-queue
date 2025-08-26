package main

import (
	"context"
	"flag"
	"log"

	"github.com/tavishgandhi/producer/pkg/producer"
)

func main() {
	configPath := flag.String("config", "configs/producer_config.json", "path to config file")
	flag.Parse()

	cfg, interval, err := producer.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	streamer := producer.NewStreamer(cfg.StreamerID, cfg.CSVFile, cfg.MQEndpoint, cfg.Topic, interval)

	if err := streamer.Run(ctx, cancel); err != nil {
		log.Fatalf("streamer stopped with error: %v", err)
	}
}
