package kafka

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/IBM/sarama"
	"backend-budget-tracker/internal/infrastructure/logger"
)

// MessageHandler handles Kafka messages
type MessageHandler func(ctx context.Context, message *sarama.ConsumerMessage) error

// Consumer handles consuming messages from Kafka
type Consumer struct {
	consumer sarama.ConsumerGroup
	brokers  []string
	topics   []string
	groupID  string
	log      *logger.Logger
}

// NewConsumer creates a new Kafka consumer
func NewConsumer(brokers []string, topics []string, groupID string, log *logger.Logger) (*Consumer, error) {
	config := sarama.NewConfig()
	config.Version = sarama.V2_8_0_0
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	config.Consumer.Offsets.Initial = sarama.OffsetNewest

	consumer, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return nil, fmt.Errorf("error creating Kafka consumer: %w", err)
	}

	log.Info("Kafka consumer created", "brokers", brokers, "topics", topics, "group_id", groupID)

	return &Consumer{
		consumer: consumer,
		brokers:  brokers,
		topics:   topics,
		groupID:  groupID,
		log:      log,
	}, nil
}

// Consume starts consuming messages
func (c *Consumer) Consume(ctx context.Context, handler MessageHandler) error {
	consumerGroupHandler := &consumerGroupHandler{
		handler: handler,
		log:     c.log,
	}

	for {
		if err := c.consumer.Consume(ctx, c.topics, consumerGroupHandler); err != nil {
			return fmt.Errorf("error from consumer: %w", err)
		}

		// Check if context was cancelled
		if ctx.Err() != nil {
			return nil
		}
	}
}

// Close closes the consumer
func (c *Consumer) Close() error {
	return c.consumer.Close()
}

// consumerGroupHandler implements sarama.ConsumerGroupHandler
type consumerGroupHandler struct {
	handler MessageHandler
	log     *logger.Logger
}

func (h *consumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *consumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *consumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		h.log.Debug("Processing Kafka message", "topic", message.Topic, "partition", message.Partition, "offset", message.Offset)

		if err := h.handler(session.Context(), message); err != nil {
			h.log.Error("Error processing message", "error", err)
			continue
		}

		session.MarkMessage(message, "")
	}
	return nil
}

// RunConsumer runs a consumer with graceful shutdown
func RunConsumer(ctx context.Context, consumer *Consumer, handler MessageHandler) error {
	// Setup signal handling for graceful shutdown
	sigterm := make(chan os.Signal, 1)
	signal.Notify(sigterm, syscall.SIGINT, syscall.SIGTERM)

	// Start consuming in a goroutine
	consumeErr := make(chan error, 1)
	go func() {
		consumeErr <- consumer.Consume(ctx, handler)
	}()

	// Wait for shutdown signal or error
	select {
	case <-ctx.Done():
		consumer.log.Info("Context cancelled, shutting down consumer")
		return consumer.Close()
	case err := <-consumeErr:
		return err
	case <-sigterm:
		consumer.log.Info("Received termination signal, shutting down consumer")
		return consumer.Close()
	}
}
