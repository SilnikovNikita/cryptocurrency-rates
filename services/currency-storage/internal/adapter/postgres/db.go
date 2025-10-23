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

func (db *CurrencyStorage) SaveCurrency(ctx context.Context, currencies []entities.Currency) error {
	const method = "currencyStorage.SaveCurrency"

	query := `
	INSERT INTO currency_prices(symbol, price, timestamp)
	SELECT * FROM UNNEST($1::text[], $2::numeric[], $3::timestamp[])
	ON CONFLICT (symbol, timestamp) DO NOTHING;`

	symbols := make([]string, len(currencies))
	prices := make([]float64, len(currencies))
	timestamps := make([]string, len(currencies))

	for i, c := range currencies {
		symbols[i] = c.Symbol
		prices[i] = c.Price
		timestamps[i] = c.Timestamp
	}
	_, err := db.pool.Exec(
		ctx,
		query,
		symbols,
		prices,
		timestamps,
	)
	if err != nil {
		return fmt.Errorf("%s: could not execute query: %w", method, err)
	}
	return nil
}

func (db *CurrencyStorage) GetCurrency(ctx context.Context, pair string) (models.CurrencyDbResponse, error) {
	const method = "currencyStorage.FetchDbByPair"
	currencyDbResponse := models.CurrencyDbResponse{}

	query := `
	SELECT 
    cds.symbol,
    cp.price as current_price,
    MIN(cds.min_price) as min_price,
    MAX(cds.max_price) as max_price,
    (MAX(cds.max_price) - MIN(cds.min_price)) / MIN(cds.min_price) * 100 as volatility_percent
FROM currency_daily_stats cds
LEFT JOIN currency_prices cp ON cds.symbol = cp.symbol 
    AND cp.timestamp = (SELECT MAX(timestamp) FROM currency_prices WHERE symbol = cds.symbol)
WHERE cds.symbol = $1 AND cds.date >= CURRENT_DATE - INTERVAL '1 hour'
GROUP BY cds.symbol, cp.price
ORDER BY MAX(cds.date) DESC
	`
	err := db.pool.QueryRow(ctx, query, pair).Scan(
		&currencyDbResponse.Symbol,
		&currencyDbResponse.Current_price,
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
