package ports

import (
	"context"
	"cryptocurrency_rates/pkg/models"
)

type Cache interface {
	GetQuotesByPair(ctx context.Context, currencyPair string) (models.CurrencyDbResponse, error)
	SetQuotesByPair(ctx context.Context, currency models.CurrencyDbResponse) error
}
