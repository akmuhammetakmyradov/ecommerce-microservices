package service

import (
	"context"
	"stocks/internal/models"
	"stocks/internal/repository/interfaces"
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

func (s *Service) DeleteItem(ctx context.Context, sku uint64) error {
	return s.repo.DeleteItem(ctx, sku)
}

func (s *Service) ListByLocation(ctx context.Context, params *models.ListStockParams) (models.ResultListByLocation, error) {
	items, err := s.repo.ListByLocation(ctx, params)

	if err != nil {
		return models.ResultListByLocation{}, err
	}

	return items, nil
}

func (s *Service) GetItemBySKU(ctx context.Context, sku uint64) (*models.StockItem, error) {
	return s.repo.GetItemBySKU(ctx, sku)
}
