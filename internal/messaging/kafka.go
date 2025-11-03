package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	kafka "github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/rakuten-mobile-bss/cpms/internal/domain"
)

const planEventsTopic = "customer.plan.events"

// PlanEventProducer defines the interface for publishing events.
type PlanEventProducer interface {
	PublishPlanEvent(ctx context.Context, event domain.PlanEvent) error
	Close()
}

type Producer interface {
	Produce(*kafka.Message, chan kafka.Event) error
	Events() chan kafka.Event
	Close()
}

type kafkaProducer struct {
	producer     Producer
	deliveryChan chan kafka.Event
}

func NewKafkaProducer(brokers []string) (PlanEventProducer, error) {
	p, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": brokers[0],
		"acks":              "all", // Ensure durability
		"retries":           5,     // Retry delivery
		"retry.backoff.ms":  250,   // Backoff between retries
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	kp := &kafkaProducer{
		producer:     p,
		deliveryChan: make(chan kafka.Event, 10000),
	}

	// Start delivery report handler
	go kp.handleDeliveryReports()

	return kp, nil
}

func (kp *kafkaProducer) handleDeliveryReports() {
	for e := range kp.producer.Events() {
		switch ev := e.(type) {
		case *kafka.Message:
			if ev.TopicPartition.Error != nil {
				log.Printf("ERROR: Message delivery failed: %v\n", ev.TopicPartition.Error)
				// TODO: Add metrics for failed deliveries
				// TODO: Consider implementing a dead letter queue
			} else {
				log.Printf("INFO: Delivered message to %s [%d] at offset %v\n",
					*ev.TopicPartition.Topic,
					ev.TopicPartition.Partition,
					ev.TopicPartition.Offset)
				// TODO: Add metrics for successful deliveries
			}
		case kafka.Error:
			log.Printf("ERROR: Kafka error: %v\n", ev)
		}
	}
}

func (kp *kafkaProducer) PublishPlanEvent(ctx context.Context, event domain.PlanEvent) error {
	eventBytes, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	topic := planEventsTopic
	key := event.CustomerID

	err = kp.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &topic,
			Partition: kafka.PartitionAny,
		},
		Value: eventBytes,
		Key:   []byte(key),
	}, kp.deliveryChan)

	if err != nil {
		return fmt.Errorf("failed to produce message: %w", err)
	}

	// Use a select with context timeout
	select {
	case <-ctx.Done():
		return fmt.Errorf("context cancelled while waiting for delivery: %w", ctx.Err())
	case e := <-kp.deliveryChan:
		m := e.(*kafka.Message)
		if m.TopicPartition.Error != nil {
			return fmt.Errorf("message delivery failed: %w", m.TopicPartition.Error)
		}
	}

	return nil
}

func (kp *kafkaProducer) Close() {
	kp.producer.Close()
}
