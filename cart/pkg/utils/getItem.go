package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"cart/internal/constants"
	"cart/internal/dto"
)

func GetSKU(ctx context.Context, sku uint32) (*dto.StockItemResponse, error) {
	url := "http://localhost:8081/stocks/item/get"

	reqBody, err := json.Marshal(map[string]uint32{
		"sku": sku,
	})

	if err != nil {
		return nil, fmt.Errorf("marshal sku request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: constants.ServerTimeout}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, constants.ErrNotFound
	}

	var stockResp dto.StockItemResponse
	if err := json.NewDecoder(resp.Body).Decode(&stockResp); err != nil {
		return nil, fmt.Errorf("decode stock response: %w", err)
	}

	return &stockResp, nil
}
