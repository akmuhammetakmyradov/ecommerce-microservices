package postgres

import (
	"context"
	"errors"
	"log"
	"stocks/internal/models"
	"stocks/internal/repository/interfaces"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/jackc/pgx/v5"
)

type stockRepo struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) interfaces.StockRepository {
	return &stockRepo{db: db}
}

func (r *stockRepo) AddItem(ctx context.Context, item *models.StockItem) error {
	query := `
		INSERT INTO items (
			user_id, sku, count, name, type, price, location
		) VALUES (
			@user_id, @sku, @count, @name, @type, @price, @location
		)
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

func (r *stockRepo) DeleteItem(ctx context.Context, sku uint64) error {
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
		return errors.New("not row affected")
	}

	return nil
}

func (r *stockRepo) ListByLocation(ctx context.Context, params *models.ListStockParams) (models.ResultListByLocation, error) {
	var result models.ResultListByLocation

	query := `
		SELECT 
			id, user_id, sku, count, name, 
			type, price, location 
		FROM items 
		WHERE location = @location
		LIMIT @limit OFFSET @offset
	`
	args := pgx.NamedArgs{
		"location": params.Location,
		"limit":    params.PageSize,
		"offset":   (params.CurrentPage - 1) * params.PageSize,
	}

	rows, err := r.db.Query(ctx, query, args)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.StockItem

		err = rows.Scan(
			&item.ID, &item.UserID, &item.SKU, &item.Count,
			&item.Name, &item.Type, &item.Price, &item.Location,
		)

		if err != nil {
			log.Printf("failed to scan row in ListByLocation: %v", err)
			return nil, err
		}

		result = append(result, item)
	}

	return result, nil
}

func (r *stockRepo) GetItemBySKU(ctx context.Context, sku uint64) (*models.StockItem, error) {
	var item models.StockItem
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
		return nil, err
	}

	return &item, nil
}
