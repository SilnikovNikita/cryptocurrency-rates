package kafka

import (
	"context"
	"cryptocurrency_rates/services/entities"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/segmentio/kafka-go"
	"time"
)

type Consumer struct {
	consumer    *kafka.Reader
	topicTicker string
}

func NewConsumer(address []string, topicTicker string, consumerGroup string) (*Consumer, error) {
	readerConfig := kafka.ReaderConfig{
		Brokers:  address,
		GroupID:  consumerGroup,
		Topic:    topicTicker,
		MaxBytes: 10e6,
	}
	reader := kafka.NewReader(readerConfig)

	return &Consumer{
		consumer:    reader,
		topicTicker: topicTicker,
	}, nil
}

func (p *Consumer) Close() error {
	return p.consumer.Close()
}

func (p *Consumer) CunsumeCurrency(ctx context.Context) (<-chan []entities.Currency, <-chan error) {
	methodName := "Сonsumer.Сonsume"
	currencyCh := make(chan []entities.Currency)
	errCh := make(chan error)

	go func() {
		defer close(currencyCh)
		defer close(errCh)

		for {
			select {
			case <-ctx.Done():
				errCh <- ctx.Err()
				return
			default:
				currency, err := p.consumeCurrenciesMsg(ctx)
				if err != nil {
					if errors.Is(err, context.Canceled) {
						errCh <- ctx.Err()
						return
					}
					errCh <- fmt.Errorf("%s: %w", methodName, err)
					continue
				}
				select {
				case <-ctx.Done():
					errCh <- ctx.Err()
					return
				case currencyCh <- currency:
				}
			}
		}
	}()

	return currencyCh, errCh

}

func (p *Consumer) consumeCurrenciesMsg(ctx context.Context) ([]entities.Currency, error) {
	methodName := "Consumer.consumeCurrenciesMsg"
	sizeBatch := 10
	currencies := make([]entities.Currency, 0, sizeBatch)

	batchCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()

	for len(currencies) < sizeBatch {
		msg, err := p.consumer.ReadMessage(batchCtx)
		if err != nil {
			if len(currencies) > 0 {
				return currencies, nil
			}

			if errors.Is(err, context.DeadlineExceeded) {
				return nil, nil
			}
			if errors.Is(err, context.Canceled) {
				return nil, nil
			}

			return nil, fmt.Errorf("%s Error batching: %w", methodName, err)
		}

		var currency entities.Currency
		if err := json.Unmarshal(msg.Value, &currency); err != nil {
			return nil, fmt.Errorf("%s: failed to unmarshal message: %w", methodName, err)
		}

		currencies = append(currencies, currency)

		if ctx.Err() != nil {
			break
		}
	}

	return currencies, nil
}
