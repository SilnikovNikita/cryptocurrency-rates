package usecase

import (
	"context"
	"cryptocurrency_rates/pkg/domain"
	"errors"
	"fmt"
	"time"
)

type Service struct {
	provider       Provider
	kafka          KafkaProducer
	listCurrencies []string
	log            Logger
}

func NewService(provider Provider, kafka KafkaProducer, log Logger) (*Service, error) {
	listCurrencies := make([]string, 0, 50)

	if provider == nil {
		return nil, errors.New("provider can't be nil")
	}
	if kafka == nil {
		return nil, errors.New("kafka can't be nil")
	}
	return &Service{provider, kafka, listCurrencies, log}, nil
}

func (s *Service) AddCurrencies(currencies ...string) error {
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

func (s *Service) DeleteCurrencies(currencies ...string) error {
	const methodName = "DeleteCurrencies"
	s.log.Debug("Deleting currencies: ", methodName)
	if len(s.listCurrencies) == 0 {
		s.log.Error("method - ", methodName, "listCurrencies can't be empty")
		return fmt.Errorf("listCurrencies can't be empty")
	}
	if len(currencies) == 0 {
		s.log.Error("method - ", methodName, "currencies can't be empty")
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

func (s *Service) GetCurrenciesPare(ctx context.Context) ([]domain.Currency, error) {
	const methodName = "GetCurrenciesPare"
	s.log.DebugContext(ctx, "Getting currencies: ", methodName)

	currencies, err := s.provider.FetchCurrencies(ctx, s.listCurrencies...)
	if err != nil {
		s.log.ErrorContext(ctx, "Error fetching currencies: ", err)
		return nil, fmt.Errorf("can't fetch currencies: %w", err)
	}

	return currencies, nil
}

func (s *Service) SetPolling(minute time.Duration) error {
	const methodName = "SetPolling"
	s.log.Debug("Setting polling: ", methodName)
	err := s.provider.SetPolling(minute)
	if err != nil {
		s.log.Error("Error setting polling: ", err)
	}
	return err
}

func (s *Service) GetPolling() (time.Duration, error) {
	const methodName = "GetPolling"
	s.log.Debug("Getting polling: ", methodName)

	pol, err := s.provider.GetPolling()
	if err != nil {
		s.log.Error("Error getting polling: ", err)
		return 0, fmt.Errorf("can't get polling: %w", err)
	}
	return pol, nil
}

func (s *Service) Produce(ctx context.Context, currency domain.Currency) error {
	const methodName = "Produce"
	s.log.Debug("Producing currency: ", methodName)

	err := s.kafka.Produce(ctx, currency)
	if err != nil {
		s.log.Error("Error producing currency: ", err)
		return fmt.Errorf("can't produce currency: %w", err)
	}
	return nil
}

func (s *Service) Execute(ctx context.Context) error {
	const methodName = "Execute"
	s.log.DebugContext(ctx, "Executing currency: ", methodName)

	currencies, err := s.GetCurrenciesPare(ctx)
	if err != nil {
		s.log.ErrorContext(ctx, "Error getting currencies: ", err)
		return fmt.Errorf("can't fetch currencies in Execute: %w", err)
	}
	for _, currency := range currencies {
		err = s.Produce(ctx, currency)
		if err != nil {
			s.log.ErrorContext(ctx, "Error producing currency: ", err, " currency: ", currency)
			return fmt.Errorf("can't produce currency %s: %w", currency, err)
		}
	}
	return nil
}
