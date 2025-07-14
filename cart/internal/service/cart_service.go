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
	repo      interfaces.CartRepository
	stock     interfaces.StockService
	kafkaProd interfaces.KafkaProd
}

func NewService(repo interfaces.CartRepository, stock interfaces.StockService, kafkaProd interfaces.KafkaProd) *Service {
	return &Service{
		repo:      repo,
		stock:     stock,
		kafkaProd: kafkaProd,
	}
}

func (s *Service) AddItemToCart(ctx context.Context, params models.CartItem) error {
	log.Println("su yerik geldi -----------------------0")

	var (
		addedType      string = "cart_item_added"
		status         string = "success"
		reason         string
		isInsufficient bool
		cartId         int64
	)

	skuItem, err := s.stock.GetSKU(ctx, params.SKU)
	if err != nil {
		log.Printf("err in get sku in AddItemToCart: %v", err)
		if errors.Is(err, constants.ErrNotFound) {
			return constants.ErrInvalidSKU
		}

		return fmt.Errorf("failed to validate SKU: %w", err)
	}

	cartItemCount, err := s.repo.CartItemCount(ctx, params.UserID, params.SKU)
	if err != nil {
		log.Printf("err in CartItemCount: %v", err)
		return err
	}

	if skuItem.Count < params.Count+cartItemCount {
		reason = constants.ErrInsufficientStocks.Error()
		addedType = "cart_item_failed"
		isInsufficient = true
	}

	if !isInsufficient {
		cartId, err = s.repo.AddItem(ctx, params)
		if err != nil {
			log.Printf("err in AddItem: %v", err)
			return err
		}
	}

	log.Println("su yerik geldi -----------------------1")

	msg, timestamp, err := dto.BuildKafkaEvent(addedType, cartId, skuItem.Price, reason, status, params)
	if err != nil {
		log.Printf("err in build kafka event: %v", err)
		return err
	}
	log.Println("su yerik geldi -----------------------2")

	err = s.kafkaProd.Produce(msg, fmt.Sprint(params.SKU), timestamp)
	if err != nil {
		log.Printf("err in produce kafka msg: %v", err)
		return err
	}
	log.Println("su yerik geldi -----------------------3")

	if isInsufficient {
		return constants.ErrInsufficientStocks
	}

	return nil
}

func (s *Service) ListCartItems(ctx context.Context, userID int64) (models.CartItemsList, error) {
	var result models.CartItemsList
	var total uint32

	items, err := s.repo.ListItems(ctx, userID)
	if err != nil {
		return result, err
	}

	for _, item := range items {
		stockItem, err := s.stock.GetSKU(ctx, item.SKU)
		if err != nil {
			log.Printf("failed to fetch stock info for SKU %d: %v", item.SKU, err)
			continue
		}

		result.Items = append(result.Items, models.CartItemModel{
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

func (s *Service) ClearCart(ctx context.Context, userID int64) error {
	err := s.repo.ClearCart(ctx, userID)
	if err != nil && errors.Is(err, constants.ErrNotRowAffected) {
		return constants.ErrNotFound
	}

	return err
}
