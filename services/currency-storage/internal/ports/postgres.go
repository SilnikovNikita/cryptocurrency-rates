package ports

import (
	"context"
	"cryptocurrency_rates/pkg/models"
	"cryptocurrency_rates/services/entities"
)

type Storage interface {
	SaveCurrency(ctx context.Context, currency []entities.Currency) error
	GetCurrency(ctx context.Context, pair string) (models.CurrencyDbResponse, error)
	DoesCurrencyExist(ctx context.Context, pair string) (bool, error)
}
