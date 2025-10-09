package main

import (
	"context"
	"cryptocurrency_rates/services/currency-fetcher/internal/adapter/kafka"
	"cryptocurrency_rates/services/currency-fetcher/internal/adapter/provider"
	"cryptocurrency_rates/services/currency-fetcher/internal/config"
	"cryptocurrency_rates/services/currency-fetcher/internal/usecase"
	"cryptocurrency_rates/services/currency-fetcher/internal/usecase/scheduler"
	"cryptocurrency_rates/services/currency-fetcher/logger"
	"os"
	"os/signal"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := config.LoadConfig()

	log := logger.NewLogger(cfg.Env)
	log.Info("Starting service CURRENCY-FETCHER")
	log.Debug("Logger initialized")

	producer, err := kafka.NewProducer(cfg.Kafka.Address, cfg.Kafka.Topics.CryptoTickerRaw, cfg.Kafka.Topics.CryptoErrors)
	if err != nil {
		log.Error("Error initializing Kafka producer: ", err)
	}

	client, err := provider.NewClientAPI(cfg.ClientAPI.ApiKey, cfg.ClientAPI.BaseUrl)
	if err != nil {
		log.Error("Error initializing ClientAPI client: ", err)
	}

	service, err := usecase.NewService(client, producer, log)
	if err != nil {
		log.Error("Error initializing Cryptocurrency-Fetcher: ", err)
	}
	//TODO Оптимизировать объявление и добавление валютных пар
	currencyPair := []string{"BTC-RUB"}
	err = service.AddCurrencies(currencyPair)
	if err != nil {
		log.Error("Error add currencies to Cryptocurrency-Fetcher: ", err)
	}

	period := cfg.Period
	schedule := scheduler.NewScheduler(period, service.Execute)

	schedule.Start(ctx)
	log.Info("Service started")

	exit := make(chan os.Signal, 1)
	signal.Notify(exit, os.Interrupt)
	go func() {
		select {
		case err := <-exit:
			cancel()
			log.Error("Service exited with error: ", err)
			return
		}
	}()
	<-ctx.Done()
}
