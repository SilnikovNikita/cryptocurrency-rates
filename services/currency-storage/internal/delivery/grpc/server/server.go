package server

import (
	"context"
	"cryptocurrency_rates/pkg/logger"
	"cryptocurrency_rates/services/currency-storage/internal/ports"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"net"
	"os"
	"os/signal"
	"syscall"

	"time"
)

type CryptocurrencyGrpcServer struct {
	server  *grpc.Server
	handler *GrpcCurrencyHandler
	addr    string
	log     logger.Logger
}

type Config struct {
	Addr             string
	CurrencyService  ports.CryptocurrencyStorageService
	Enablereflection bool
}

func NewGrpcServer(cfg Config, logger *logger.Logger) (*CryptocurrencyGrpcServer, error) {
	opts := []grpc.ServerOption{
		grpc.UnaryInterceptor(loggingUnaryInterceptor(logger)),
	}
	server := grpc.NewServer(opts...)

	handler := NewCurrencyHandler(cfg.CurrencyService, logger)
	handler.RegisterService(server)

	if cfg.Enablereflection {
		reflection.Register(server)
	}

	return &CryptocurrencyGrpcServer{
		server:  server,
		handler: handler,
		addr:    cfg.Addr,
		log:     *logger,
	}, nil
}

func loggingUnaryInterceptor(log *logger.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		log.Debug("gRPC server - Method: %s, Request: %s", info.FullMethod, req)

		resp, err := handler(ctx, req)
		if err != nil {
			return resp, fmt.Errorf("handle request error: %v", err)
		}

		duration := time.Since(start)
		if err != nil {
			log.Error("gRPC server - Error: %s, Duration: %s, Error: %s", info.FullMethod, duration, err)
		} else {
			log.Debug("gRPC server - Success: %s, Duration: %s", info.FullMethod, duration)
		}
		return resp, nil
	}
}

func (s *CryptocurrencyGrpcServer) Start() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}
	s.log.Info("gRPC server listening on %s", s.addr)

	go s.gracefulShutdown()
	return s.server.Serve(lis)
}

func (s *CryptocurrencyGrpcServer) gracefulShutdown() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	s.Stop()
}

func (s *CryptocurrencyGrpcServer) Stop() {
	s.log.Info("gRPC server stopping...")
	s.server.GracefulStop()
	s.log.Info("gRPC server stopped")
}
