package integration

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	addItemToCartURL      = "/cart/item/add"
	deleteItemFromCartURL = "/cart/item/delete"
	cartListURL           = "/cart/list"
	clearCartURL          = "/cart/clear"
)

func TestMain(m *testing.M) {
	if os.Getenv("INTEGRATION_TEST") != "1" {
		println("Skipping integration tests: INTEGRATION_TEST != 1")
		os.Exit(0)
	}

	Setup()
	code := m.Run()
	Teardown()
	os.Exit(code)
}

func TestCartIntegration(t *testing.T) {
	t.Run("AddItemToCart - success", func(t *testing.T) {
		body := map[string]interface{}{
			"userID": 1,
			"sku":    1001,
			"count":  2,
		}
		payload, _ := json.Marshal(body)

		resp, resBody := DoRequestJSON(t, http.MethodPost, BaseURL+addItemToCartURL, payload)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, resBody, "item succesfully added")
	})

	t.Run("AddItemToCart - invalid SKU", func(t *testing.T) {
		body := map[string]interface{}{
			"userID": 1,
			"sku":    9999,
			"count":  1,
		}
		payload, _ := json.Marshal(body)

		resp, resBody := DoRequestJSON(t, http.MethodPost, BaseURL+addItemToCartURL, payload)

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		assert.Contains(t, resBody, "invalid sku")
	})

	t.Run("AddItemToCart - validation error", func(t *testing.T) {
		body := map[string]interface{}{
			"userID": 0,
			"sku":    0,
			"count":  0,
		}
		payload, _ := json.Marshal(body)

		resp, resBody := DoRequestJSON(t, http.MethodPost, BaseURL+addItemToCartURL, payload)

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		assert.Contains(t, resBody, "validation")
	})

	t.Run("CartList - success", func(t *testing.T) {
		body := map[string]interface{}{
			"userID": 1,
		}
		payload, _ := json.Marshal(body)

		resp, resBody := DoRequestJSON(t, http.MethodPost, BaseURL+cartListURL, payload)

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		type Item struct {
			SKU   uint32 `json:"sku"`
			Count uint32 `json:"count"`
			Name  string `json:"name"`
			Price uint32 `json:"price"`
		}
		var result struct {
			Data struct {
				Items      []Item `json:"items"`
				TotalPrice uint32 `json:"totalPrice"`
			} `json:"data"`
		}

		err := json.Unmarshal([]byte(resBody), &result)
		assert.NoError(t, err)
		assert.GreaterOrEqual(t, result.Data.TotalPrice, uint32(100))
		assert.Len(t, result.Data.Items, 1)
	})

	t.Run("CartList - invalid body", func(t *testing.T) {
		resp, _ := DoRequestJSON(t, http.MethodPost, BaseURL+cartListURL, []byte(`invalid`))
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("DeleteItemFromCart - success", func(t *testing.T) {
		body := map[string]interface{}{
			"userID": 1,
			"sku":    1001,
		}
		payload, _ := json.Marshal(body)

		resp, resBody := DoRequestJSON(t, http.MethodPost, BaseURL+deleteItemFromCartURL, payload)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, resBody, "item succesfully deleted")
	})

	t.Run("DeleteItemFromCart - not found", func(t *testing.T) {
		body := map[string]interface{}{
			"userID": 1,
			"sku":    5555,
		}
		payload, _ := json.Marshal(body)

		resp, _ := DoRequestJSON(t, http.MethodPost, BaseURL+deleteItemFromCartURL, payload)

		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})

	t.Run("ClearCart - success", func(t *testing.T) {
		// Add back item before clear
		bodyAdd := map[string]interface{}{
			"userID": 1,
			"sku":    1001,
			"count":  1,
		}
		payloadAdd, _ := json.Marshal(bodyAdd)
		DoRequestJSON(t, http.MethodPost, BaseURL+addItemToCartURL, payloadAdd)

		// Clear cart
		body := map[string]interface{}{
			"userID": 1,
		}
		payload, _ := json.Marshal(body)

		resp, resBody := DoRequestJSON(t, http.MethodPost, BaseURL+clearCartURL, payload)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, resBody, "cart succesfully cleared")
	})

	t.Run("ClearCart - validation error", func(t *testing.T) {
		body := map[string]interface{}{
			"userID": 0,
		}
		payload, _ := json.Marshal(body)

		resp, _ := DoRequestJSON(t, http.MethodPost, BaseURL+clearCartURL, payload)

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}
