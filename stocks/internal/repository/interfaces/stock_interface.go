package interfaces

import (
	"context"
	"stocks/internal/dto"
	"stocks/internal/models"
)

type StockRepository interface {
	AddItem(ctx context.Context, item *models.StockItem) error
	DeleteItem(ctx context.Context, sku uint32) error
	GetItemsByLocation(ctx context.Context, location string, limit, offset int64) ([]dto.StockItemDTO, error)
	CountItemsByLocation(ctx context.Context, location string) (int64, error)
	GetItemBySKU(ctx context.Context, sku uint32) (*models.StockItem, error)
	GetSKUByID(ctx context.Context, skuID uint32) (*models.SKU, error)
}
