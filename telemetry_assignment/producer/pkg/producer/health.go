package producer

import (
	"context"
	"log"
	"net/http"
	"time"
)

// HealthChecker monitors MQ health while streaming
type HealthChecker struct {
	MQEndpoint string
	Client     *http.Client
	FailCount  int
	MaxFails   int
	Ticker     *time.Ticker
}

func NewHealthChecker(mqEndpoint string) *HealthChecker {
	return &HealthChecker{
		MQEndpoint: mqEndpoint,
		Client:     &http.Client{Timeout: 2 * time.Second},
		MaxFails:   3,
	}
}

// Start runs the health checker in background.
// It cancels ctx if MQ fails consecutively beyond threshold.
func (h *HealthChecker) Start(ctx context.Context, cancel context.CancelFunc) {
	h.Ticker = time.NewTicker(5 * time.Second)

	go func() {
		defer h.Ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				// Parent context triggered cancellation as data streaming completed
				log.Println("All data streamed, health checker exiting")
				return

			case <-h.Ticker.C:
				if !h.check() {
					h.FailCount++
					log.Printf("MQ health check failed (%d/%d)", h.FailCount, h.MaxFails)

					if h.FailCount >= h.MaxFails {
						log.Println("MQ unreachable, cancelling context")
						cancel() // notify parent/streamer to stop streaming
						return
					}
				} else {
					h.FailCount = 0 // reset counter on success
				}
			}
		}
	}()
}

func (h *HealthChecker) check() bool {
	resp, err := h.Client.Get(h.MQEndpoint + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
