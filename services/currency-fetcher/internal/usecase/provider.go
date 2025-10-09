package usecase

import (
	"context"
	"cryptocurrency_rates/services/entities"
)

type Provider interface {
	FetchCurrencies(ctx context.Context, currencyName []string) ([]entities.Currency, error)
}
