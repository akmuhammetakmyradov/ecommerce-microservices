package service_test

import (
	"context"
	"stocks/internal/constants"
	"stocks/internal/models"
	repoMocks "stocks/internal/repository/mocks"
	"stocks/internal/service"
	tmMocks "stocks/internal/service/mocks"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
)

type testDeps struct {
	repo *repoMocks.StockRepositoryMock
	tm   *tmMocks.ManagerMock
	svc  *service.Service
}

func newTestDeps(t *testing.T) testDeps {
	mc := minimock.NewController(t)
	repo := repoMocks.NewStockRepositoryMock(mc)
	tm := tmMocks.NewManagerMock(mc)
	svc := service.NewService(repo, tm)
	return testDeps{repo, tm, svc}
}

func TestServiceAddItem(t *testing.T) {
	t.Parallel()

	stock := models.StockItem{
		SKU:      123,
		UserID:   1,
		Count:    5,
		Price:    100,
		Location: "ashgabat",
	}

	tests := []struct {
		name      string
		input     models.StockItem
		mockSetup func(d testDeps)
		wantErr   error
	}{
		{
			name:  "success",
			input: stock,
			mockSetup: func(d testDeps) {
				d.tm.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.GetSKUByIDMock.Return(models.SKU{SKUID: 123, UserID: nil}, nil)
				d.repo.AddItemMock.Return(nil)
			},
		},
		{
			name:  "sku not found",
			input: stock,
			mockSetup: func(d testDeps) {
				d.tm.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.GetSKUByIDMock.Return(models.SKU{}, pgx.ErrNoRows)
			},
			wantErr: constants.ErrInvalidSKU,
		},
		{
			name:  "already added",
			input: stock,
			mockSetup: func(d testDeps) {
				d.tm.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				otherUserID := int64(999)
				d.repo.GetSKUByIDMock.Return(models.SKU{SKUID: 123, UserID: &otherUserID}, nil)
			},
			wantErr: constants.ErrAlreadyAdded,
		},
		{
			name:  "GetSKUByID db fail",
			input: stock,
			mockSetup: func(d testDeps) {
				d.tm.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.GetSKUByIDMock.Return(models.SKU{}, constants.ErrDbFail)
			},
			wantErr: constants.ErrDbFail,
		},
		{
			name:  "AddItem db fail",
			input: stock,
			mockSetup: func(d testDeps) {
				d.tm.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error {
					return f(ctx)
				})
				d.repo.GetSKUByIDMock.Return(models.SKU{SKUID: 123, UserID: nil}, nil)
				d.repo.AddItemMock.Return(constants.ErrDbFail)
			},
			wantErr: constants.ErrDbFail,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := newTestDeps(t)
			tc.mockSetup(d)
			err := d.svc.AddItem(context.Background(), tc.input)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestServiceDeleteItem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		sku       uint32
		mockSetup func(d testDeps)
		wantErr   error
	}{
		{
			name: "success",
			sku:  123,
			mockSetup: func(d testDeps) {
				d.repo.DeleteItemMock.Return(nil)
			},
		},
		{
			name: "not found",
			sku:  123,
			mockSetup: func(d testDeps) {
				d.repo.DeleteItemMock.Return(constants.ErrNotRowAffected)
			},
			wantErr: constants.ErrNotFound,
		},
		{
			name: "db fail",
			sku:  123,
			mockSetup: func(d testDeps) {
				d.repo.DeleteItemMock.Return(constants.ErrDbFail)
			},
			wantErr: constants.ErrDbFail,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := newTestDeps(t)
			tc.mockSetup(d)
			err := d.svc.DeleteItem(context.Background(), tc.sku)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestServiceGetItemBySKU(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		sku       uint32
		mockSetup func(d testDeps)
		want      models.StockItem
		wantErr   error
	}{
		{
			name: "success",
			sku:  123,
			mockSetup: func(d testDeps) {
				d.repo.GetItemBySKUMock.Return(models.StockItem{SKU: 123, Count: 10}, nil)
			},
			want: models.StockItem{SKU: 123, Count: 10},
		},
		{
			name: "not found",
			sku:  123,
			mockSetup: func(d testDeps) {
				d.repo.GetItemBySKUMock.Return(models.StockItem{}, pgx.ErrNoRows)
			},
			wantErr: constants.ErrNotFound,
		},
		{
			name: "db fail",
			sku:  123,
			mockSetup: func(d testDeps) {
				d.repo.GetItemBySKUMock.Return(models.StockItem{}, constants.ErrDbFail)
			},
			wantErr: constants.ErrDbFail,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d := newTestDeps(t)
			tc.mockSetup(d)
			item, err := d.svc.GetItemBySKU(context.Background(), tc.sku)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.want, item)
			}
		})
	}
}

func TestServiceListByLocation(t *testing.T) {
	t.Parallel()

	params := models.ListStockParams{
		UserID:      1,
		Location:    "ashgabat",
		CurrentPage: 2,
		PageSize:    5,
	}

	mockItems := []models.StockItem{{SKU: 1, Count: 10}, {SKU: 2, Count: 20}}
	mockCount := int64(12)

	tests := []struct {
		name      string
		mockSetup func(d testDeps)
		want      models.ListStock
		wantErr   error
	}{
		{
			name: "success",
			mockSetup: func(d testDeps) {
				d.tm.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error { return f(ctx) })
				d.repo.GetItemsByLocationMock.Return(mockItems, nil)
				d.repo.CountItemsByLocationMock.Return(mockCount, nil)
			},
			want: models.ListStock{
				Items:      mockItems,
				TotalCount: mockCount,
				TotalPages: 3,
				PageNumber: 2,
			},
		},
		{
			name: "GetItemsByLocation db fail",
			mockSetup: func(d testDeps) {
				d.tm.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error { return f(ctx) })
				d.repo.GetItemsByLocationMock.Return(nil, constants.ErrDbFail)
			},
			wantErr: constants.ErrDbFail,
		},
		{
			name: "CountItemsByLocation db fail",
			mockSetup: func(d testDeps) {
				d.tm.DoMock.Set(func(ctx context.Context, f func(context.Context) error) error { return f(ctx) })
				d.repo.GetItemsByLocationMock.Return(mockItems, nil)
				d.repo.CountItemsByLocationMock.Return(0, constants.ErrDbFail)
			},
			wantErr: constants.ErrDbFail,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d := newTestDeps(t)
			tc.mockSetup(d)
			res, err := d.svc.ListByLocation(context.Background(), params)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.want, res)
			}
		})
	}
}
