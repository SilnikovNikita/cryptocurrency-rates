package ports

import (
	"context"
	"cryptocurrency_rates/services/entities"
)

type Consumer interface {
	CunsumeCurrency(ctx context.Context) (<-chan []entities.Currency, <-chan error)
}
