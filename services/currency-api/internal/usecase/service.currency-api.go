package usecase

import (
	"context"
	"cryptocurrency_rates/services/currency-api/internal/ports"
	"cryptocurrency_rates/services/entities"
	"fmt"
	"golang.org/x/sync/singleflight"
)

type CurrencyAPI struct {
	cache        ports.Cache
	log          ports.Logger
	grpcProvider ports.GrpcQuotesProvider
}

func NewCurrencyAPI(cache ports.Cache, log ports.Logger, grpcProvider ports.GrpcQuotesProvider) (*CurrencyAPI, error) {
	if cache == nil {
		return nil, fmt.Errorf("cache is nil")
	}
	if log == nil {
		return nil, fmt.Errorf("logger is nil")
	}
	if grpcProvider == nil {
		return nil, fmt.Errorf("grpcProvider is nil")
	}
	return &CurrencyAPI{cache, log, grpcProvider}, nil
}

func (s *CurrencyAPI) getDataFromGrpcWithSingleflight(ctx context.Context, currencyPair string) (entities.Currency, error) {
	const method = "service.getDataFromGrpcWithSingleflight"
	var group singleflight.Group
	result, err, _ := group.Do(currencyPair, func() (interface{}, error) {
		data, err := s.grpcProvider.FetchDbByPair(ctx, currencyPair)
		if err != nil {
			return nil, fmt.Errorf("error fetching currency data for pair %s: %w", currencyPair, err, method)
		}
		return data, nil
	})
	if err != nil {
		return entities.Currency{}, fmt.Errorf("error fetching currency data from Db %s: %w", currencyPair, err, method)
	}
	return result.(entities.Currency), nil
}

func (s *CurrencyAPI) GetQuotesByPair(ctx context.Context, currencyPair string) (entities.Currency, error) {
	const method = "service.currency-api.GetQuotesByPair"
	if currencyPair == "" {
		s.log.Error("err currency pair is empty", method, currencyPair)
		return entities.Currency{}, fmt.Errorf("currency pair is empty", method)
	}

	currency, err := s.cache.GetQuotesByPair(ctx, currencyPair)
	if (entities.Currency{} == currency) || (err != nil) {
		currencyFromDb, err := s.getDataFromGrpcWithSingleflight(ctx, currencyPair)
		if (entities.Currency{} == currencyFromDb) || (err != nil) {
			return entities.Currency{}, fmt.Errorf("error fetching currency data from Db %s: %w", currencyPair, err, method)
		}

		err = s.cache.SetQuotesByPair(ctx, currencyFromDb)
		if err != nil {
			return entities.Currency{}, fmt.Errorf("error refresh cache currency %s: %w", currencyPair, err, method)
		}
		return currencyFromDb, nil
	}

	return currency, nil
}
