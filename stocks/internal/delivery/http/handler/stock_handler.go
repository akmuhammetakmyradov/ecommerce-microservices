package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"stocks/internal/constants"
	"stocks/internal/dto"
	"stocks/internal/models"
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
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	if err := req.Validate(); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	itemModel := dto.ToModelAddItem(req)

	if err := h.service.AddItem(r.Context(), &itemModel); err != nil {
		if errors.Is(err, constants.ErrInvalidSKU) {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, models.SuccessResponse{Message: "Stock item succesfully created"})
}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	var req dto.DeleteStockRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	if err := req.Validate(); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.DeleteItem(r.Context(), req.SKU); err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, models.SuccessResponse{Message: "Stock item succesfully deleted"})
}

func (h *Handler) ListByLocation(w http.ResponseWriter, r *http.Request) {
	var req dto.ListStockRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	if err := req.Validate(); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.service.ListByLocation(r.Context(), &req)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, models.SuccessResponse{Data: result})
}

func (h *Handler) GetItem(w http.ResponseWriter, r *http.Request) {
	var req dto.GetItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	if err := req.Validate(); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.service.GetItemBySKU(r.Context(), req.Sku)
	if err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, models.SuccessResponse{Data: item})
}
