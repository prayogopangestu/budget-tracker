package kafka

import (
	"time"
)

// Config holds Kafka configuration
type Config struct {
	Brokers []string
	Topics  Topics
}

// Topics holds Kafka topic names
type Topics struct {
	TransactionCreated string
	TransactionUpdated string
	TransactionDeleted string
	BudgetExceeded     string
	RecurringDue       string
}

// DefaultConfig returns default Kafka configuration
func DefaultConfig() *Config {
	return &Config{
		Brokers: []string{"localhost:9092"},
		Topics: Topics{
			TransactionCreated: "transaction.created",
			TransactionUpdated: "transaction.updated",
			TransactionDeleted: "transaction.deleted",
			BudgetExceeded:     "budget.exceeded",
			RecurringDue:       "recurring.due",
		},
	}
}

// ProducerConfig holds Kafka producer configuration
type ProducerConfig struct {
	Brokers        []string
	RequiredAcks   int
	RetryMax       int
	FlushFrequency time.Duration
	FlushMessages  int
	FlushBytes     int
}

// DefaultProducerConfig returns default producer configuration
func DefaultProducerConfig(brokers []string) *ProducerConfig {
	return &ProducerConfig{
		Brokers:        brokers,
		RequiredAcks:   1, // Wait for leader to ack
		RetryMax:       5,
		FlushFrequency: 100 * time.Millisecond,
		FlushMessages:  100,
		FlushBytes:     1024 * 1024, // 1MB
	}
}

// ConsumerConfig holds Kafka consumer configuration
type ConsumerConfig struct {
	Brokers          []string
	GroupID          string
	InitialOffset    int64
	CommitInterval   time.Duration
	FetchMin         int32
	FetchMax         int32
	FetchDefault     int32
	SessionTimeout   time.Duration
	HeartbeatTimeout time.Duration
}

// DefaultConsumerConfig returns default consumer configuration
func DefaultConsumerConfig(brokers []string, groupID string) *ConsumerConfig {
	return &ConsumerConfig{
		Brokers:          brokers,
		GroupID:          groupID,
		InitialOffset:    -2, // Oldest
		CommitInterval:   1 * time.Second,
		FetchMin:         1,
		FetchMax:         1024 * 1024, // 1MB
		FetchDefault:     1024 * 10,
		SessionTimeout:   10 * time.Second,
		HeartbeatTimeout: 3 * time.Second,
	}
}
