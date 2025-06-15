package handler

import (
	"net/http"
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

}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) ListByLocation(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) GetItem(w http.ResponseWriter, r *http.Request) {

}
