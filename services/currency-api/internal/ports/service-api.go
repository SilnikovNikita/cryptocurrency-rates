package ports

import (
	"context"
	"cryptocurrency_rates/pkg/models"
)

type CurrencyApiService interface {
	GetQuotesByPair(ctx context.Context, currencyPair string) (models.CurrencyDbResponse, error)
}
