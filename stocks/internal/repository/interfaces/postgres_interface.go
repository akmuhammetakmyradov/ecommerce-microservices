package interfaces

import (
	"context"
	"stocks/internal/models"

	"github.com/jackc/pgx/v5"
)

type Repository interface {
	StockRepository
	TxRepo
}

type StockRepository interface {
	AddItem(ctx context.Context, item models.StockItem) error
	DeleteItem(ctx context.Context, sku uint32) error
	GetItemsByLocation(ctx context.Context, location string, limit, offset int64) ([]models.StockItem, error)
	CountItemsByLocation(ctx context.Context, location string) (int64, error)
	GetItemBySKU(ctx context.Context, sku uint32) (models.StockItem, error)
	GetSKUByID(ctx context.Context, skuID uint32) (models.SKU, error)
}

type TxRepo interface {
	WithTransaction(ctx context.Context, opts pgx.TxOptions, transactionFn func(store Repository) error) error
}
