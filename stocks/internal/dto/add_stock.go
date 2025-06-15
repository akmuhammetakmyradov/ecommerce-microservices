package dto

import "stocks/internal/models"

type AddStockItemRequest struct {
	UserID   int64  `json:"userID"`
	SKU      uint64 `json:"sku"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Count    uint16 `json:"count"`
	Price    uint32 `json:"price"`
	Location string `json:"location"`
}

func ToModelAddItem(req AddStockItemRequest) models.StockItem {
	return models.StockItem{
		UserID:   req.UserID,
		SKU:      req.SKU,
		Name:     req.Name,
		Type:     req.Type,
		Count:    req.Count,
		Price:    req.Price,
		Location: req.Location,
	}
}
