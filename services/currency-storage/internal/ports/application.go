package ports

import (
	"context"
	"cryptocurrency_rates/pkg/models"
)

type CryptocurrencyStorageService interface {
	GetCurrency(ctx context.Context, symbol string) (models.CurrencyDbResponse, error)
}
