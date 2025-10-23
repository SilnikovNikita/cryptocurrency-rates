package service

import (
	"context"
	"cryptocurrency_rates/pkg/models"
	"cryptocurrency_rates/services/currency-storage/internal/ports"
	"cryptocurrency_rates/services/entities"
	"errors"
	"fmt"
)

type CryptocurrencyStorage struct {
	consumer ports.Consumer
	db       ports.Storage
	log      ports.Logger
}

func NewCryptocurrencyStorage(consumer ports.Consumer, db ports.Storage, log ports.Logger) (*CryptocurrencyStorage, error) {
	if db == nil {
		return nil, errors.New("db is required")
	}
	if consumer == nil {
		return nil, errors.New("consumer is required")
	}
	if log == nil {
		return nil, errors.New("logger is required")
	}
	return &CryptocurrencyStorage{
		consumer: consumer,
		db:       db,
		log:      log,
	}, nil
}

func (s *CryptocurrencyStorage) SaveCurrency(ctx context.Context, currency []entities.Currency) error {
	const methodName = "CryptocurrencyStorageService.SaveCurrency"
	s.log.DebugContext(ctx, "Saving currency: ", methodName)

	if len(currency) == 0 {
		return fmt.Errorf("empty currency list")
	}
	for _, v := range currency {
		if (entities.Currency{}) == v || v.Symbol == "" {
			s.log.Error("currency is required", v.Symbol)
			return fmt.Errorf("pair is required", methodName, currency)
		}
	}

	err := s.db.SaveCurrency(ctx, currency)
	if err != nil {
		s.log.Error("Error saving currency to storage: ", err, methodName, currency)
		return err
	}
	return nil
}

func (s *CryptocurrencyStorage) GetCurrency(ctx context.Context, currencyPair string) (models.CurrencyDbResponse, error) {
	const methodName = "CryptocurrencyStorageService.FetchDbByPair"
	s.log.DebugContext(ctx, "Getting currency from storage: ", methodName)

	if currencyPair == "" {
		s.log.Error("currencyPair is required", methodName, currencyPair)
		return models.CurrencyDbResponse{}, fmt.Errorf("currencyPair is required", methodName, currencyPair)
	}

	currency, err := s.db.GetCurrency(ctx, currencyPair)
	if err != nil {
		s.log.Error("Error getting currency from storage: ", err, methodName, currencyPair)
		return models.CurrencyDbResponse{}, fmt.Errorf("error getting currency from storage", methodName, currencyPair)
	}
	return currency, nil
}

func (s *CryptocurrencyStorage) DoesCurrencyExist(ctx context.Context, pair string) (bool, error) {
	const methodName = "CryptocurrencyStorageService.DoesCurrencyExist"
	s.log.DebugContext(ctx, "Getting currency from storage: ", methodName)
	if pair == "" {
		s.log.Error("pair is required", methodName, pair)
		return false, fmt.Errorf("pair is required ", methodName, pair)
	}
	return s.db.DoesCurrencyExist(ctx, pair)
}

func (s *CryptocurrencyStorage) ConsumeAndSaveDbCurrency(ctx context.Context) error {
	const methodName = "CryptocurrencyStorageService.ConsumeCurrency"
	s.log.DebugContext(ctx, "Getting currency from storage: ", methodName)

	currencyCh, errCh := s.consumer.CunsumeCurrency(ctx)
	for {
		select {
		case currency, ok := <-currencyCh:
			if !ok {
				s.log.Error("currency channel closed")
				return fmt.Errorf("currency channel closed")
			}

			if len(currency) == 0 {
				continue
			}

			s.log.Debug("Received currency ", currency)
			err := s.db.SaveCurrency(ctx, currency)
			if err != nil {
				s.log.Error("Error saving currency to storage: ", err, methodName, currency)
				return fmt.Errorf("error saving currency to storage", methodName, currency)
			}
		case err, ok := <-errCh:
			if !ok {
				s.log.Error("error channel closed")
				return fmt.Errorf("error channel closed")
			}
			if err != nil {
				s.log.Error("Error consuming from Kafka consumer", err)
				if errors.Is(err, context.Canceled) {
					return fmt.Errorf("context canceled %w", err, methodName)
				}
			}
		}
	}

}
