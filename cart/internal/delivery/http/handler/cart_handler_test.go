package handler_test

import (
	"bytes"
	"cart/internal/delivery/http/handler"
	mock_service "cart/internal/delivery/http/handler/mocks"
	"cart/internal/dto"
	"encoding/json"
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

	
}

func toJSON(v interface{}) *bytes.Reader {
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}
