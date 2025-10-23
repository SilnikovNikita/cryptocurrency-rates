package ports

import (
	"context"
	"cryptocurrency_rates/services/entities"
)

type GrpcQuotesProvider interface {
	FetchDbByPair(ctx context.Context, pair string) (entities.Currency, error)
}
