package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"stocks/internal/constants"
	"stocks/internal/dto"
	"stocks/internal/service"
)

type Handler struct {
	service service.StockService
}

func NewHandler(service service.StockService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) AddStock(w http.ResponseWriter, r *http.Request) {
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

	if err := h.service.AddItem(r.Context(), req.ToModel()); err != nil {
		if errors.Is(err, constants.ErrInvalidSKU) || errors.Is(err, constants.ErrAlreadyAdded) {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}

		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)

		return
	}

	WriteSuccess(w, SuccessResponse{Message: "Stock item succesfully created"})
}

func (h *Handler) DeleteStock(w http.ResponseWriter, r *http.Request) {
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

	WriteSuccess(w, SuccessResponse{Message: "Stock item succesfully deleted"})
}

func (h *Handler) ListStocksByLocation(w http.ResponseWriter, r *http.Request) {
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

	result, err := h.service.ListByLocation(r.Context(), req.ToModel())
	if err != nil {
		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, SuccessResponse{Data: ToListStocksResponse(result)})
}

func (h *Handler) GetStock(w http.ResponseWriter, r *http.Request) {
	var req dto.StockItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	defer r.Body.Close()

	if err := req.Validate(); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.service.GetItemBySKU(r.Context(), req.SKU)
	if err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			WriteError(w, http.StatusNotFound, err.Error())
			return
		}

		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)

		return
	}

	WriteSuccess(w, SuccessResponse{Data: ToStockItemResponse(item)})
}
