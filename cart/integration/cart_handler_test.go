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

func TestCartAddItemToCartIntegration(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		body := map[string]interface{}{
			"userID": 1,
			"sku":    1001,
			"count":  2,
		}

		payload, _ := json.Marshal(body)
		url := BaseURL + addItemToCartURL

		resp, responseBody := DoRequestJSON(t, http.MethodPost, url, payload)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, responseBody, "item succesfully added")
	})
}
