package stocks

import (
	"cart/internal/constants"
	"cart/internal/models"
	"cart/internal/repository/interfaces"
	stocksapi "cart/pkg/api/stocks"
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type grpcStockService struct {
	client stocksapi.StockServiceClient
	conn   *grpc.ClientConn
}

func NewGRPCStockService(serverAddr string) (interfaces.StockService, error) {
	conn, err := grpc.NewClient(serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to stock service: %w", err)
	}

	client := stocksapi.NewStockServiceClient(conn)

	return &grpcStockService{
		client: client,
		conn:   conn,
	}, nil
}

func (s *grpcStockService) GetSKU(ctx context.Context, sku uint32) (models.StockItem, error) {
	resp, err := s.client.GetStock(ctx, &stocksapi.GetStockRequest{
		Sku: sku,
	})

	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			return models.StockItem{}, constants.ErrNotFound
		}
		return models.StockItem{}, fmt.Errorf("gRPC stock service error: %w", err)
	}

	if resp.Stock == nil {
		return models.StockItem{}, constants.ErrNotFound
	}

	return models.StockItem{
		SKU:      resp.Stock.Sku,
		Name:     resp.Stock.Name,
		Type:     resp.Stock.Type,
		Count:    resp.Stock.Count,
		Price:    resp.Stock.Price,
		Location: resp.Stock.Location,
	}, nil
}

func (s *grpcStockService) Close() error {
	return s.conn.Close()
}
