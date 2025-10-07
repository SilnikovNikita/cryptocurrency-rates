package usecase

import (
	"context"
	"cryptocurrency_rates/pkg/domain"
	"time"
)

type Provider interface {
	FetchCurrencies(ctx context.Context, currencyName ...string) ([]domain.Currency, error)
	SetPolling(minute time.Duration) error
	GetPolling() (time.Duration, error)
}
