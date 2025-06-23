package service

import (
	"context"
	"errors"
	"stocks/internal/constants"
	"stocks/internal/models"
	"stocks/internal/repository/interfaces"

	"github.com/jackc/pgx/v5"
)

type Service struct {
	repo interfaces.Repository
}

func NewService(repo interfaces.Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) AddItem(ctx context.Context, item models.StockItem) error {
	_, err := s.repo.GetSKUByID(ctx, item.SKU)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return constants.ErrInvalidSKU
		}

		return err
	}

	return s.repo.AddItem(ctx, item)
}

func (s *Service) DeleteItem(ctx context.Context, sku uint32) error {
	err := s.repo.DeleteItem(ctx, sku)
	if err != nil && errors.Is(err, constants.ErrNotRowAffected) {
		return constants.ErrNotFound
	}

	return err
}

func (s *Service) ListByLocation(ctx context.Context, params models.ListStockParams) (models.ListStock, error) {
	var result models.ListStock
	limit := params.PageSize
	offset := (params.CurrentPage - 1) * params.PageSize

	option := pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted,
	}

	err := s.repo.WithTransaction(ctx, option, func(store interfaces.Repository) error {
		items, err := store.GetItemsByLocation(ctx, params.Location, limit, offset)
		if err != nil {
			return err
		}

		count, err := store.CountItemsByLocation(ctx, params.Location)
		if err != nil {
			return err
		}

		totalPages := (count + limit - 1) / limit
		result.TotalPages = totalPages
		result.Items = items
		result.TotalCount = count
		result.PageNumber = params.CurrentPage

		return nil
	})

	if err != nil {
		return models.ListStock{}, err
	}

	return result, nil
}

func (s *Service) GetItemBySKU(ctx context.Context, sku uint32) (models.StockItem, error) {
	item, err := s.repo.GetItemBySKU(ctx, sku)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StockItem{}, constants.ErrNotFound
		}

		return models.StockItem{}, err
	}

	return item, nil
}
