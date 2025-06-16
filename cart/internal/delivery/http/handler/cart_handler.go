package handler

import (
	"cart/internal/service"
	"net/http"
)

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) AddItemToCart(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) DeleteItemFromCart(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) CartList(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) ClearCart(w http.ResponseWriter, r *http.Request) {

}
