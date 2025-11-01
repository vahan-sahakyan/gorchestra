package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/IBM/sarama"
)

type Producer struct {
	producer sarama.SyncProducer
}

type Consumer struct {
	consumer sarama.Consumer
}

// NewProducer creates a new Kafka producer using Sarama
func NewProducer() (*Producer, error) {
	brokers := []string{getEnv("KAFKA_BROKERS", "localhost:9092")}
	
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 3
	config.Producer.Return.Successes = true

	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create producer: %w", err)
	}

	return &Producer{producer: producer}, nil
}

// SendMessage sends a message to a Kafka topic using Sarama
func (p *Producer) SendMessage(topic string, message interface{}) error {
	messageBytes, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(messageBytes),
	}

	partition, offset, err := p.producer.SendMessage(msg)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	log.Printf("Message sent to topic %s partition %d at offset %d", topic, partition, offset)
	return nil
}

// Close closes the producer
func (p *Producer) Close() {
	if err := p.producer.Close(); err != nil {
		log.Printf("Error closing producer: %v", err)
	}
}

// NewConsumer creates a new Kafka consumer using Sarama
func NewConsumer() (*Consumer, error) {
	brokers := []string{getEnv("KAFKA_BROKERS", "localhost:9092")}
	
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true

	consumer, err := sarama.NewConsumer(brokers, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create consumer: %w", err)
	}

	return &Consumer{consumer: consumer}, nil
}

// ConsumeMessages consumes messages from a topic
func (c *Consumer) ConsumeMessages(ctx context.Context, topic string, partition int32, offset int64) (<-chan *sarama.ConsumerMessage, <-chan error) {
	messageChan := make(chan *sarama.ConsumerMessage)
	errorChan := make(chan error)

	go func() {
		defer close(messageChan)
		defer close(errorChan)

		partitionConsumer, err := c.consumer.ConsumePartition(topic, partition, offset)
		if err != nil {
			errorChan <- fmt.Errorf("failed to create partition consumer: %w", err)
			return
		}
		defer partitionConsumer.Close()

		for {
			select {
			case msg := <-partitionConsumer.Messages():
				if msg != nil {
					messageChan <- msg
				}
			case err := <-partitionConsumer.Errors():
				if err != nil {
					errorChan <- err
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	return messageChan, errorChan
}

// Close closes the consumer
func (c *Consumer) Close() {
	if err := c.consumer.Close(); err != nil {
		log.Printf("Error closing consumer: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}