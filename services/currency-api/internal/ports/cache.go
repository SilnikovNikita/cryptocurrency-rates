package ports

import (
	"context"
	"cryptocurrency_rates/services/entities"
)

type Cache interface {
	GetDataFromCache(ctx context.Context, currencyPair string) (entities.Currency, error)
	UpdateDataToCache(ctx context.Context, currency entities.Currency) error
}
