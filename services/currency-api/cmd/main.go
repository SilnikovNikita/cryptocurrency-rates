package main

import (
	"cryptocurrency_rates/pkg/config"
	"cryptocurrency_rates/pkg/logger"
	"cryptocurrency_rates/services/currency-api/internal/adapter/cache"
	"cryptocurrency_rates/services/currency-api/internal/adapter/provider/grpc-client/client"
	"cryptocurrency_rates/services/currency-api/internal/delivery/handler"
	"cryptocurrency_rates/services/currency-api/internal/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	cfg := config.LoadConfig()
	log := logger.NewLogger(cfg.Env)
	log.WithGroup("CURRENCY-API")
	log.Info("Starting API...")

	redisClient, err := cache.NewRedisDb("redis:6379", "123", 600*time.Second)
	if err != nil {
		log.Error("Failed to start redis client")
		os.Exit(1)
	}
	defer redisClient.Close()

	grpcClient, err := client.NewGrpcQuotesProvider("currency-storage:8088", log)
	if err != nil {
		log.Error("Failed to start grpc client")
	}
	defer grpcClient.Close()

	currencyService, err := usecase.NewCurrencyAPI(redisClient, log, grpcClient)
	if err != nil {
		log.Error("Failed to start currency api")
	}

	currencyHandler, err := handler.NewCurrencyApiHTTP(currencyService)
	if err != nil {
		log.Error("Failed to start currency-api Handler")
	}

	router := chi.NewRouter()
	router.Use(middleware.Logger)

	router.Route("/api/v1", func(r chi.Router) {
		r.Group(func(pub chi.Router) {
			pub.Post("/rates", currencyHandler.GetCurrencyData)
		})
	})

	log.Info("Starting HTTP server")
	if err := http.ListenAndServe(":8099", router); err != nil {
		log.Error("Failed to start HTTP server")
		os.Exit(1)
	}

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt)

	<-signalCh
	log.Info("Received an interrupt, stopping services...")
}
