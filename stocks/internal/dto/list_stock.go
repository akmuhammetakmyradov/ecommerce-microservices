package dto

import "stocks/internal/models"

type ListStockResponse struct {
	Items []StockItemDTO `json:"items"`
}

type StockItemDTO struct {
	ID       int64  `json:"id"`
	UserID   int64  `json:"userID"`
	SKU      uint32 `json:"sku"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Count    uint16 `json:"count"`
	Price    uint32 `json:"price"`
	Location string `json:"location"`
}

func ToResponse(item models.StockItem) StockItemDTO {
	return StockItemDTO{
		ID:       item.ID,
		UserID:   item.UserID,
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
