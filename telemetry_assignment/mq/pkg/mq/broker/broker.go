package broker

import (
	"context"
	"log"
	"time"

	"github.com/tavishgandhi/mq/pkg/mq/services"
)

// Broker ties together producers, consumers, batch creator & delivery
type Broker struct {
	TopicMgr      *services.TopicManager
	ConsumerMgr   *services.ConsumerManager
	BatchCreator  *services.BatchCreator
	BatchDelivery *services.BatchDeliveryService
	cancel        context.CancelFunc
}

// NewBroker initializes broker with its services
func NewBroker(batchSize int, batchInterval, deliveryInterval, retryTimeout time.Duration, workers int) *Broker {
	topicMgr := services.NewTopicManager()
	consumerMgr := services.NewConsumerManager()

	batchCreator := &services.BatchCreator{
		TopicMgr:  topicMgr,
		BatchSize: batchSize,
		Interval:  batchInterval,
	}

	batchDelivery := services.NewBatchDeliveryService(topicMgr, deliveryInterval, retryTimeout, workers)

	return &Broker{
		TopicMgr:      topicMgr,
		ConsumerMgr:   consumerMgr,
		BatchCreator:  batchCreator,
		BatchDelivery: batchDelivery,
	}
}

// Start runs all broker services
func (b *Broker) Start(ctx context.Context) {
	log.Println("Starting broker services...")
	ctx, cancel := context.WithCancel(ctx)
	b.cancel = cancel

	// run batch creator
	go b.BatchCreator.Run(ctx)

	// run batch delivery
	go b.BatchDelivery.Run(ctx)
}

// Stop gracefully shuts down broker
func (b *Broker) Stop() {
	if b.cancel != nil {
		b.cancel()
	}
}

// API-level methods

// Produce adds a message into topic queue
func (b *Broker) Produce(topicName string, msg *services.Message) {
	b.TopicMgr.AddMessage(topicName, msg)
}

// RegisterConsumer adds a new consumer and subscribes to topics
func (b *Broker) RegisterConsumer(id, callback string, topics []string) *services.Consumer {
	consumer := b.ConsumerMgr.Register(id, callback, topics)

	for _, tName := range topics {
		topic := b.TopicMgr.GetOrCreateTopic(tName)
		topic.AddConsumer(consumer) // clean call
	}

	return consumer
}

// Ack is used by consumer callback after successful processing
func (b *Broker) Ack(topicName, batchID string) {
	b.BatchDelivery.HandleAck(topicName, batchID)
}
