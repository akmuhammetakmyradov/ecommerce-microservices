package dto

import (
	"errors"
	"stocks/internal/models"
)

type AddStockItemRequest struct {
	UserID   int64  `json:"userID"`
	SKU      uint32 `json:"sku"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Count    uint16 `json:"count"`
	Price    uint32 `json:"price"`
	Location string `json:"location"`
}

func (req AddStockItemRequest) ToModel() models.StockItem {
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

func (r *AddStockItemRequest) Validate() error {
	if r.UserID == 0 {
		return errors.New("user_id is required")
	}

	if r.SKU == 0 {
		return errors.New("sku is required")
	}

	if r.Name == "" {
		return errors.New("name is required")
	}

	if r.Count == 0 {
		return errors.New("count must be greater than 0")
	}

	if r.Location == "" {
		return errors.New("location is required")
	}

	return nil
}
