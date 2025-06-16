package interfaces

import (
	"context"
	"stocks/internal/models"
)

type StockRepository interface {
	AddItem(ctx context.Context, item *models.StockItem) error
	DeleteItem(ctx context.Context, sku uint64) error
	ListByLocation(ctx context.Context, params *models.ListStockParams) (models.ResultListByLocation, error)
	GetItemBySKU(ctx context.Context, sku uint64) (*models.StockItem, error)
}
