package server

import (
	"context"
	"cryptocurrency_rates/pkg/logger"
	pb "cryptocurrency_rates/services/currency-storage/internal/delivery/grpc/proto"
	"cryptocurrency_rates/services/currency-storage/internal/ports"
	"fmt"
	"google.golang.org/grpc"
)

type GrpcCurrencyHandler struct {
	pb.UnimplementedQuotesServiceServer
	serviceStorage ports.CryptocurrencyStorageService
	log            logger.Logger
}

func NewCurrencyHandler(serviceStorage ports.CryptocurrencyStorageService, log *logger.Logger) *GrpcCurrencyHandler {
	return &GrpcCurrencyHandler{
		serviceStorage: serviceStorage,
		log:            *log,
	}
}

func (c *GrpcCurrencyHandler) FetchDbByPair(ctx context.Context, req *pb.FetchRequest) (*pb.CurrencyResponse, error) {
	const methodName = "server.FetchDbByPair"
	c.log.Debug("Handle FetchDbByPair request: %s. Method %s", req.GetPair(), methodName)

	currency, err := c.serviceStorage.GetCurrency(ctx, req.GetPair())
	if err != nil {
		c.log.Error("Error getting currency from storage", "error", err, methodName, "pair", req.GetPair())
		return nil, fmt.Errorf("%w: %s", err, err.Error)
	}

	response := &pb.CurrencyResponse{
		Symbol:            currency.Symbol,
		CurrentPrice:      currency.Current_price,
		MinPrice:          currency.Min_price,
		MaxPrice:          currency.Max_price,
		VolatilityPercent: currency.Volatility_percent,
	}
	return response, nil
}

func (c *GrpcCurrencyHandler) RegisterService(srv *grpc.Server) {
	pb.RegisterQuotesServiceServer(srv, c)
}
