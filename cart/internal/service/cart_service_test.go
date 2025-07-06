package service_test

import (
	"cart/internal/constants"
	"cart/internal/models"
	repoMocks "cart/internal/repository/mocks"
	"cart/internal/service"
	"context"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestServiceAddItemToCart(t *testing.T) {
	ctx := context.Background()
	mc := minimock.NewController(t)

	mockRepo := repoMocks.NewCartRepositoryMock(mc)
	mockStock := repoMocks.NewStockServiceMock(mc)

	svc := service.NewService(mockRepo, mockStock)

	cartItem := models.CartItem{
		UserID: 1,
		SKU:    1001,
		Count:  1,
	}

	t.Run("successfully adds item to cart", func(t *testing.T) {
		mockStock.GetSKUMock.Return(models.StockItem{Count: 5}, nil)
		mockRepo.CartItemCountMock.Return(0, nil)
		mockRepo.AddItemMock.Return(nil)

		err := svc.AddItemToCart(ctx, cartItem)
		assert.NoError(t, err)
	})

	t.Run("invalid sku in cart", func(t *testing.T) {
		mockStock.GetSKUMock.Return(models.StockItem{}, constants.ErrNotFound)

		err := svc.AddItemToCart(ctx, cartItem)
		assert.ErrorIs(t, err, constants.ErrInvalidSKU)
	})

	t.Run("invalid sku in stock", func(t *testing.T) {
		mockStock.GetSKUMock.Return(models.StockItem{}, nil)

		err := svc.AddItemToCart(ctx, cartItem)
		assert.ErrorIs(t, err, constants.ErrInsufficientStocks)
	})

	t.Run("unexpected error on GetSKU from stock ", func(t *testing.T) {
		mockStock.GetSKUMock.Return(models.StockItem{}, constants.ErrDbFail)

		err := svc.AddItemToCart(ctx, cartItem)
		assert.ErrorIs(t, err, constants.ErrDbFail)
	})

	t.Run("error in add item to cart", func(t *testing.T) {
		mockStock.GetSKUMock.Return(models.StockItem{Count: 5}, nil)
		mockRepo.AddItemMock.Return(constants.ErrDbFail)

		err := svc.AddItemToCart(ctx, cartItem)
		assert.ErrorIs(t, err, constants.ErrDbFail)
	})
}

func TestServiceListCartItems(t *testing.T) {
	ctx := context.Background()
	mc := minimock.NewController(t)

	mockRepo := repoMocks.NewCartRepositoryMock(mc)
	mockStock := repoMocks.NewStockServiceMock(mc)

	svc := service.NewService(mockRepo, mockStock)

	userID := int64(1)

	mockRepo.ListItemsMock.Return([]models.CartItem{
		{SKU: 101, Count: 2},
		{SKU: 102, Count: 1},
	}, nil)

	mockStock.GetSKUMock.Set(func(ctx context.Context, sku uint32) (models.StockItem, error) {
		switch sku {
		case 101:
			return models.StockItem{Name: "ItemA", Price: 100}, nil
		case 102:
			return models.StockItem{Name: "ItemB", Price: 150}, nil
		default:
			return models.StockItem{}, constants.ErrNotFound
		}
	})

	result, err := svc.ListCartItems(ctx, userID)

	assert.NoError(t, err)
	assert.Equal(t, uint32(350), result.TotalPrice)
	assert.Len(t, result.Items, 2)
	assert.Equal(t, "ItemA", result.Items[0].Name)
	assert.Equal(t, "ItemB", result.Items[1].Name)
}

func TestServiceDeleteItemFromCart(t *testing.T) {
	ctx := context.Background()
	mc := minimock.NewController(t)

	mockRepo := repoMocks.NewCartRepositoryMock(mc)
	mockStock := repoMocks.NewStockServiceMock(mc)

	svc := service.NewService(mockRepo, mockStock)

	params := models.DeleteCartItem{
		UserID: 1,
		SKU:    101,
	}

	t.Run("successful delete", func(t *testing.T) {
		mockRepo.DeleteCartItemMock.Return(nil)

		err := svc.DeleteItemFromCart(ctx, params)
		assert.NoError(t, err)
	})

	t.Run("no rows affected", func(t *testing.T) {
		mockRepo.DeleteCartItemMock.Return(constants.ErrNotRowAffected)

		err := svc.DeleteItemFromCart(ctx, params)
		assert.ErrorIs(t, err, constants.ErrNotFound)
	})

	t.Run("unexpected error", func(t *testing.T) {
		mockRepo.DeleteCartItemMock.Return(constants.ErrDbFail)

		err := svc.DeleteItemFromCart(ctx, params)
		assert.ErrorIs(t, err, constants.ErrDbFail)
	})
}

func TestServiceClearCart(t *testing.T) {
	ctx := context.Background()
	mc := minimock.NewController(t)

	mockRepo := repoMocks.NewCartRepositoryMock(mc)
	mockStock := repoMocks.NewStockServiceMock(mc)

	svc := service.NewService(mockRepo, mockStock)

	userID := int64(1)

	t.Run("successful clear", func(t *testing.T) {
		mockRepo.ClearCartMock.Return(nil)

		err := svc.ClearCart(ctx, userID)
		assert.NoError(t, err)
	})

	t.Run("no rows affected", func(t *testing.T) {
		mockRepo.ClearCartMock.Return(constants.ErrNotRowAffected)

		err := svc.ClearCart(ctx, userID)
		assert.ErrorIs(t, err, constants.ErrNotFound)
	})

	t.Run("unexpected error", func(t *testing.T) {
		mockRepo.ClearCartMock.Return(constants.ErrDbFail)

		err := svc.ClearCart(ctx, userID)
		assert.ErrorIs(t, err, constants.ErrDbFail)
	})
}
