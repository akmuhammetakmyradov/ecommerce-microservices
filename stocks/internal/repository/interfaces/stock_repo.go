package interfaces

import (
	"context"
	"stocks/internal/models"
)

type StockRepository interface {
	AddItem(ctx context.Context, item *models.StockItem) error
	DeleteItem(ctx context.Context, sku uint32) error
	ListByLocation(ctx context.Context, location string, limit, offset int64) (models.ResultListByLocation, error)
	GetItemBySKU(ctx context.Context, sku uint32) (*models.StockItem, error)
}
