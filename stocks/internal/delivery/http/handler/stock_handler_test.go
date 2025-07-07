package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"stocks/internal/constants"
	"stocks/internal/delivery/http/handler"
	mock_service "stocks/internal/delivery/http/handler/mocks"
	"stocks/internal/dto"
	"stocks/internal/models"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

const (
	addStockURL             = "/stocks/item/add"
	deleteStockURL          = "/stocks/item/delete"
	listStocksByLocationURL = "/stocks/list/location"
	getStockBySkuURL        = "/stocks/item/get"
)

func toJSON(v interface{}) *bytes.Reader {
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}

type HandlerTestCase struct {
	name         string
	method       string
	url          string
	body         interface{}
	mockSetup    func(mockSvc *mock_service.StockServiceMock)
	wantStatus   int
	wantContains string
}

func TestAddItemHandler(t *testing.T) {
	t.Parallel()

	ctx := minimock.NewController(t)

	mockSvc := mock_service.NewStockServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	validReq := dto.AddStockItemRequest{
		SKU:      1001,
		UserID:   1,
		Count:    10,
		Price:    100,
		Location: "ashgabat",
	}

	tests := []HandlerTestCase{
		{
			name:   "success",
			method: http.MethodPost,
			url:    addStockURL,
			body:   validReq,
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.AddItemMock.Return(nil)
			},
			wantStatus:   http.StatusOK,
			wantContains: "succesfully created",
		},
		{
			name:   "invalid SKU",
			method: http.MethodPost,
			url:    addStockURL,
			body:   validReq,
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.AddItemMock.Return(constants.ErrInvalidSKU)
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "already added",
			method: http.MethodPost,
			url:    addStockURL,
			body:   validReq,
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.AddItemMock.Return(constants.ErrAlreadyAdded)
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "unexpected error",
			method: http.MethodPost,
			url:    addStockURL,
			body:   validReq,
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.AddItemMock.Return(errors.New("unexpected"))
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "invalid JSON",
			method:     http.MethodPost,
			url:        addStockURL,
			body:       "{invalid}",
			mockSetup:  func(m *mock_service.StockServiceMock) {},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockSvc = mock_service.NewStockServiceMock(ctx)
			h = handler.NewHandler(mockSvc)

			tt.mockSetup(mockSvc)

			var reqBody *bytes.Reader
			switch b := tt.body.(type) {
			case string:
				reqBody = bytes.NewReader([]byte(b))
			default:
				reqBody = toJSON(tt.body)
			}

			req := httptest.NewRequest(tt.method, tt.url, reqBody)
			w := httptest.NewRecorder()

			h.AddItem(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.wantContains != "" {
				assert.Contains(t, w.Body.String(), tt.wantContains)
			}
		})
	}
}

func TestDeleteItemHandler(t *testing.T) {
	t.Parallel()

	ctx := minimock.NewController(t)

	mockSvc := mock_service.NewStockServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	tests := []HandlerTestCase{
		{
			name:   "success",
			method: http.MethodDelete,
			url:    deleteStockURL,
			body:   dto.DeleteStockRequest{SKU: 1001, UserID: 1},
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.DeleteItemMock.Return(nil)
			},
			wantStatus:   http.StatusOK,
			wantContains: "succesfully deleted",
		},
		{
			name:   "not found",
			method: http.MethodDelete,
			url:    deleteStockURL,
			body:   dto.DeleteStockRequest{SKU: 1001, UserID: 1},
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.DeleteItemMock.Return(constants.ErrNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:   "unexpected error",
			method: http.MethodDelete,
			url:    deleteStockURL,
			body:   dto.DeleteStockRequest{SKU: 1001, UserID: 1},
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.DeleteItemMock.Return(errors.New("fail"))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockSvc = mock_service.NewStockServiceMock(ctx)
			h = handler.NewHandler(mockSvc)

			tt.mockSetup(mockSvc)

			req := httptest.NewRequest(tt.method, tt.url, toJSON(tt.body))
			w := httptest.NewRecorder()

			h.DeleteItem(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.wantContains != "" {
				assert.Contains(t, w.Body.String(), tt.wantContains)
			}
		})
	}
}

func TestGetItemHandler(t *testing.T) {
	t.Parallel()

	ctx := minimock.NewController(t)

	mockSvc := mock_service.NewStockServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	tests := []HandlerTestCase{
		{
			name:   "success",
			method: http.MethodPost,
			url:    getStockBySkuURL,
			body:   dto.StockItemRequest{SKU: 1001},
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.GetItemBySKUMock.Return(models.StockItem{SKU: 1001, Count: 10, Price: 100}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:   "not found",
			method: http.MethodPost,
			url:    getStockBySkuURL,
			body:   dto.StockItemRequest{SKU: 1001},
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.GetItemBySKUMock.Return(models.StockItem{}, constants.ErrNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockSvc = mock_service.NewStockServiceMock(ctx)
			h = handler.NewHandler(mockSvc)

			tt.mockSetup(mockSvc)

			req := httptest.NewRequest(tt.method, tt.url, toJSON(tt.body))
			w := httptest.NewRecorder()

			h.GetItem(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestListByLocationHandler(t *testing.T) {
	t.Parallel()

	ctx := minimock.NewController(t)

	mockSvc := mock_service.NewStockServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	params := dto.ListStockRequest{
		UserID:      1,
		Location:    "ashgabat",
		CurrentPage: 1,
		PageSize:    5,
	}

	domain := models.ListStock{
		Items:      []models.StockItem{{SKU: 1, Count: 5}},
		TotalCount: 1,
		TotalPages: 1,
		PageNumber: 1,
	}

	tests := []HandlerTestCase{
		{
			name:   "success",
			method: http.MethodPost,
			url:    listStocksByLocationURL,
			body:   params,
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.ListByLocationMock.Return(domain, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:   "internal error",
			method: http.MethodPost,
			url:    listStocksByLocationURL,
			body:   params,
			mockSetup: func(m *mock_service.StockServiceMock) {
				m.ListByLocationMock.Return(models.ListStock{}, errors.New("fail"))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockSvc = mock_service.NewStockServiceMock(ctx)
			h = handler.NewHandler(mockSvc)

			tt.mockSetup(mockSvc)

			req := httptest.NewRequest(tt.method, tt.url, toJSON(tt.body))
			w := httptest.NewRecorder()

			h.ListByLocation(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}
