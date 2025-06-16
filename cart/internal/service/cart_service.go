package service

import (
	"cart/internal/constants"
	"cart/internal/dto"
	"cart/internal/models"
	"cart/internal/repository/interfaces"
	"cart/pkg/utils"
	"context"
	"errors"
	"fmt"
	"log"
)

type Service struct {
	repo interfaces.CartRepository
}

func NewService(repo interfaces.CartRepository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) AddItemToCart(ctx context.Context, req *models.CartItem) error {
	skuItem, err := utils.GetSKU(ctx, req.SKU)

	if err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			return constants.ErrInvalidSKU
		}
		return fmt.Errorf("failed to validate SKU: %w", err)
	}

	if skuItem.Count == 0 {
		return constants.ErrInsufficientStocks
	}

	return s.repo.AddItem(ctx, req)
}

func (s *Service) ListCartItems(ctx context.Context, req *models.CartList) (*dto.CartListResponse, error) {
	var result dto.CartListResponse
	var total uint32

	items, err := s.repo.ListItems(ctx, req.UserID)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		stockItem, err := utils.GetSKU(ctx, item.SKU)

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

	return &result, nil
}

func (s *Service) DeleteItemFromCart(ctx context.Context, req *models.DeleteCartItem) error {
	err := s.repo.DeleteCartItem(ctx, req.UserID, req.SKU)

	if err != nil && errors.Is(err, constants.ErrNotRowAffected) {
		return constants.ErrNotFound
	}

	return err
}

func (s *Service) ClearCart(ctx context.Context, req *models.ClearCart) error {
	err := s.repo.ClearCart(ctx, req.UserID)

	if err != nil && errors.Is(err, constants.ErrNotRowAffected) {
		return constants.ErrNotFound
	}

	return err
}
