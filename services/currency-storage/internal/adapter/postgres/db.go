package postgres

import (
	"context"
	"cryptocurrency_rates/pkg/models"
	"cryptocurrency_rates/services/entities"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CurrencyStorage struct {
	pool *pgxpool.Pool
}

func NewCurrencyStorage(pool *pgxpool.Pool) *CurrencyStorage {
	return &CurrencyStorage{pool: pool}
}

func (db *CurrencyStorage) Close() {
	if db.pool != nil {
		db.pool.Close()
	}
}

func (db *CurrencyStorage) SaveCurrency(ctx context.Context, currency entities.Currency) error {
	const method = "currencyStorage.SaveCurrency"

	query := `
	INSERT INTO currency_prices(symbol, price, timestamp)
	VALUES ($1, $2, $3)
	ON CONFLICT (symbol, timestamp) DO NOTHING;`

	_, err := db.pool.Exec(
		ctx,
		query,
		currency.Symbol,
		currency.Price,
		currency.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("could not execute query: %w", err, method)
	}
	return nil
}

func (db *CurrencyStorage) GetCurrency(ctx context.Context, pair string) (models.CurrencyDbResponse, error) {
	const method = "currencyStorage.GetCurrency"
	currencyDbResponse := models.CurrencyDbResponse{}

	query := `
	SELECT 
            symbol,
            min_price,
            max_price,
            (max_price - min_price) / min_price * 100 as volatility_percent
         FROM currency_daily_stats 
         WHERE symbol = $1 AND date >= CURRENT_DATE - INTERVAL '1 hour'
         ORDER BY date DESC
	`
	err := db.pool.QueryRow(ctx, query, pair).Scan(
		&currencyDbResponse.Symbol,
		&currencyDbResponse.Min_price,
		&currencyDbResponse.Max_price,
		&currencyDbResponse.Volatility_percent,
	)
	if err != nil {
		return models.CurrencyDbResponse{}, fmt.Errorf("error getting currency from storage: %w", err, method)
	}

	return currencyDbResponse, nil
}

func (db *CurrencyStorage) DoesCurrencyExist(ctx context.Context, pair string) (bool, error) {
	const method = "currencyStorage.DoesCurrencyExist"
	currencyDbResponse := models.CurrencyDbResponse{}

	query := `SELECT symbol FROM currency_prices WHERE symbol = $1`
	err := db.pool.QueryRow(ctx, query, pair).Scan(
		&currencyDbResponse.Symbol,
	)
	if err != nil {
		return false, fmt.Errorf("error getting currency from storage: %w", err, method)
	}
	return currencyDbResponse.Symbol != "", nil
}
