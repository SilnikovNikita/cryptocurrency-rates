package ports

import (
	"context"
	"cryptocurrency_rates/pkg/models"
)

type GrpcQuotesProvider interface {
	FetchDbByPair(ctx context.Context, pair string) (models.CurrencyDbResponse, error)
}
