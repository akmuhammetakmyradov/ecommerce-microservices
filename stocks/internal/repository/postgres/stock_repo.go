package postgres

import (
	"context"
	"log"
	"stocks/internal/constants"
	"stocks/internal/models"
	"stocks/internal/repository/interfaces"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type stockRepo struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) interfaces.StockRepository {
	return &stockRepo{db: db}
}

func (r *stockRepo) AddItem(ctx context.Context, item models.StockItem) error {
	query := `
		INSERT INTO items (
			user_id, sku, count, name, type, price, location
		) VALUES (
			@user_id, @sku, @count, @name, @type, @price, @location
		) ON CONFLICT (user_id, sku) DO UPDATE SET
		count = EXCLUDED.count,
		name = EXCLUDED.name,
		type = EXCLUDED.type,
		price = EXCLUDED.price,
		location = EXCLUDED.location,
		updated_at = CURRENT_TIMESTAMP
	`
	args := pgx.NamedArgs{
		"user_id":  item.UserID,
		"sku":      item.SKU,
		"count":    item.Count,
		"name":     item.Name,
		"type":     item.Type,
		"price":    item.Price,
		"location": item.Location,
	}
	_, err := r.db.Exec(ctx, query, args)

	return err
}

func (r *stockRepo) DeleteItem(ctx context.Context, sku uint32) error {
	query := "DELETE FROM items WHERE sku = @sku"

	args := pgx.NamedArgs{
		"sku": sku,
	}

	cmdTag, err := r.db.Exec(ctx, query, args)
	if err != nil {
		log.Printf("failed to execute query in DeleteItem error: %v", err)
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return constants.ErrNotRowAffected
	}

	return nil
}

func (r *stockRepo) GetItemsByLocation(ctx context.Context, tx pgx.Tx, location string, limit, offset int64) ([]models.StockItem, error) {
	var result []models.StockItem

	query := `
		SELECT 
			sku, count, name, 
			type, price, location 
		FROM items 
		WHERE location = @location
		LIMIT @limit OFFSET @offset
	`
	args := pgx.NamedArgs{
		"location": location,
		"limit":    limit,
		"offset":   offset,
	}

	rows, err := tx.Query(ctx, query, args)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item DbStockItem

		err = rows.Scan(
			&item.SKU, &item.Count, &item.Name,
			&item.Type, &item.Price, &item.Location,
		)

		if err != nil {
			log.Printf("failed to scan row in ListByLocation: %v", err)
			return nil, err
		}

		result = append(result, item.ToDomain())
	}

	return result, nil
}

func (r *stockRepo) CountItemsByLocation(ctx context.Context, tx pgx.Tx, location string) (int64, error) {
	var count int64

	query := `SELECT COUNT(*) FROM items WHERE location = @location`

	args := pgx.NamedArgs{
		"location": location,
	}

	err := tx.QueryRow(ctx, query, args).Scan(&count)
	if err != nil {
		log.Printf("failed to count items by location: %v", err)
		return 0, err
	}

	return count, nil
}

func (r *stockRepo) GetItemBySKU(ctx context.Context, sku uint32) (models.StockItem, error) {
	var item DbStockItem
	query := `
		SELECT 
			id, user_id, sku, count, name, 
			type, price, location
		FROM items 
		WHERE sku = @sku
	`
	args := pgx.NamedArgs{
		"sku": sku,
	}

	err := r.db.QueryRow(ctx, query, args).Scan(
		&item.ID, &item.UserID, &item.SKU, &item.Count,
		&item.Name, &item.Type, &item.Price, &item.Location,
	)

	if err != nil {
		log.Printf("GetItem query failed for sku %d: %v", sku, err)
		return models.StockItem{}, err
	}

	return item.ToDomain(), nil
}

func (r *stockRepo) GetSKUByID(ctx context.Context, skuID uint32) (models.SKU, error) {
	var sku DbSKU
	query := `SELECT sku_id, name, type FROM sku WHERE sku_id = @sku_id`

	args := pgx.NamedArgs{
		"sku_id": skuID,
	}

	err := r.db.QueryRow(ctx, query, args).Scan(&sku.SKUID, &sku.Name, &sku.Type)
	if err != nil {
		return models.SKU{}, err
	}

	return sku.ToDomain(), nil
}

func (r *stockRepo) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted,
	})
}
