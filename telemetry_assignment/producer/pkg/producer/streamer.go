package producer

import (
	"context"
	"encoding/csv"
	"log"
	"os"
	"strconv"
	"time"
)

type Streamer struct {
	ID         string
	SourceFile string
	Publisher  *Publisher
	Interval   time.Duration
	Health     *HealthChecker
}

func NewStreamer(id, csvFile, mqEndpoint, topic string, interval time.Duration) *Streamer {
	return &Streamer{
		ID:         id,
		SourceFile: csvFile,
		Publisher:  NewPublisher(mqEndpoint, topic),
		Interval:   interval,
		Health:     NewHealthChecker(mqEndpoint),
	}
}

// Run streams telemetry data until:
//  1. All records are sent → ctx is cancelled
//  2. HealthChecker cancels ctx on MQ failure
func (s *Streamer) Run(ctx context.Context, cancel context.CancelFunc) error {
	file, err := os.Open(s.SourceFile)
	if err != nil {
		log.Fatalf("failed to load telemetry file: %v", err)
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}

	// Start background health checker (uses same ctx)
	go s.Health.Start(ctx, cancel)

	for {
		for i, record := range records {
			if i == 0 {
				continue // skip header
			}

			select {
			case <-ctx.Done():
				log.Println("Streaming stopped as MQ became unreachable")
				return nil
			default:
				value, _ := strconv.ParseFloat(record[10], 64)
				msg := Message{
					Timestamp:  time.Now(),
					MetricName: record[1],
					GPUId:      record[2],
					Device:     record[3],
					UUID:       record[4],
					ModelName:  record[5],
					Hostname:   record[6],
					Container:  record[7],
					Pod:        record[8],
					Namespace:  record[9],
					Value:      value,
					LabelsRaw:  record[11],
				}

				if err := s.Publisher.Publish(msg); err != nil {
					log.Printf("failed to publish: %v", err)
					// health checker will eventually cancel ctx if MQ is unreachable
				} else {
					log.Printf("sent message GPU=%s metric=%s", msg.GPUId, msg.MetricName)
				}
				time.Sleep(s.Interval)
			}
		}

		// once finished → cancel to notify health checker to stop
		log.Println("Finished streaming all data")
		cancel()
		return nil
	}
}
