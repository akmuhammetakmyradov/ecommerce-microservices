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
	Items      []StockItemDTO `json:"items"`
	TotalCount int64          `json:"totalCount"`
	PageNumber int64          `json:"pageNumber"`
	TotalPages int64          `json:"totalPages"`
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

func (dto ListStockRequest) ToModel() models.ListStockParams {
	return models.ListStockParams{
		UserID:      dto.UserID,
		Location:    dto.Location,
		PageSize:    dto.PageSize,
		CurrentPage: dto.CurrentPage,
	}
}

func ToListStocksResponse(domain models.ListStock) ListStockResponse {
	items := make([]StockItemDTO, 0, len(domain.Items))

	for _, item := range domain.Items {
		items = append(items, StockItemDTO{
			SKU:      item.SKU,
			Name:     item.Name,
			Type:     item.Type,
			Count:    item.Count,
			Price:    item.Price,
			Location: item.Location,
		})
	}

	return ListStockResponse{
		Items:      items,
		TotalCount: domain.TotalCount,
		PageNumber: domain.PageNumber,
		TotalPages: domain.TotalPages,
	}
}
