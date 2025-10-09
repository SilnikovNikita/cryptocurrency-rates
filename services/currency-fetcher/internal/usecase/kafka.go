package usecase

import (
	"context"
	"cryptocurrency_rates/services/entities"
)

type KafkaProducer interface {
	Produce(ctx context.Context, currency entities.Currency) error
}
