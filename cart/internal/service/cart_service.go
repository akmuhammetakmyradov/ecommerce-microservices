package service

import (
	"cart/internal/constants"
	"cart/internal/dto"
	"cart/internal/models"
	"cart/internal/repository/interfaces"
	"context"
	"errors"
	"fmt"
	"log"
)

type Service struct {
	repo  interfaces.CartRepository
	stock interfaces.StockService
}

func NewService(repo interfaces.CartRepository, stock interfaces.StockService) *Service {
	return &Service{
		repo:  repo,
		stock: stock,
	}
}

func (s *Service) AddItemToCart(ctx context.Context, params models.CartItem) error {
	skuItem, err := s.stock.GetSKU(ctx, params.SKU)
	if err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			return constants.ErrInvalidSKU
		}

		return fmt.Errorf("failed to validate SKU: %w", err)
	}

	if skuItem.Count == 0 {
		return constants.ErrInsufficientStocks
	}

	return s.repo.AddItem(ctx, params)
}

func (s *Service) ListCartItems(ctx context.Context, params models.CartList) (dto.CartListResponse, error) {
	var result dto.CartListResponse
	var total uint32

	items, err := s.repo.ListItems(ctx, params.UserID)
	if err != nil {
		return result, err
	}

	for _, item := range items {
		stockItem, err := s.stock.GetSKU(ctx, item.SKU)
		if err != nil {
			log.Printf("failed to fetch stock info for SKU %d: %v", item.SKU, err)
			continue
		}

		result.Items = append(result.Items, dto.CartItemDTO{
			SKU:   item.SKU,
			Count: item.Count,
			Name:  stockItem.Name,
			Price: stockItem.Price,
		})

		total += stockItem.Price * uint32(item.Count)
	}

	result.TotalPrice = total

	return result, nil
}

func (s *Service) DeleteItemFromCart(ctx context.Context, params models.DeleteCartItem) error {
	err := s.repo.DeleteCartItem(ctx, params.UserID, params.SKU)
	if err != nil && errors.Is(err, constants.ErrNotRowAffected) {
		return constants.ErrNotFound
	}

	return err
}

func (s *Service) ClearCart(ctx context.Context, params models.ClearCart) error {
	err := s.repo.ClearCart(ctx, params.UserID)
	if err != nil && errors.Is(err, constants.ErrNotRowAffected) {
		return constants.ErrNotFound
	}

	return err
}
