package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/tavishgandhi/consumer/pkg/consumer"
)

func main() {
	// Load config from environment variables
	config := consumer.LoadConfig()

	// DB connection
	db, err := consumer.NewDBService(config.DBURL)
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	// Create consumer service
	c := &consumer.ConsumerService{
		DB:           db,
		MQURL:        config.MQURL,
		CallbackAddr: config.CallbackURL,
	}

	// Register with MQ on startup
	if err := c.RegisterWithMQ(); err != nil {
		log.Fatal("Failed to register with MQ:", err)
	}
	log.Println("Registered with MQ successfully at", config.MQURL)
	log.Println("Callback address set to", config.CallbackURL)

	// HTTP routes
	http.HandleFunc("/callback", c.HandleCallback)
	http.HandleFunc("/health", c.HandleHealth)

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", config.Port), nil))
}
