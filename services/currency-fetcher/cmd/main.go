package main

import (
	"context"
	"cryptocurrency_rates/services/currency-fetcher/internal/adapter/kafka"
	"cryptocurrency_rates/services/currency-fetcher/internal/adapter/provider"
	"cryptocurrency_rates/services/currency-fetcher/internal/config"
	"cryptocurrency_rates/services/currency-fetcher/internal/usecase"
	"cryptocurrency_rates/services/currency-fetcher/internal/usecase/scheduler"
	"cryptocurrency_rates/services/currency-fetcher/logger"
	"fmt"
)

func main() {
	ctx := context.Background()
	defer ctx.Done()

	cfg := config.LoadConfig()

	log := logger.NewLogger(cfg.Env)
	log.Info("Starting service CURRENCY-FETCHER")
	log.Debug("Logger initialized")

	producer, err := kafka.NewProducer(cfg.Kafka.Address, cfg.Kafka.Topics.CryptoTickerRaw, cfg.Kafka.Topics.CryptoErrors)
	if err != nil {
		log.Error("Error initializing Kafka producer: ", err)
	}

	client, err := provider.NewClientAPI(cfg.ClientAPI.ApiKey, cfg.ClientAPI.BaseUrl, cfg.ClientAPI.Period)
	if err != nil {
		log.Error("Error initializing ClientAPI client: ", err)
	}

	service, err := usecase.NewService(client, producer, log)
	if err != nil {
		log.Error("Error initializing Cryptocurrency-Fetcher: ", err)
	}
	//TODO Оптимизировать объявление и добавление валютных пар
	_ = service.AddCurrencies("BTC-RUB")
	period, err := service.GetPolling()
	if err != nil {
		log.Error("Error initializing Cryptocurrency-Fetcher: ", err)
		return
	}
	fmt.Println("Period", period)
	schedule := scheduler.NewScheduler(period, service.Execute)

	schedule.Start(ctx)
	log.Info("Service started")
	
	for {
		select {
		case <-ctx.Done():
			return
		default:

		}

	}
}
