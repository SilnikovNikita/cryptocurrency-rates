package cache

import (
	"context"
	"cryptocurrency_rates/pkg/models"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

type RedisDb struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisDb(addr, password string, ttl time.Duration) (*RedisDb, error) {
	if addr == "" {
		return nil, fmt.Errorf("no redis addr provided")
	}
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       0,
	})
	return &RedisDb{client: client, ttl: ttl}, nil
}

func (r *RedisDb) GetQuotesByPair(ctx context.Context, currencyPair string) (models.CurrencyDbResponse, error) {
	val, err := r.client.Get(ctx, currencyPair).Result()
	if err != nil {
		return models.CurrencyDbResponse{}, fmt.Errorf("error fetching currency data from Redis: %w", err)
	}
	var currency models.CurrencyDbResponse
	err = json.Unmarshal([]byte(val), &currency)
	if err != nil {
		return models.CurrencyDbResponse{}, fmt.Errorf("error unmarshalling currency data from Redis: %w", err)
	}
	return currency, nil
}

func (r *RedisDb) SetQuotesByPair(ctx context.Context, currency models.CurrencyDbResponse) error {
	data, err := json.Marshal(currency)
	if err != nil {
		return fmt.Errorf("error marshalling currency data: %w", err)
	}
	err = r.client.Set(ctx, currency.Symbol, data, r.ttl).Err()
	if err != nil {
		return fmt.Errorf("cache redis set error: %w", err)
	}
	return nil
}

func (r *RedisDb) Close() error {
	if r.client != nil {
		return r.client.Close()
	}
	return nil
}
