package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"github.com/xm-company-service/internal/domain"
)

type Producer interface {
	Publish(event domain.Event) error
	Close()
}

type KafkaProducer struct {
	writer *kafkago.Writer
}

func NewKafkaProducer(brokers []string, topic string) *KafkaProducer {
	w := &kafkago.Writer{
		Addr:         kafkago.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafkago.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafkago.RequireAll,
	}
	return &KafkaProducer{writer: w}
}

func (kp *KafkaProducer) Publish(event domain.Event) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshaling event: %w", err)
	}

	err = kp.writer.WriteMessages(context.Background(), kafkago.Message{
		Key:   []byte(string(event.Type)),
		Value: data,
	})
	if err != nil {
		log.Printf("kafka publish error: %v", err)
		return fmt.Errorf("publishing event: %w", err)
	}
	return nil
}

func (kp *KafkaProducer) Close() {
	if err := kp.writer.Close(); err != nil {
		log.Printf("error closing kafka writer: %v", err)
	}
}

func WaitForKafka(brokers string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := kafkago.Dial("tcp", brokers)
		if err == nil {
			conn.Close()
			return nil
		}
		log.Printf("waiting for kafka at %s...", brokers)
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("kafka not available at %s after %v", strings.Join([]string{brokers}, ","), timeout)
}

type NoopProducer struct{}

func NewNoopProducer() *NoopProducer { return &NoopProducer{} }

func (n *NoopProducer) Publish(_ domain.Event) error { return nil }

func (n *NoopProducer) Close() {}
