package stocks

import (
	"bytes"
	"cart/internal/constants"
	"cart/internal/dto"
	"cart/internal/repository/interfaces"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type stockService struct {
	client  *http.Client
	baseURL string
}

func NewStockService(client *http.Client, baseURL string) interfaces.StockService {
	if client == nil {
		client = &http.Client{Timeout: constants.ServerTimeout}
	}

	return &stockService{
		client:  client,
		baseURL: baseURL,
	}
}

func (s *stockService) GetSKU(ctx context.Context, sku uint32) (dto.StockItemResponse, error) {
	url := fmt.Sprintf("%s/stocks/item/get", s.baseURL)

	reqBody, err := json.Marshal(dto.StockItemRequest{
		SKU: sku,
	})

	if err != nil {
		return dto.StockItemResponse{}, fmt.Errorf("marshal SKU request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(reqBody))
	if err != nil {
		return dto.StockItemResponse{}, fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return dto.StockItemResponse{}, fmt.Errorf("execute request to stock service: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return dto.StockItemResponse{}, constants.ErrNotFound
	}

	var stockResp dto.StockItemResponse
	if err := json.NewDecoder(resp.Body).Decode(&stockResp); err != nil {
		return dto.StockItemResponse{}, fmt.Errorf("decode stock response: %w", err)
	}

	return stockResp, nil
}
