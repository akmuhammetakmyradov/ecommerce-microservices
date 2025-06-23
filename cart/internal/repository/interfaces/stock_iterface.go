package interfaces

import (
	"cart/internal/dto"
	"context"
)

type StockService interface {
	GetSKU(ctx context.Context, sku uint32) (dto.StockItemResponse, error)
}
