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

type StockTestCase struct {
	name         string
	method       string
	url          string
	body         []byte
	wantStatus   int
	wantContains string
}

func TestAddItemHandler(t *testing.T) {
	tests := []StockTestCase{
		{
			name:         "success",
			method:       http.MethodPost,
			url:          addStockURL,
			body:         []byte(`{"userID":1,"sku":1001,"count":10,"price":1000,"location":"ashgabat"}`),
			wantStatus:   http.StatusOK,
			wantContains: "Stock item succesfully created",
		},
		{
			name:         "invalid input (business error)",
			method:       http.MethodPost,
			url:          addStockURL,
			body:         []byte(`{"userID":1,"sku":1111111,"count":10,"price":1000,"location":"ashgabat"}`),
			wantStatus:   http.StatusBadRequest,
			wantContains: constants.ErrInvalidSKU.Error(),
		},
		{
			name:       "invalid input (bad JSON)",
			method:     http.MethodPost,
			url:        addStockURL,
			body:       []byte(`{invalid json}`),
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, respBody := DoRequestJSON(t, tt.method, BaseURL+tt.url, tt.body)
			assert.Equal(t, tt.wantStatus, resp.StatusCode)
			if tt.wantContains != "" {
				assert.Contains(t, respBody, tt.wantContains)
			}
		})
	}
}

func TestListByLocationHandler(t *testing.T) {
	tests := []StockTestCase{
		{
			name:         "success",
			method:       http.MethodPost,
			url:          listStocksByLocationURL,
			body:         []byte(`{"userID":1,"location":"ashgabat","currentPage":1,"pageSize":10}`),
			wantStatus:   http.StatusOK,
			wantContains: `"data"`,
		},
		{
			name:         "invalid input",
			method:       http.MethodPost,
			url:          listStocksByLocationURL,
			body:         []byte(`{"user_id":0}`),
			wantStatus:   http.StatusBadRequest,
			wantContains: "userID is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			resp, respBody := DoRequestJSON(t, tt.method, BaseURL+tt.url, tt.body)
			assert.Equal(t, tt.wantStatus, resp.StatusCode)
			if tt.wantContains != "" {
				assert.Contains(t, respBody, tt.wantContains)
			}
		})
	}
}

func TestGetItemHandler(t *testing.T) {
	tests := []StockTestCase{
		{
			name:       "success",
			method:     http.MethodPost,
			url:        getStockBySkuURL,
			body:       []byte(`{"sku":1001}`),
			wantStatus: http.StatusOK,
		},
		{
			name:         "not found",
			method:       http.MethodPost,
			url:          getStockBySkuURL,
			body:         []byte(`{"sku":99999999}`),
			wantStatus:   http.StatusNotFound,
			wantContains: constants.ErrNotFound.Error(),
		},
		{
			name:       "invalid input",
			method:     http.MethodPost,
			url:        getStockBySkuURL,
			body:       []byte(`{"sku":"0"}`),
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, respBody := DoRequestJSON(t, tt.method, BaseURL+tt.url, tt.body)
			assert.Equal(t, tt.wantStatus, resp.StatusCode)
			if tt.wantContains != "" {
				assert.Contains(t, respBody, tt.wantContains)
			}
		})
	}
}

func TestDeleteItemHandler(t *testing.T) {
	tests := []StockTestCase{
		{
			name:         "success",
			method:       http.MethodDelete,
			url:          deleteStockURL,
			body:         []byte(`{"sku":1001,"userID":1}`),
			wantStatus:   http.StatusOK,
			wantContains: "Stock item succesfully deleted",
		},
		{
			name:       "validation",
			method:     http.MethodDelete,
			url:        deleteStockURL,
			body:       []byte(`{"userID":1}`),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:         "not found",
			method:       http.MethodDelete,
			url:          deleteStockURL,
			body:         []byte(`{"sku":99999999,"userID":1}`),
			wantStatus:   http.StatusNotFound,
			wantContains: constants.ErrNotFound.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, respBody := DoRequestJSON(t, tt.method, BaseURL+tt.url, tt.body)
			assert.Equal(t, tt.wantStatus, resp.StatusCode)
			if tt.wantContains != "" {
				assert.Contains(t, respBody, tt.wantContains)
			}
		})
	}
}
