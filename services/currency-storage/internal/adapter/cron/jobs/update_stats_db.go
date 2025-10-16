package jobs

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UpdateStatsDb struct {
	db             *pgxpool.Pool
	nameFunctionDb string
}

func NewUpdateStatsDb(db *pgxpool.Pool) (*UpdateStatsDb, error) {
	if db == nil {
		return nil, fmt.Errorf("NewUpdateStatsDb: db is nil")
	}

	return &UpdateStatsDb{db: db}, nil
}

func (u *UpdateStatsDb) Name() string {
	return u.nameFunctionDb
}

func (u *UpdateStatsDb) Run(ctx context.Context) error {
	query := `SELECT refresh_daily_stats()`
	_, err := u.db.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("could not run update stats job: %w", err)
	}
	return nil
}

func (u *UpdateStatsDb) Close() {
	if u.db != nil {
		u.db.Close()
	}
}
