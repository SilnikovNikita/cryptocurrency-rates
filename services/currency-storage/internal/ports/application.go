package ports

import (
	"context"
	"cryptocurrency_rates/pkg/models"
)

type CryptocurrencyStorage interface {
	GetCurrency(ctx context.Context, symbol string) (models.CurrencyDbResponse, error)
}
