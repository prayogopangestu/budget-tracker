package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/IBM/sarama"
	"backend-budget-tracker/internal/infrastructure/logger"
)

// Producer handles publishing messages to Kafka
type Producer struct {
	producer sarama.SyncProducer
	brokers  []string
	log      *logger.Logger
}

// NewProducer creates a new Kafka producer
func NewProducer(brokers []string, log *logger.Logger) (*Producer, error) {
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5
	config.Producer.Return.Successes = true

	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, fmt.Errorf("error creating Kafka producer: %w", err)
	}

	log.Info("Kafka producer created", "brokers", brokers)

	return &Producer{
		producer: producer,
		brokers:  brokers,
		log:      log,
	}, nil
}

// Publish publishes a message to a Kafka topic
func (p *Producer) Publish(ctx context.Context, topic string, key string, value interface{}) error {
	// Marshal value to JSON
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("error marshaling message: %w", err)
	}

	// Create Kafka message
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(data),
	}

	// Send message
	partition, offset, err := p.producer.SendMessage(msg)
	if err != nil {
		return fmt.Errorf("error sending message: %w", err)
	}

	p.log.Debug("Message published to Kafka", "topic", topic, "partition", partition, "offset", offset)

	return nil
}

// Close closes the producer
func (p *Producer) Close() error {
	return p.producer.Close()
}
