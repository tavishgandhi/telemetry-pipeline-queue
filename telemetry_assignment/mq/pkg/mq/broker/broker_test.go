package broker

import (
	"context"
	"testing"
	"time"

	"github.com/tavishgandhi/mq/pkg/mq/services"
)

func TestNewBroker(t *testing.T) {
	// Test broker initialization with valid parameters
	broker := NewBroker(10, 2*time.Second, 1*time.Second, 5*time.Second, 3)

	if broker == nil {
		t.Fatal("Expected broker to be initialized, got nil")
	}

	if broker.TopicMgr == nil {
		t.Error("Expected TopicMgr to be initialized")
	}

	if broker.ConsumerMgr == nil {
		t.Error("Expected ConsumerMgr to be initialized")
	}

	if broker.BatchCreator == nil {
		t.Error("Expected BatchCreator to be initialized")
	}

	if broker.BatchDelivery == nil {
		t.Error("Expected BatchDelivery to be initialized")
	}

	// Verify BatchCreator configuration
	if broker.BatchCreator.BatchSize != 10 {
		t.Errorf("Expected BatchSize to be 10, got %d", broker.BatchCreator.BatchSize)
	}

	if broker.BatchCreator.Interval != 2*time.Second {
		t.Errorf("Expected Interval to be 2s, got %v", broker.BatchCreator.Interval)
	}
}

func TestBrokerStartStop(t *testing.T) {
	broker := NewBroker(5, 1*time.Second, 1*time.Second, 3*time.Second, 2)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Test starting the broker
	broker.Start(ctx)

	// Verify cancel function is set
	if broker.cancel == nil {
		t.Error("Expected cancel function to be set after Start()")
	}

	// Test stopping the broker
	broker.Stop()

	// Give some time for graceful shutdown
	time.Sleep(100 * time.Millisecond)
}

func TestBrokerProduce(t *testing.T) {
	broker := NewBroker(5, 1*time.Second, 1*time.Second, 3*time.Second, 2)

	topicName := "test-topic"
	message := &services.Message{
		ID:      "msg-1",
		Payload: map[string]interface{}{"data": "test message"},
	}

	// Test producing a message
	broker.Produce(topicName, message)

	// Verify topic was created and message was added
	topic := broker.TopicMgr.GetOrCreateTopic(topicName)
	if topic == nil {
		t.Fatal("Expected topic to be created")
	}

	if topic.Name != topicName {
		t.Errorf("Expected topic name to be %s, got %s", topicName, topic.Name)
	}

	// Check if message is in the queue (non-blocking check)
	select {
	case msg := <-topic.Queue:
		if msg.ID != message.ID {
			t.Errorf("Expected message ID %s, got %s", message.ID, msg.ID)
		}
	default:
		t.Error("Expected message to be in topic queue")
	}
}

func TestBrokerRegisterConsumer(t *testing.T) {
	broker := NewBroker(5, 1*time.Second, 1*time.Second, 3*time.Second, 2)

	consumerID := "test-consumer"
	callback := "http://localhost:8081/callback"
	topics := []string{"topic1", "topic2"}

	// Test registering a consumer
	consumer := broker.RegisterConsumer(consumerID, callback, topics)

	if consumer == nil {
		t.Fatal("Expected consumer to be registered")
	}

	if consumer.ID != consumerID {
		t.Errorf("Expected consumer ID %s, got %s", consumerID, consumer.ID)
	}

	if consumer.Callback != callback {
		t.Errorf("Expected callback %s, got %s", callback, consumer.Callback)
	}

	// Verify consumer is added to topics
	for _, topicName := range topics {
		topic := broker.TopicMgr.GetOrCreateTopic(topicName)
		found := false
		for _, c := range topic.Consumers {
			if c.ID == consumerID {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected consumer to be added to topic %s", topicName)
		}
	}
}

func TestBrokerAck(t *testing.T) {
	broker := NewBroker(5, 1*time.Second, 1*time.Second, 3*time.Second, 2)

	topicName := "test-topic"
	batchID := "batch-123"

	broker.Ack(topicName, batchID)

	// If we reach here without panic, the test passes
}
