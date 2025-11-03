package messaging

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/rakuten-mobile-bss/cpms/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockProducer implements the kafka.Producer interface for testing
type mockProducer struct {
	messages     []*kafka.Message
	shouldError  bool
	eventsChan   chan kafka.Event
	closeChannel bool
}

func newMockProducer(shouldError bool) *mockProducer {
	return &mockProducer{
		messages:    make([]*kafka.Message, 0),
		shouldError: shouldError,
		eventsChan:  make(chan kafka.Event, 1),
	}
}

func (mp *mockProducer) Produce(msg *kafka.Message, deliveryChan chan kafka.Event) error {
	if mp.shouldError {
		return kafka.NewError(kafka.ErrTransport, "mock producer error", true)
	}
	mp.messages = append(mp.messages, msg)

	// Simulate async delivery report
	go func() {
		mp.eventsChan <- &kafka.Message{
			TopicPartition: kafka.TopicPartition{
				Topic:     msg.TopicPartition.Topic,
				Partition: 0,
				Offset:    kafka.Offset(len(mp.messages)),
				Error:     nil,
			},
			Value: msg.Value,
			Key:   msg.Key,
		}
	}()

	return nil
}

func (mp *mockProducer) Events() chan kafka.Event {
	return mp.eventsChan
}

func (mp *mockProducer) Close() {
	if mp.closeChannel {
		close(mp.eventsChan)
	}
}

func TestPublishPlanEvent(t *testing.T) {
	tests := []struct {
		name        string
		event       domain.PlanEvent
		shouldError bool
		setupMock   func(*mockProducer)
	}{
		{
			name: "successful publish",
			event: domain.PlanEvent{
				EventType:      "PLAN_ACTIVATED",
				Timestamp:      time.Now().UTC(),
				CustomerID:     "customer-123",
				SubscriptionID: "sub-123",
				Payload: map[string]interface{}{
					"plan_id": "plan-123",
					"price":   9.99,
				},
			},
			shouldError: false,
			setupMock:   func(mp *mockProducer) {},
		},
		{
			name: "producer error",
			event: domain.PlanEvent{
				EventType:      "PLAN_ACTIVATED",
				CustomerID:     "customer-123",
				SubscriptionID: "sub-123",
			},
			shouldError: true,
			setupMock:   func(mp *mockProducer) { mp.shouldError = true },
		},
		{
			name: "context cancelled",
			event: domain.PlanEvent{
				EventType:      "PLAN_ACTIVATED",
				CustomerID:     "customer-123",
				SubscriptionID: "sub-123",
			},
			shouldError: true,
			setupMock: func(mp *mockProducer) {
				mp.closeChannel = true
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockProd := newMockProducer(tt.shouldError)
			tt.setupMock(mockProd)

			producer := &kafkaProducer{
				producer:     mockProd,
				deliveryChan: make(chan kafka.Event, 1),
			}

			// Test with timeout context
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()

			// Execute
			err := producer.PublishPlanEvent(ctx, tt.event)

			// Assert
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				require.Len(t, mockProd.messages, 1)

				msg := mockProd.messages[0]
				assert.Equal(t, planEventsTopic, *msg.TopicPartition.Topic)
				assert.Equal(t, []byte(tt.event.CustomerID), msg.Key)

				// Verify message value contains event data
				var decodedEvent domain.PlanEvent
				err = json.Unmarshal(msg.Value, &decodedEvent)
				require.NoError(t, err)
				assert.Equal(t, tt.event.EventType, decodedEvent.EventType)
				assert.Equal(t, tt.event.CustomerID, decodedEvent.CustomerID)
			}
		})
	}
}

func TestNewKafkaProducer(t *testing.T) {
	brokers := []string{"localhost:9092"}
	producer, err := NewKafkaProducer(brokers)

	// In test environment, we expect an error since no real Kafka is running
	assert.Error(t, err)
	assert.Nil(t, producer)
}
