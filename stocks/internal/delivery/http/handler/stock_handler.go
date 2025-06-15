package handler

import (
	"encoding/json"
	"net/http"
	"stocks/internal/dto"
	"stocks/internal/service"
)

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) AddItem(w http.ResponseWriter, r *http.Request) {
	var req dto.AddStockItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	itemModel := dto.ToModelAddItem(req)

	if err := h.service.AddItem(r.Context(), &itemModel); err != nil {
		http.Error(w, "Failed to add item", http.StatusInternalServerError)
		return
	}

	resp := "stock item succesfully created"
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) ListByLocation(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) GetItem(w http.ResponseWriter, r *http.Request) {

}
