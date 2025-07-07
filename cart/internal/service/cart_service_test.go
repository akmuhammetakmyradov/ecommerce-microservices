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

type ServiceTestCase[T any] struct {
	name       string
	input      T
	setupMocks func()
	wantErr    error
}

func runServiceTests[T any](t *testing.T, cases []ServiceTestCase[T], testFn func(T) error) {
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.setupMocks != nil {
				tc.setupMocks()
			}
			err := testFn(tc.input)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func runServiceTestsWithResult[T any, R any](t *testing.T, cases []ServiceTestCase[T], testFn func(T) (R, error), checkResult func(*testing.T, R)) {
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.setupMocks != nil {
				tc.setupMocks()
			}
			res, err := testFn(tc.input)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
				checkResult(t, res)
			}
		})
	}
}

type testDeps struct {
	ctx       context.Context
	mc        *minimock.Controller
	mockRepo  *repoMocks.CartRepositoryMock
	mockStock *repoMocks.StockServiceMock
	svc       *service.Service
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()
	ctx := context.Background()
	mc := minimock.NewController(t)
	mockRepo := repoMocks.NewCartRepositoryMock(mc)
	mockStock := repoMocks.NewStockServiceMock(mc)
	svc := service.NewService(mockRepo, mockStock)

	return testDeps{
		ctx:       ctx,
		mc:        mc,
		mockRepo:  mockRepo,
		mockStock: mockStock,
		svc:       svc,
	}
}

func TestServiceAddItemToCart(t *testing.T) {
	deps := newTestDeps(t)
	input := models.CartItem{UserID: 1, SKU: 1001, Count: 1}

	tests := []ServiceTestCase[models.CartItem]{
		{
			name:  "success",
			input: input,
			setupMocks: func() {
				deps.mockStock.GetSKUMock.Return(models.StockItem{Count: 5}, nil)
				deps.mockRepo.CartItemCountMock.Return(0, nil)
				deps.mockRepo.AddItemMock.Return(nil)
			},
		},
		{
			name:  "invalid sku",
			input: input,
			setupMocks: func() {
				deps.mockStock.GetSKUMock.Return(models.StockItem{}, constants.ErrNotFound)
			},
			wantErr: constants.ErrInvalidSKU,
		},
		{
			name:  "insufficient stock",
			input: input,
			setupMocks: func() {
				deps.mockStock.GetSKUMock.Return(models.StockItem{}, nil)
			},
			wantErr: constants.ErrInsufficientStocks,
		},
		{
			name:  "unexpected error on GetSKU",
			input: input,
			setupMocks: func() {
				deps.mockStock.GetSKUMock.Return(models.StockItem{}, constants.ErrDbFail)
			},
			wantErr: constants.ErrDbFail,
		},
		{
			name:  "error in AddItem",
			input: input,
			setupMocks: func() {
				deps.mockStock.GetSKUMock.Return(models.StockItem{Count: 5}, nil)
				deps.mockRepo.AddItemMock.Return(constants.ErrDbFail)
			},
			wantErr: constants.ErrDbFail,
		},
	}

	runServiceTests(t, tests, func(i models.CartItem) error {
		return deps.svc.AddItemToCart(deps.ctx, i)
	})
}

func TestServiceListCartItems(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	userID := int64(1)

	tests := []ServiceTestCase[int64]{
		{
			name:  "success",
			input: userID,
			setupMocks: func() {
				deps.mockRepo.ListItemsMock.Return([]models.CartItem{
					{SKU: 101, Count: 2},
					{SKU: 102, Count: 1},
				}, nil)

				deps.mockStock.GetSKUMock.Set(func(ctx context.Context, sku uint32) (models.StockItem, error) {
					switch sku {
					case 101:
						return models.StockItem{Name: "ItemA", Price: 100}, nil
					case 102:
						return models.StockItem{Name: "ItemB", Price: 150}, nil
					default:
						return models.StockItem{}, constants.ErrNotFound
					}
				})
			},
		},
	}

	runServiceTestsWithResult(t, tests,
		func(userID int64) (models.CartItemsList, error) {
			return deps.svc.ListCartItems(deps.ctx, userID)
		},
		func(t *testing.T, res models.CartItemsList) {
			assert.Equal(t, uint32(350), res.TotalPrice)
			assert.Len(t, res.Items, 2)
			assert.Equal(t, "ItemA", res.Items[0].Name)
			assert.Equal(t, "ItemB", res.Items[1].Name)
		},
	)
}

func TestServiceDeleteItemFromCart(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	input := models.DeleteCartItem{UserID: 1, SKU: 101}

	tests := []ServiceTestCase[models.DeleteCartItem]{
		{
			name:  "success",
			input: input,
			setupMocks: func() {
				deps.mockRepo.DeleteCartItemMock.Return(nil)
			},
		},
		{
			name:  "no rows affected",
			input: input,
			setupMocks: func() {
				deps.mockRepo.DeleteCartItemMock.Return(constants.ErrNotRowAffected)
			},
			wantErr: constants.ErrNotFound,
		},
		{
			name:  "unexpected error",
			input: input,
			setupMocks: func() {
				deps.mockRepo.DeleteCartItemMock.Return(constants.ErrDbFail)
			},
			wantErr: constants.ErrDbFail,
		},
	}

	runServiceTests(t, tests, func(i models.DeleteCartItem) error {
		return deps.svc.DeleteItemFromCart(deps.ctx, i)
	})
}

func TestServiceClearCart(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	userID := int64(1)

	tests := []ServiceTestCase[int64]{
		{
			name:  "success",
			input: userID,
			setupMocks: func() {
				deps.mockRepo.ClearCartMock.Return(nil)
			},
		},
		{
			name:  "no rows affected",
			input: userID,
			setupMocks: func() {
				deps.mockRepo.ClearCartMock.Return(constants.ErrNotRowAffected)
			},
			wantErr: constants.ErrNotFound,
		},
		{
			name:  "unexpected error",
			input: userID,
			setupMocks: func() {
				deps.mockRepo.ClearCartMock.Return(constants.ErrDbFail)
			},
			wantErr: constants.ErrDbFail,
		},
	}

	runServiceTests(t, tests, func(i int64) error {
		return deps.svc.ClearCart(deps.ctx, i)
	})
}
