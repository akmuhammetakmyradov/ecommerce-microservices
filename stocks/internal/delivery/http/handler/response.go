package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"stocks/internal/dto"
	"stocks/internal/models"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

type SuccessResponse struct {
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

func WriteError(w http.ResponseWriter, code int, msg string) {
	resp := ErrorResponse{Error: msg}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("failed to write error response: %v", err)
	}
}

func WriteSuccess(w http.ResponseWriter, data SuccessResponse) {
	resp, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "Failed to marshal response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(resp); err != nil {
		log.Printf("failed to write success response: %v", err)
	}
}

func ToListStocksResponse(domain models.ListStock) dto.ListStockResponse {
	items := make([]dto.StockItemDTO, 0, len(domain.Items))

	for _, item := range domain.Items {
		items = append(items, dto.StockItemDTO{
			SKU:      item.SKU,
			Name:     item.Name,
			Type:     item.Type,
			Count:    item.Count,
			Price:    item.Price,
			Location: item.Location,
		})
	}

	return dto.ListStockResponse{
		Items:      items,
		TotalCount: domain.TotalCount,
		PageNumber: domain.PageNumber,
		TotalPages: domain.TotalPages,
	}
}

func ToStockItemResponse(item models.StockItem) dto.StockItemDTO {
	return dto.StockItemDTO{
		SKU:      item.SKU,
		Name:     item.Name,
		Type:     item.Type,
		Count:    item.Count,
		Price:    item.Price,
		Location: item.Location,
	}
}
