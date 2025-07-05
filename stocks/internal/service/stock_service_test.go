package service_test

import (
	"context"
	"testing"

	"stocks/internal/constants"
	"stocks/internal/models"
	repoMocks "stocks/internal/repository/mocks"
	"stocks/internal/service"
	tmMocks "stocks/internal/service/mocks"

	"github.com/gojuno/minimock/v3"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
)

func TestServiceAddItem(t *testing.T) {
	ctx := context.Background()
	mc := minimock.NewController(t)

	mockRepo := repoMocks.NewStockRepositoryMock(mc)
	mockTM := tmMocks.NewManagerMock(mc)

	svc := service.NewService(mockRepo, mockTM)

	stockItem := models.StockItem{
		SKU:      123,
		UserID:   1,
		Count:    5,
		Price:    100,
		Location: "ashgabat",
	}

	t.Run("successfully adds item", func(t *testing.T) {
		mockTM.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
			return f(ctx)
		})

		mockRepo.GetSKUByIDMock.Return(models.SKU{SKUID: 123, UserID: nil}, nil)
		mockRepo.AddItemMock.Return(nil)

		err := svc.AddItem(ctx, stockItem)
		assert.NoError(t, err)
	})

	t.Run("sku not found returns ErrInvalidSKU", func(t *testing.T) {
		mockTM.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
			return f(ctx)
		})

		mockRepo.GetSKUByIDMock.Return(models.SKU{}, pgx.ErrNoRows)

		err := svc.AddItem(ctx, stockItem)
		assert.ErrorIs(t, err, constants.ErrInvalidSKU)
	})

	t.Run("sku belongs to different user returns ErrAlreadyAdded", func(t *testing.T) {
		otherUserID := int64(999)
		mockTM.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
			return f(ctx)
		})

		mockRepo.GetSKUByIDMock.Return(models.SKU{SKUID: 123, UserID: &otherUserID}, nil)

		err := svc.AddItem(ctx, stockItem)
		assert.ErrorIs(t, err, constants.ErrAlreadyAdded)
	})

	t.Run("unexpected error from GetSKUByID", func(t *testing.T) {
		mockTM.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
			return f(ctx)
		})

		mockRepo.GetSKUByIDMock.Return(models.SKU{}, constants.ErrDbFail)

		err := svc.AddItem(ctx, stockItem)
		assert.EqualError(t, err, constants.ErrDbFail.Error())
	})

	t.Run("error in AddItem", func(t *testing.T) {
		mockTM.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
			return f(ctx)
		})

		mockRepo.GetSKUByIDMock.Return(models.SKU{SKUID: 123, UserID: nil}, nil)
		mockRepo.AddItemMock.Return(constants.ErrDbFail)

		err := svc.AddItem(ctx, stockItem)
		assert.EqualError(t, err, constants.ErrDbFail.Error())
	})
}

func TestServiceDeleteItem(t *testing.T) {
	ctx := context.Background()
	mc := minimock.NewController(t)

	mockRepo := repoMocks.NewStockRepositoryMock(mc)
	mockTM := tmMocks.NewManagerMock(mc)

	svc := service.NewService(mockRepo, mockTM)

	t.Run("successful delete", func(t *testing.T) {
		mockRepo.DeleteItemMock.Return(nil)

		err := svc.DeleteItem(ctx, 123)
		assert.NoError(t, err)
	})

	t.Run("not found returns ErrNotFound", func(t *testing.T) {
		mockRepo.DeleteItemMock.Return(constants.ErrNotRowAffected)

		err := svc.DeleteItem(ctx, 123)
		assert.ErrorIs(t, err, constants.ErrNotFound)
	})

	t.Run("unexpected error", func(t *testing.T) {
		mockRepo.DeleteItemMock.Return(constants.ErrDbFail)

		err := svc.DeleteItem(ctx, 123)
		assert.EqualError(t, err, constants.ErrDbFail.Error())
	})
}

func TestServiceGetItemBySKU(t *testing.T) {
	ctx := context.Background()
	mc := minimock.NewController(t)

	mockRepo := repoMocks.NewStockRepositoryMock(mc)
	mockTM := tmMocks.NewManagerMock(mc)

	svc := service.NewService(mockRepo, mockTM)

	t.Run("successfully gets item", func(t *testing.T) {
		expected := models.StockItem{SKU: 123, Count: 10}
		mockRepo.GetItemBySKUMock.Return(expected, nil)

		item, err := svc.GetItemBySKU(ctx, 123)
		assert.NoError(t, err)
		assert.Equal(t, expected, item)
	})

	t.Run("not found returns ErrNotFound", func(t *testing.T) {
		mockRepo.GetItemBySKUMock.Return(models.StockItem{}, pgx.ErrNoRows)

		_, err := svc.GetItemBySKU(ctx, 123)
		assert.ErrorIs(t, err, constants.ErrNotFound)
	})

	t.Run("unexpected error", func(t *testing.T) {
		mockRepo.GetItemBySKUMock.Return(models.StockItem{}, constants.ErrDbFail)

		_, err := svc.GetItemBySKU(ctx, 123)
		assert.EqualError(t, err, constants.ErrDbFail.Error())
	})
}

func TestServiceListByLocation(t *testing.T) {
	ctx := context.Background()
	mc := minimock.NewController(t)

	mockRepo := repoMocks.NewStockRepositoryMock(mc)
	mockTM := tmMocks.NewManagerMock(mc)

	svc := service.NewService(mockRepo, mockTM)

	params := models.ListStockParams{
		UserID:      1,
		Location:    "ashgabat",
		CurrentPage: 2,
		PageSize:    5,
	}

	mockItems := []models.StockItem{
		{SKU: 1, Count: 10},
		{SKU: 2, Count: 20},
	}

	var mockCount int64 = 12

	t.Run("successfully lists items", func(t *testing.T) {
		mockTM.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
			return f(ctx)
		})

		mockRepo.GetItemsByLocationMock.Return(mockItems, nil)
		mockRepo.CountItemsByLocationMock.Return(mockCount, nil)

		result, err := svc.ListByLocation(ctx, params)

		assert.NoError(t, err)
		assert.Equal(t, mockCount, result.TotalCount)
		assert.Equal(t, int64(3), result.TotalPages)
		assert.Equal(t, int64(2), result.PageNumber)
		assert.Equal(t, mockItems, result.Items)
	})

	t.Run("error in GetItemsByLocation", func(t *testing.T) {
		mockTM.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
			return f(ctx)
		})

		mockRepo.GetItemsByLocationMock.Return(nil, constants.ErrDbFail)

		_, err := svc.ListByLocation(ctx, params)
		assert.EqualError(t, err, constants.ErrDbFail.Error())
	})

	t.Run("error in CountItemsByLocation", func(t *testing.T) {
		mockTM.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
			return f(ctx)
		})

		mockRepo.GetItemsByLocationMock.Return(mockItems, nil)
		mockRepo.CountItemsByLocationMock.Return(0, constants.ErrDbFail)

		_, err := svc.ListByLocation(ctx, params)
		assert.EqualError(t, err, constants.ErrDbFail.Error())
	})
}
