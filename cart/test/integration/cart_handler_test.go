package integration

import (
	"net/http"
	"os"
	"testing"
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

func TestAddItemToCartHandler(t *testing.T) {
	tests := []Test[map[string]interface{}]{
		{
			name: "success",
			body: map[string]interface{}{
				"userID": 1,
				"sku":    1001,
				"count":  2,
			},
			wantStatus:   http.StatusOK,
			wantContains: "item succesfully added",
		},
		{
			name: "invalid SKU",
			body: map[string]interface{}{
				"userID": 1,
				"sku":    9999,
				"count":  1,
			},
			wantStatus:   http.StatusBadRequest,
			wantContains: "invalid sku",
		},
		{
			name: "validation error",
			body: map[string]interface{}{
				"userID": 0,
				"sku":    0,
				"count":  0,
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	RunTests(t, http.MethodPost, BaseURL+addItemToCartURL, tests)
}

func TestCartListHandler(t *testing.T) {
	tests := []Test[any]{
		{
			name: "success",
			body: map[string]interface{}{
				"userID": 1,
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid body",
			body:       []byte(`invalid`),
			wantStatus: http.StatusBadRequest,
		},
	}

	RunTests(t, http.MethodPost, BaseURL+cartListURL, tests)
}

func TestDeleteItemFromCartHandler(t *testing.T) {
	_, _ = DoRequestJSON(t, http.MethodPost, BaseURL+addItemToCartURL, mustJSON(map[string]interface{}{
		"userID": 1,
		"sku":    1001,
		"count":  1,
	}))

	tests := []Test[map[string]interface{}]{
		{
			name: "success",
			body: map[string]interface{}{
				"userID": 1,
				"sku":    1001,
			},
			wantStatus:   http.StatusOK,
			wantContains: "item succesfully deleted",
		},
		{
			name: "not found",
			body: map[string]interface{}{
				"userID": 1,
				"sku":    9999,
			},
			wantStatus:   http.StatusNotFound,
			wantContains: "not found",
		},
	}

	RunTests(t, http.MethodDelete, BaseURL+deleteItemFromCartURL, tests)
}

func TestClearCartHandler(t *testing.T) {
	_, _ = DoRequestJSON(t, http.MethodPost, BaseURL+addItemToCartURL, mustJSON(map[string]interface{}{
		"userID": 1,
		"sku":    1001,
		"count":  1,
	}))

	tests := []Test[map[string]interface{}]{
		{
			name: "success",
			body: map[string]interface{}{
				"userID": 1,
			},
			wantStatus:   http.StatusOK,
			wantContains: "cart succesfully cleared",
		},
		{
			name: "validation error",
			body: map[string]interface{}{
				"userID": 0,
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	RunTests(t, http.MethodPost, BaseURL+clearCartURL, tests)
}
