package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github-repo-tracker/config"

	"github.com/segmentio/kafka-go"
)

type Event struct {
	RepoID    uint      `json:"repo_id"`
	EventType string    `json:"event_type"`
	Timestamp time.Time `json:"timestamp"`
	Payload   any       `json:"payload,omitempty"`
}

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(cfg *config.Config) *Producer {
	w := &kafka.Writer{
		Addr:     kafka.TCP(cfg.Kafka.Broker),
		Topic:    cfg.Kafka.Topic,
		Balancer: &kafka.LeastBytes{},
	}
	return &Producer{writer: w}
}

func (p *Producer) SendEvent(ctx context.Context, repoID uint, eventType string, payload any) error {
	event := Event{
		RepoID:    repoID,
		EventType: eventType,
		Timestamp: time.Now(),
		Payload:   payload,
	}

	val, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   nil,
		Value: val,
	})

	if err != nil {
		log.Printf("Failed to write to kafka: %v", err)
		return err
	}

	log.Printf("Sent Kafka event: %s for repo %d", eventType, repoID)
	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
