package dto

import (
	"errors"
	"stocks/internal/models"
)

type ListStockRequest struct {
	UserID      int64  `json:"userID"`
	Location    string `json:"location"`
	PageSize    int64  `json:"pageSize"`
	CurrentPage int64  `json:"currentPage"`
}

func (r *ListStockRequest) Validate() error {
	if r.UserID == 0 {
		return errors.New("userID is required")
	}
	if r.Location == "" {
		return errors.New("location is required")
	}
	if r.PageSize <= 0 {
		return errors.New("pageSize must be greater than 0")
	}
	if r.CurrentPage <= 0 {
		return errors.New("currentPage must be greater than 0")
	}
	return nil
}

type ListStockResponse struct {
	Items []StockItemDTO `json:"items"`
}

type StockItemDTO struct {
	SKU      uint32 `json:"sku"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Count    uint16 `json:"count"`
	Price    uint32 `json:"price"`
	Location string `json:"location"`
}

func ToResponse(item models.StockItem) StockItemDTO {
	return StockItemDTO{
		SKU:      item.SKU,
		Name:     item.Name,
		Type:     item.Type,
		Count:    item.Count,
		Price:    item.Price,
		Location: item.Location,
	}
}

func ToListResponse(items models.ResultListByLocation) ListStockResponse {
	result := ListStockResponse{
		Items: make([]StockItemDTO, len(items)),
	}

	for i, item := range items {
		result.Items[i] = ToResponse(item)
	}

	return result
}
