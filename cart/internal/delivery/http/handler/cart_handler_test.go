package handler_test

import (
	"bytes"
	"cart/internal/constants"
	"cart/internal/delivery/http/handler"
	mock_service "cart/internal/delivery/http/handler/mocks"
	"cart/internal/dto"
	"cart/internal/models"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	addItemToCartURL      = "/cart/item/add"
	deleteItemFromCartURL = "/cart/item/delete"
	cartListURL           = "/cart/list"
	clearCartURL          = "/cart/clear"
)

type HandlerTest[T any] struct {
	name         string
	body         T
	mockSetup    func()
	wantStatus   int
	wantContains string
}

func RunHandlerTests[T any](t *testing.T, method, url string, handlerFunc http.HandlerFunc, tests []HandlerTest[T]) {
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.mockSetup != nil {
				tc.mockSetup()
			}

			var payload []byte
			switch b := any(tc.body).(type) {
			case []byte:
				payload = b
			default:
				var err error
				payload, err = json.Marshal(b)
				require.NoError(t, err)
			}

			r := httptest.NewRequest(method, url, bytes.NewReader(payload))
			w := httptest.NewRecorder()

			handlerFunc(w, r)

			assert.Equal(t, tc.wantStatus, w.Code)
			if tc.wantContains != "" {
				assert.Contains(t, w.Body.String(), tc.wantContains)
			}
		})
	}
}

func TestAddItemToCartHandler(t *testing.T) {
	t.Parallel()

	ctx := minimock.NewController(t)
	mockSvc := mock_service.NewCartServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	validReq := dto.AddCartItemRequest{
		SKU:    1001,
		UserID: 1,
		Count:  5,
	}

	tests := []HandlerTest[dto.AddCartItemRequest]{
		{
			name:         "success",
			body:         validReq,
			mockSetup:    func() { mockSvc.AddItemToCartMock.Return(nil) },
			wantStatus:   http.StatusOK,
			wantContains: "item succesfully added",
		},
		{
			name:       "unexpected error",
			body:       validReq,
			mockSetup:  func() { mockSvc.AddItemToCartMock.Return(errors.New("unexpected")) },
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "invalid JSON",
			body:       dto.AddCartItemRequest{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "validation",
			body:       dto.AddCartItemRequest{SKU: 0, UserID: 1},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:         "invalid SKU",
			body:         validReq,
			mockSetup:    func() { mockSvc.AddItemToCartMock.Return(constants.ErrInvalidSKU) },
			wantStatus:   http.StatusBadRequest,
			wantContains: constants.ErrInvalidSKU.Error(),
		},
		{
			name:         "insufficient stocks",
			body:         validReq,
			mockSetup:    func() { mockSvc.AddItemToCartMock.Return(constants.ErrInsufficientStocks) },
			wantStatus:   http.StatusPreconditionFailed,
			wantContains: constants.ErrInsufficientStocks.Error(),
		},
	}

	RunHandlerTests(t, http.MethodPost, addItemToCartURL, h.AddItemToCart, tests)
}

func TestCartListHandler(t *testing.T) {
	t.Parallel()

	ctx := minimock.NewController(t)
	mockSvc := mock_service.NewCartServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	validReq := dto.CartListRequest{UserID: 1}
	mockResp := models.CartItemsList{
		Items: []models.CartItemModel{
			{SKU: 1001, Count: 2, Name: "Item A", Price: 50},
		},
		TotalPrice: 100,
	}

	tests := []HandlerTest[any]{
		{
			name:         "success",
			body:         validReq,
			mockSetup:    func() { mockSvc.ListCartItemsMock.Return(mockResp, nil) },
			wantStatus:   http.StatusOK,
			wantContains: `"totalPrice":100`,
		},
		{
			name:       "invalid JSON",
			body:       []byte(`{invalid}`),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "validation error",
			body:       dto.CartListRequest{UserID: 0},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unexpected error",
			body:       validReq,
			mockSetup:  func() { mockSvc.ListCartItemsMock.Return(models.CartItemsList{}, errors.New("db fail")) },
			wantStatus: http.StatusInternalServerError,
		},
	}

	RunHandlerTests(t, http.MethodPost, cartListURL, h.CartList, tests)
}

func TestDeleteItemFromCartHandler(t *testing.T) {
	t.Parallel()

	ctx := minimock.NewController(t)
	mockSvc := mock_service.NewCartServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	validReq := dto.DeleteCartItemRequest{UserID: 1, SKU: 1001}

	tests := []HandlerTest[any]{
		{
			name:         "success",
			body:         validReq,
			mockSetup:    func() { mockSvc.DeleteItemFromCartMock.Return(nil) },
			wantStatus:   http.StatusOK,
			wantContains: "item succesfully deleted",
		},
		{
			name:       "invalid JSON",
			body:       []byte(`{bad json}`),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "validation error",
			body:       dto.DeleteCartItemRequest{UserID: 0, SKU: 0},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unexpected error",
			body:       validReq,
			mockSetup:  func() { mockSvc.DeleteItemFromCartMock.Return(errors.New("unexpected")) },
			wantStatus: http.StatusInternalServerError,
		},
	}

	RunHandlerTests(t, http.MethodPost, deleteItemFromCartURL, h.DeleteItemFromCart, tests)
}

func TestClearCartHandler(t *testing.T) {
	t.Parallel()

	ctx := minimock.NewController(t)
	mockSvc := mock_service.NewCartServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	validReq := dto.ClearCartRequest{UserID: 1}

	tests := []HandlerTest[any]{
		{
			name:         "success",
			body:         validReq,
			mockSetup:    func() { mockSvc.ClearCartMock.Return(nil) },
			wantStatus:   http.StatusOK,
			wantContains: "cart succesfully cleared",
		},
		{
			name:       "invalid JSON",
			body:       []byte(`{bad}`),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "validation error",
			body:       dto.ClearCartRequest{UserID: 0},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:         "not found",
			body:         validReq,
			mockSetup:    func() { mockSvc.ClearCartMock.Return(constants.ErrNotFound) },
			wantStatus:   http.StatusNotFound,
			wantContains: constants.ErrNotFound.Error(),
		},
		{
			name:       "unexpected error",
			body:       validReq,
			mockSetup:  func() { mockSvc.ClearCartMock.Return(errors.New("db fail")) },
			wantStatus: http.StatusInternalServerError,
		},
	}

	RunHandlerTests(t, http.MethodPost, clearCartURL, h.ClearCart, tests)
}
