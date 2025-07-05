package integration

import (
	"net/http"
	"os"
	"stocks/internal/constants"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	addStockURL             = "/stocks/item/add"
	deleteStockURL          = "/stocks/item/delete"
	listStocksByLocationURL = "/stocks/list/location"
	getStockBySkuURL        = "/stocks/item/get"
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

func TestAddItemHandler(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		body := []byte(`{
			"userID": 1,
			"sku": 1001,
			"count": 10,
			"price": 1000,
			"location": "ashgabat"
		}`)

		resp, respBody := DoRequestJSON(t, http.MethodPost, BaseURL+addStockURL, body)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, respBody, "Stock item succesfully created")
	})

	t.Run("invalid input (business error)", func(t *testing.T) {
		body := []byte(`{
			"userID": 1,
			"sku": 1111111,
			"count": 10,
			"price": 1000,
			"location": "ashgabat"
		}`)

		resp, respBody := DoRequestJSON(t, http.MethodPost, BaseURL+addStockURL, body)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		assert.Contains(t, respBody, constants.ErrInvalidSKU.Error())
	})

	t.Run("invalid input (bad JSON)", func(t *testing.T) {
		body := []byte(`{invalid json}`)

		resp, _ := DoRequestJSON(t, http.MethodPost, BaseURL+addStockURL, body)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestListByLocationHandler(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		body := []byte(`{
			"userID": 1,
			"location": "ashgabat",
			"currentPage": 1,
			"pageSize": 10
		}`)

		resp, respBody := DoRequestJSON(t, http.MethodPost, BaseURL+listStocksByLocationURL, body)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, respBody, `"data"`)
	})

	t.Run("invalid input", func(t *testing.T) {
		body := []byte(`{"user_id": 0}`)

		resp, respBody := DoRequestJSON(t, http.MethodPost, BaseURL+listStocksByLocationURL, body)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		assert.Contains(t, respBody, "userID is required")
	})
}

func TestGetItemHandler(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		body := []byte(`{"sku": 1001}`)

		resp, _ := DoRequestJSON(t, http.MethodPost, BaseURL+getStockBySkuURL, body)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("not found", func(t *testing.T) {
		body := []byte(`{"sku": 99999999}`)

		resp, respBody := DoRequestJSON(t, http.MethodPost, BaseURL+getStockBySkuURL, body)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.Contains(t, respBody, constants.ErrNotFound.Error())
	})

	t.Run("invalid input", func(t *testing.T) {
		body := []byte(`{"sku": "0"}`)

		resp, _ := DoRequestJSON(t, http.MethodPost, BaseURL+getStockBySkuURL, body)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestDeleteItemHandler(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		body := []byte(`{
			"sku": 1001,
			"userID": 1
			}`)

		resp, respBody := DoRequestJSON(t, http.MethodDelete, BaseURL+deleteStockURL, body)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, respBody, "Stock item succesfully deleted")
	})

	t.Run("validation", func(t *testing.T) {
		body := []byte(`{
			"userID": 1
			}`)

		resp, _ := DoRequestJSON(t, http.MethodDelete, BaseURL+deleteStockURL, body)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("not found", func(t *testing.T) {
		body := []byte(`{
			"sku": 99999999,
			"userID": 1
			}`)

		resp, respBody := DoRequestJSON(t, http.MethodDelete, BaseURL+deleteStockURL, body)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.Contains(t, respBody, constants.ErrNotFound.Error())
	})
}
