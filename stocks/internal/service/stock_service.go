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

func (s *Service) ListByLocation(ctx context.Context, params models.ListStockParams) (dto.ListStockResponse, error) {
	var result dto.ListStockResponse
	limit := params.PageSize
	offset := (params.CurrentPage - 1) * params.PageSize

	items, err := s.repo.GetItemsByLocation(ctx, params.Location, limit, offset)
	if err != nil {
		return result, err
	}

	count, err := s.repo.CountItemsByLocation(ctx, params.Location)
	if err != nil {
		return result, err
	}

	totalPages := (count + limit - 1) / limit

	result.TotalPages = totalPages
	result.Items = items
	result.TotalCount = count
	result.PageNumber = params.CurrentPage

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
