package kafka

import (
	"context"
	"encoding/json"

	kafkaGo "github.com/segmentio/kafka-go"
	"github.com/vladen41k/event-collector/config"
	"github.com/vladen41k/event-collector/internal/entity"
)

type Producer struct {
	writer *kafkaGo.Writer
}

func NewProducer(cfg *config.KafkaProducer) *Producer {
	return &Producer{
		writer: &kafkaGo.Writer{
			Addr:     kafkaGo.TCP(cfg.Address),
			Topic:    cfg.Topic,
			Balancer: &kafkaGo.LeastBytes{},
		},
	}
}

func (p *Producer) Send(ctx context.Context, event *entity.Event) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	key := event.SessionID
	if key == "" {
		key = event.EventType
	}

	return p.writer.WriteMessages(ctx, kafkaGo.Message{
		Key:   []byte(key),
		Value: payload,
	})
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
