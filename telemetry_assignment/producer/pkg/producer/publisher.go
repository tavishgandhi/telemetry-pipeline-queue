package producer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// Publisher handles communication with MQ
type Publisher struct {
	MQEndpoint string
	Client     *http.Client
	Topic      string
}

func NewPublisher(mqEndpoint string, topic string) *Publisher {
	return &Publisher{
		MQEndpoint: mqEndpoint,
		Topic:      topic,
		Client:     &http.Client{},
	}
}

// Publish sends one message to MQ
func (p *Publisher) Publish(msg Message) error {

	url := fmt.Sprintf("%s/publish/%s", p.MQEndpoint, p.Topic) // add topic
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	resp, err := p.Client.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}

	// Closing the response body to prevent resource leaks(network, file descriptors, etc)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to publish, status=%d", resp.StatusCode)
	}
	return nil
}
