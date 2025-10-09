package kafka

import (
	"context"
	"cryptocurrency_rates/services/entities"
	"encoding/json"
	"fmt"
	"github.com/segmentio/kafka-go"
	"time"
)

type Producer struct {
	producer    *kafka.Writer
	topicTicker string
	topicError  string
}

func NewProducer(ctx context.Context, address []string, topicTicker string, topicError string) (*Producer, error) {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(address...),
		Balancer: &kafka.LeastBytes{},
	}
	return &Producer{
		producer:    writer,
		topicTicker: topicTicker,
		topicError:  topicError,
	}, nil
}

func (p *Producer) Close() error {
	return p.producer.Close()
}

func (p *Producer) Produce(ctx context.Context, currency entities.Currency) error {
	method := "kafka.Produce"
	data, err := json.Marshal(currency)
	if err != nil {
		return fmt.Errorf("error marshalling currency rates: %w, %s", err, method)
	}

	message := kafka.Message{
		Topic: p.topicTicker,
		Key:   []byte(currency.Symbol),
		Value: data,
		Headers: []kafka.Header{
			{
				Key:   "content-type",
				Value: []byte("application/json"),
			},
			{
				Key:   "symbol",
				Value: []byte(currency.Symbol),
			},
		},
		Time: time.Now(),
	}

	if err := p.producer.WriteMessages(ctx, message); err != nil {
		return fmt.Errorf("error writing to kafka: %w, %s", err, method)
	}
	return nil
}
