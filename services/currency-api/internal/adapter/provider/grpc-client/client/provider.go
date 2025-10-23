package client

import (
	"context"
	"cryptocurrency_rates/pkg/logger"
	"cryptocurrency_rates/pkg/models"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"time"

	pb "cryptocurrency_rates/services/currency-api/internal/adapter/provider/grpc-client/proto"
)

type GrpcQuotesProvider struct {
	client pb.QuotesServiceClient
	conn   *grpc.ClientConn
	log    logger.Logger
}

func NewGrpcQuotesProvider(addr string, log *logger.Logger) (*GrpcQuotesProvider, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	loggingInterceptor := createLoggingInterceptor(log)

	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(loggingInterceptor),
	)
	if err != nil {
		return nil, fmt.Errorf("could not create grpc client: %w", err)
	}
	if !conn.WaitForStateChange(ctx, connectivity.Ready) {
		conn.Close()
		return nil, fmt.Errorf("could not connect to grpc client")
	}

	client := pb.NewQuotesServiceClient(conn)

	return &GrpcQuotesProvider{
		client,
		conn,
		*log,
	}, nil
}

func (p *GrpcQuotesProvider) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

func (p *GrpcQuotesProvider) FetchDbByPair(ctx context.Context, pair string) (models.CurrencyDbResponse, error) {
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
	}

	req := &pb.FetchRequest{Pair: pair}

	resp, err := p.client.FetchDbByPair(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.DeadlineExceeded:
				return models.CurrencyDbResponse{}, fmt.Errorf("request timeout: %w", st.Message())
			case codes.Unavailable:
				return models.CurrencyDbResponse{}, fmt.Errorf("request unavailable: %w", st.Message())
			default:
				return models.CurrencyDbResponse{}, fmt.Errorf("unknown error: [%w]: %w", st.Code(), st.Message())
			}
		}
		return models.CurrencyDbResponse{}, fmt.Errorf("could not fetch db by pair: %w", err)
	}

	currency := models.CurrencyDbResponse{
		Symbol:             resp.GetSymbol(),
		Current_price:      resp.GetCurrentPrice(),
		Min_price:          resp.GetMinPrice(),
		Max_price:          resp.GetMaxPrice(),
		Volatility_percent: resp.GetVolatilityPercent(),
	}
	return currency, nil
}

func createLoggingInterceptor(log *logger.Logger) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {

		start := time.Now()
		log.Debug("gRPC request started", "method", method, "request", req)

		err := invoker(ctx, method, req, reply, cc, opts...)
		duration := time.Since(start)

		if err != nil {
			if st, ok := status.FromError(err); ok {
				log.Error(
					"gRPC request failed",
					"method", method,
					"duration", duration,
					"status_code", st.Code(),
					"status_message", st.Message(),
				)
			} else {
				log.Debug(
					"gRPC request completed",
					"method", method,
					"duration", duration,
				)
			}
			return err
		}
		return nil
	}
}
