package usecase

import (
	"context"
	"cryptocurrency_rates/pkg/domain"
)

type KafkaProducer interface {
	Produce(ctx context.Context, currency domain.Currency) error
}
