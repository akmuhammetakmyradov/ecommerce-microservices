package service

import (
	"context"
	"errors"
	"stocks/internal/constants"
	"stocks/internal/dto"
	"stocks/internal/models"
	"stocks/internal/repository/interfaces"

	"github.com/jackc/pgx"
)

type Service struct {
	repo interfaces.StockRepository
}

func NewService(repo interfaces.StockRepository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) AddItem(ctx context.Context, item *models.StockItem) error {
	return s.repo.AddItem(ctx, item)
}

func (s *Service) DeleteItem(ctx context.Context, sku uint32) error {
	return s.repo.DeleteItem(ctx, sku)
}

func (s *Service) ListByLocation(ctx context.Context, params *dto.ListStockRequest) (models.ResultListByLocation, error) {
	limit := params.PageSize
	offset := (params.CurrentPage - 1) * params.PageSize

	return s.repo.ListByLocation(ctx, params.Location, limit, offset)
}

func (s *Service) GetItemBySKU(ctx context.Context, sku uint32) (*models.StockItem, error) {
	item, err := s.repo.GetItemBySKU(ctx, sku)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, constants.ErrNotFound
		}
		return nil, err
	}

	return item, nil
}
