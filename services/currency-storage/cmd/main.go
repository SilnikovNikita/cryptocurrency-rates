package main

import (
	"context"
	"cryptocurrency_rates/pkg/config"
	"cryptocurrency_rates/pkg/logger"
	"cryptocurrency_rates/services/currency-storage/internal/adapter/cron"
	"cryptocurrency_rates/services/currency-storage/internal/adapter/cron/jobs"
	"cryptocurrency_rates/services/currency-storage/internal/adapter/kafka"
	"cryptocurrency_rates/services/currency-storage/internal/adapter/postgres"
	"cryptocurrency_rates/services/currency-storage/internal/delivery/grpc/server"
	"cryptocurrency_rates/services/currency-storage/internal/usecase/service"
	"cryptocurrency_rates/services/currency-storage/pkg"

	"fmt"
	"os"
	"os/signal"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := config.LoadConfig()
	log := logger.NewLogger(cfg.Env)
	log.WithGroup("CURRENCY-STORAGE")
	log.Info("Starting service CURRENCY-STORAGE")

	consumer, err := kafka.NewConsumer(cfg.Kafka.Address, cfg.Kafka.Topics.CryptoTickerRaw, cfg.Kafka.ConsumerGroup.Storage)
	if err != nil {
		log.Error("Error initializing Kafka consumer", err)
		os.Exit(1)
	}
	connString := fmt.Sprintf("user=%s password=%s host=%s port=%s dbname=%s sslmode=disable",
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.Database)
	pgxPool, err := pkg.NewPgxPool(ctx, connString)
	if err != nil {
		log.Error("Error initializing pgxPool", err)
		os.Exit(1)
	}
	db := postgres.NewCurrencyStorage(pgxPool.Pool)

	schedule := cron.NewSchedule(log)
	job, err := jobs.NewUpdateStatsDb(pgxPool.Pool)
	if err != nil {
		log.Error("Error initializing job's", err)
		os.Exit(1)
	}

	err = schedule.AddJob("0 */5 * * * *", job)
	if err != nil {
		log.Error("Error initializing update stats job", err)
		os.Exit(1)
	}
	go schedule.Start()
	defer schedule.Stop()

	serviceStorage, err := service.NewCryptocurrencyStorage(consumer, db, log)

	go func() {
		err = serviceStorage.ConsumeAndSaveDbCurrency(ctx)
		if err != nil {
			log.Error("Error initializing service Storage", err)
			os.Exit(1)
		}
	}()

	grpcServerConfig := server.Config{
		Addr:             "0.0.0.0:8088",
		CurrencyService:  serviceStorage,
		Enablereflection: true,
	}
	grpcServer, err := server.NewGrpcServer(grpcServerConfig, log)
	if err != nil {
		log.Error("Error initializing grpcServer", err)
	}
	if err := grpcServer.Start(); err != nil {
		log.Error("Error starting grpcServer", err)
	}

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt)

	<-signalCh
	log.Info("Received an interrupt, stopping services...")
}
