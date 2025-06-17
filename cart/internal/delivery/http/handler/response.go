package handler

import (
	"cart/internal/dto"
	"cart/internal/models"
	"encoding/json"
	"log"
	"net/http"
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

func ToCartListResponse(domain models.CartItemsList) dto.CartListResponse {
	items := make([]dto.CartItemDTO, 0, len(domain.Items))

	for _, item := range domain.Items {
		items = append(items, dto.CartItemDTO{
			SKU:   item.SKU,
			Count: item.Count,
			Name:  item.Name,
			Price: item.Price,
		})
	}

	return dto.CartListResponse{
		Items:      items,
		TotalPrice: domain.TotalPrice,
	}
}
