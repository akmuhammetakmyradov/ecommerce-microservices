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
)

const (
	addItemToCartURL      = "/cart/item/add"
	deleteItemFromCartURL = "/cart/item/delete"
	cartListURL           = "/cart/list"
	clearCartURL          = "/cart/clear"
)

func TestAddItemToCarthandler(t *testing.T) {
	ctx := minimock.NewController(t)
	mockSvc := mock_service.NewCartServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	validReq := dto.AddCartItemRequest{
		SKU:    1001,
		UserID: 1,
		Count:  5,
	}

	body, _ := json.Marshal(validReq)

	t.Run("success", func(t *testing.T) {
		mockSvc.AddItemToCartMock.Return(nil)

		r := httptest.NewRequest(http.MethodPost, addItemToCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.AddItemToCart(w, r)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "item succesfully added")
	})

	t.Run("unexpected error", func(t *testing.T) {
		mockSvc.AddItemToCartMock.Return(errors.New("unexpected"))
		r := httptest.NewRequest(http.MethodPost, addItemToCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.AddItemToCart(w, r)
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, addItemToCartURL, bytes.NewReader([]byte(`{invalid}`)))
		w := httptest.NewRecorder()
		h.AddItemToCart(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation", func(t *testing.T) {
		req := dto.AddCartItemRequest{
			SKU:    0,
			UserID: 1,
		}

		bodyValidation, _ := json.Marshal(req)

		r := httptest.NewRequest(http.MethodPost, addItemToCartURL, bytes.NewReader(bodyValidation))
		w := httptest.NewRecorder()
		h.AddItemToCart(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalid SKU", func(t *testing.T) {
		mockSvc.AddItemToCartMock.Return(constants.ErrInvalidSKU)
		r := httptest.NewRequest(http.MethodPost, addItemToCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.AddItemToCart(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), constants.ErrInvalidSKU.Error())
	})

	t.Run("insufficient stocks", func(t *testing.T) {
		mockSvc.AddItemToCartMock.Return(constants.ErrInsufficientStocks)
		r := httptest.NewRequest(http.MethodPost, addItemToCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.AddItemToCart(w, r)
		assert.Equal(t, http.StatusPreconditionFailed, w.Code)
		assert.Contains(t, w.Body.String(), constants.ErrInsufficientStocks.Error())
	})
}

func TestCartListHandler(t *testing.T) {
	ctx := minimock.NewController(t)
	mockSvc := mock_service.NewCartServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	validReq := dto.CartListRequest{
		UserID: 1,
	}
	body, _ := json.Marshal(validReq)

	mockResp := models.CartItemsList{
		Items: []models.CartItemModel{
			{SKU: 1001, Count: 2, Name: "Item A", Price: 50},
		},
		TotalPrice: 100,
	}

	type cartResponse struct {
		Data struct {
			TotalPrice uint32 `json:"totalPrice"`
			Items      []struct {
				SKU   uint32 `json:"sku"`
				Count uint32 `json:"count"`
				Name  string `json:"name"`
				Price uint32 `json:"price"`
			} `json:"items"`
		} `json:"data"`
	}

	t.Run("success", func(t *testing.T) {
		mockSvc.ListCartItemsMock.Return(mockResp, nil)

		r := httptest.NewRequest(http.MethodPost, cartListURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.CartList(w, r)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp cartResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)

		assert.Equal(t, uint32(100), resp.Data.TotalPrice)
		assert.Len(t, resp.Data.Items, 1)
		assert.Equal(t, uint32(1001), resp.Data.Items[0].SKU)
		assert.Equal(t, "Item A", resp.Data.Items[0].Name)
		assert.Equal(t, uint32(2), resp.Data.Items[0].Count)
		assert.Equal(t, uint32(50), resp.Data.Items[0].Price)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, cartListURL, bytes.NewReader([]byte(`{invalid}`)))
		w := httptest.NewRecorder()

		h.CartList(w, r)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation error", func(t *testing.T) {
		body, _ := json.Marshal(dto.CartListRequest{UserID: 0})

		r := httptest.NewRequest(http.MethodPost, cartListURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.CartList(w, r)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("unexpected error", func(t *testing.T) {
		mockSvc.ListCartItemsMock.Return(models.CartItemsList{}, errors.New("db fail"))

		r := httptest.NewRequest(http.MethodPost, cartListURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.CartList(w, r)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestDeleteItemFromCartHandler(t *testing.T) {
	ctx := minimock.NewController(t)
	mockSvc := mock_service.NewCartServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	validReq := dto.DeleteCartItemRequest{
		UserID: 1,
		SKU:    1001,
	}
	body, _ := json.Marshal(validReq)

	t.Run("success", func(t *testing.T) {
		mockSvc.DeleteItemFromCartMock.Return(nil)

		r := httptest.NewRequest(http.MethodPost, deleteItemFromCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.DeleteItemFromCart(w, r)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "item succesfully deleted")
	})

	t.Run("invalid JSON", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, deleteItemFromCartURL, bytes.NewReader([]byte(`{bad json}`)))
		w := httptest.NewRecorder()

		h.DeleteItemFromCart(w, r)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation error", func(t *testing.T) {
		body, _ := json.Marshal(dto.DeleteCartItemRequest{UserID: 0, SKU: 0})
		r := httptest.NewRequest(http.MethodPost, deleteItemFromCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.DeleteItemFromCart(w, r)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("unexpected error", func(t *testing.T) {
		mockSvc.DeleteItemFromCartMock.Return(errors.New("unexpected"))

		r := httptest.NewRequest(http.MethodPost, deleteItemFromCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.DeleteItemFromCart(w, r)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestClearCartHandler(t *testing.T) {
	ctx := minimock.NewController(t)
	mockSvc := mock_service.NewCartServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	validReq := dto.ClearCartRequest{
		UserID: 1,
	}
	body, _ := json.Marshal(validReq)

	t.Run("success", func(t *testing.T) {
		mockSvc.ClearCartMock.Return(nil)

		r := httptest.NewRequest(http.MethodPost, clearCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.ClearCart(w, r)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "cart succesfully cleared")
	})

	t.Run("invalid JSON", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, clearCartURL, bytes.NewReader([]byte(`{bad}`)))
		w := httptest.NewRecorder()

		h.ClearCart(w, r)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation error", func(t *testing.T) {
		body, _ := json.Marshal(dto.ClearCartRequest{UserID: 0})
		r := httptest.NewRequest(http.MethodPost, clearCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.ClearCart(w, r)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not found error", func(t *testing.T) {
		mockSvc.ClearCartMock.Return(constants.ErrNotFound)

		r := httptest.NewRequest(http.MethodPost, clearCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.ClearCart(w, r)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Contains(t, w.Body.String(), constants.ErrNotFound.Error())
	})

	t.Run("unexpected error", func(t *testing.T) {
		mockSvc.ClearCartMock.Return(errors.New("db fail"))

		r := httptest.NewRequest(http.MethodPost, clearCartURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.ClearCart(w, r)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}
