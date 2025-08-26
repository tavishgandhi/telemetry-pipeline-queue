package consumer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Register this consumer with MQ for telemetry topic
func (c *ConsumerService) RegisterWithMQ() error {
	payload := map[string]interface{}{
		"callback": c.CallbackAddr,
		"topics":   []string{"telemetry"},
	}

	data, _ := json.Marshal(payload)
	resp, err := http.Post(fmt.Sprintf("%s/register", c.MQURL), "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("register failed with status: %d", resp.StatusCode)
	}
	log.Printf("Consumer: %s registered with MQ %s successfully", c.CallbackAddr, c.MQURL)
	return nil
}

// Send acknowledgment to MQ after storing batch
func (c *ConsumerService) AckMQ(topic, batchID string) {
	payload := map[string]interface{}{
		"topic":    topic,
		"batch_id": batchID,
	}
	data, _ := json.Marshal(payload)
	resp, err := http.Post(fmt.Sprintf("%s/ack", c.MQURL), "application/json", bytes.NewReader(data))
	if err != nil {
		log.Println("Failed to ack MQ:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Println("MQ ack failed with status:", resp.StatusCode)
	}
	log.Printf("Acknowledged MQ for topic %s, batch %s", topic, batchID)
}
