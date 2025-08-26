package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tavishgandhi/mq/pkg/mq/broker"
	"github.com/tavishgandhi/mq/pkg/mq/handlers"
	"github.com/tavishgandhi/mq/pkg/mq/services"
)

func main() {
	// Load configuration from environment variables
	cfg := services.LoadConfig()

	// Init broker
	b := broker.NewBroker(cfg.BatchSize, cfg.BatchInterval, cfg.DeliveryInterval, cfg.RetryTimeout, cfg.Workers)

	// Start broker services
	ctx, cancel := context.WithCancel(context.Background())
	b.Start(ctx)

	// HTTP routes
	mux := http.NewServeMux()
	mux.Handle("/publish/", handlers.PublishHandler(b))
	mux.Handle("/register", handlers.RegisterConsumerHandler(b))
	mux.Handle("/ack", handlers.AckHandler(b))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	srv := &http.Server{
		Addr:    cfg.Addr,
		Handler: mux,
	}

	// Graceful shutdown
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c

		log.Println("Shutting down server...")
		cancel()
		b.Stop()

		ctxShutdown, cancelFn := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelFn()
		if err := srv.Shutdown(ctxShutdown); err != nil {
			log.Fatalf("server shutdown failed: %v", err)
		}
	}()

	log.Printf("MQ server starting on %s", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
