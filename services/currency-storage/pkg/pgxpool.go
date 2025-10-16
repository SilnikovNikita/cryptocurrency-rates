package pkg

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Pgxpool struct {
	*pgxpool.Pool
}

func NewPgxPool(ctx context.Context, connString string) (*Pgxpool, error) {
	if connString == "" {
		return nil, fmt.Errorf("connection string is empty")
	}

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("could not connect to postgres: %w", err)
	}
	return &Pgxpool{Pool: pool}, nil
}
