package ports

import (
	"context"
	"cryptocurrency_rates/services/entities"
)

type Cache interface {
	GetQuotesByPair(ctx context.Context, currencyPair string) (entities.Currency, error)
	SetQuotesByPair(ctx context.Context, currency entities.Currency) error
}
