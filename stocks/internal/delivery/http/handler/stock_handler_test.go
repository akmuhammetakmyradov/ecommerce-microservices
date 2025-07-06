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
	dto "stocks/internal/dto"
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

func TestAddItemHandler(t *testing.T) {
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

	body, _ := json.Marshal(validReq)

	t.Run("success", func(t *testing.T) {
		mockSvc.AddItemMock.Return(nil)

		r := httptest.NewRequest(http.MethodPost, addStockURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.AddItem(w, r)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "succesfully created")
	})

	t.Run("invalid SKU", func(t *testing.T) {
		mockSvc.AddItemMock.Return(constants.ErrInvalidSKU)
		r := httptest.NewRequest(http.MethodPost, addStockURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.AddItem(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("already added", func(t *testing.T) {
		mockSvc.AddItemMock.Return(constants.ErrAlreadyAdded)
		r := httptest.NewRequest(http.MethodPost, addStockURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.AddItem(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("unexpected error", func(t *testing.T) {
		mockSvc.AddItemMock.Return(errors.New("unexpected"))
		r := httptest.NewRequest(http.MethodPost, addStockURL, bytes.NewReader(body))
		w := httptest.NewRecorder()

		h.AddItem(w, r)
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, addStockURL, bytes.NewReader([]byte(`{invalid}`)))
		w := httptest.NewRecorder()
		h.AddItem(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestDeleteItemHandler(t *testing.T) {
	ctx := minimock.NewController(t)
	mockSvc := mock_service.NewStockServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	t.Run("success", func(t *testing.T) {
		mockSvc.DeleteItemMock.Return(nil)
		r := httptest.NewRequest(http.MethodDelete, deleteStockURL, toJSON(dto.DeleteStockRequest{SKU: 1001, UserID: 1}))
		w := httptest.NewRecorder()
		h.DeleteItem(w, r)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		mockSvc.DeleteItemMock.Return(constants.ErrNotFound)
		r := httptest.NewRequest(http.MethodDelete, deleteStockURL, toJSON(dto.DeleteStockRequest{SKU: 1001, UserID: 1}))
		w := httptest.NewRecorder()
		h.DeleteItem(w, r)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("unexpected error", func(t *testing.T) {
		mockSvc.DeleteItemMock.Return(errors.New("fail"))
		r := httptest.NewRequest(http.MethodDelete, deleteStockURL, toJSON(dto.DeleteStockRequest{SKU: 1001, UserID: 1}))
		w := httptest.NewRecorder()
		h.DeleteItem(w, r)
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestGetItemHandler(t *testing.T) {
	ctx := minimock.NewController(t)
	mockSvc := mock_service.NewStockServiceMock(ctx)
	h := handler.NewHandler(mockSvc)

	t.Run("success", func(t *testing.T) {
		expected := models.StockItem{SKU: 1001, Count: 10, Price: 100}
		mockSvc.GetItemBySKUMock.Return(expected, nil)

		r := httptest.NewRequest(http.MethodPost, getStockBySkuURL, toJSON(dto.StockItemRequest{SKU: 1001}))
		w := httptest.NewRecorder()
		h.GetItem(w, r)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		mockSvc.GetItemBySKUMock.Return(models.StockItem{}, constants.ErrNotFound)
		r := httptest.NewRequest(http.MethodPost, getStockBySkuURL, toJSON(dto.StockItemRequest{SKU: 1001}))
		w := httptest.NewRecorder()
		h.GetItem(w, r)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestListByLocationHandler(t *testing.T) {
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

	t.Run("success", func(t *testing.T) {
		mockSvc.ListByLocationMock.Return(domain, nil)
		r := httptest.NewRequest(http.MethodPost, listStocksByLocationURL, toJSON(params))
		w := httptest.NewRecorder()
		h.ListByLocation(w, r)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("internal error", func(t *testing.T) {
		mockSvc.ListByLocationMock.Return(models.ListStock{}, errors.New("fail"))
		r := httptest.NewRequest(http.MethodPost, listStocksByLocationURL, toJSON(params))
		w := httptest.NewRecorder()
		h.ListByLocation(w, r)
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func toJSON(v interface{}) *bytes.Reader {
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}
