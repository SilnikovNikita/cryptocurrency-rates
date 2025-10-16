package usecase

import (
	"context"
	"cryptocurrency_rates/services/currency-fetcher/internal/usecase/ports"
	"errors"
	"fmt"
)

type Service struct {
	provider       ports.Provider
	kafka          ports.KafkaProducer
	listCurrencies []string
	log            ports.Logger
}

func NewService(provider ports.Provider, kafka ports.KafkaProducer, log ports.Logger) (*Service, error) {
	listCurrencies := make([]string, 0, 50)

	if provider == nil {
		return nil, errors.New("provider can't be nil")
	}
	if kafka == nil {
		return nil, errors.New("kafka can't be nil")
	}
	return &Service{provider, kafka, listCurrencies, log}, nil
}

func (s *Service) AddCurrencies(currencies []string) error {
	const methodName = "AddCurrencies"
	s.log.Debug("Adding currencies: ", methodName)

	if len(s.listCurrencies) >= 50 || (len(currencies)+len(s.listCurrencies)) >= 50 {
		err := errors.New("too many currencies")
		s.log.Error("Too many currencies: ", err, "method - ", methodName)
		return fmt.Errorf("listCurrencies can't be more than 50 currencies %w", err)
	}
	s.listCurrencies = append(s.listCurrencies, currencies...)
	return nil
}

func (s *Service) DeleteCurrencies(currencies []string) error {
	const methodName = "DeleteCurrencies"
	s.log.Debug("Deleting currencies: ", methodName)
	if len(s.listCurrencies) == 0 {
		s.log.Error("method - ", methodName, "listCurrencies can't be empty")
		return fmt.Errorf("listCurrencies can't be empty")
	}
	if len(currencies) == 0 {
		s.log.Error("method - ", methodName, "arg currencies can't be empty")
		return fmt.Errorf("currencies can't be empty")
	}

	currenciesToDelete := make(map[string]bool)
	for _, c := range currencies {
		s.log.Debug("Deleting currency ", c)
		currenciesToDelete[c] = true
	}

	result := make([]string, 0, len(s.listCurrencies))

	for _, c := range s.listCurrencies {
		if !currenciesToDelete[c] {
			result = append(result, c)
		}
	}
	s.listCurrencies = result
	return nil
}

func (s *Service) Execute(ctx context.Context) error {
	const methodName = "Execute"
	s.log.DebugContext(ctx, "Executing currency: ", methodName)

	currencies, err := s.provider.FetchCurrencies(ctx, s.listCurrencies)
	if err != nil {
		s.log.ErrorContext(ctx, "Error getting currencies: ", err)
		return fmt.Errorf("can't fetch currencies in Execute: %w", err)
	}

	for _, currency := range currencies {
		err = s.kafka.Produce(ctx, currency)
		if err != nil {
			s.log.ErrorContext(ctx, "Error producing currency: ", err, " currency: ", currency)
			return fmt.Errorf("can't produce currency %s: %w", currency, err)
		}
	}
	return nil
}
