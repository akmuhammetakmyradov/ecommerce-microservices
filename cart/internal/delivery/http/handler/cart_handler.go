package handler

import (
	"cart/internal/constants"
	"cart/internal/dto"
	"cart/internal/models"
	"cart/internal/service"
	"encoding/json"
	"errors"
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
	var req dto.AddCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	if err := req.Validate(); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	cartItem := req.ToModel()

	if err := h.service.AddItemToCart(r.Context(), &cartItem); err != nil {
		if errors.Is(err, constants.ErrInvalidSKU) {
			WriteError(w, http.StatusBadRequest, "Invalid SKU: item not found in stock")
			return
		}

		if errors.Is(err, constants.ErrInsufficientStocks) {
			WriteError(w, http.StatusPreconditionFailed, "Insufficient stock available")
			return
		}

		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, models.SuccessResponse{Message: "item succesfully added"})
}

func (h *Handler) CartList(w http.ResponseWriter, r *http.Request) {
	var req dto.CartListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	if err := req.Validate(); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	itemModel := req.ToModel()

	resp, err := h.service.ListCartItems(r.Context(), &itemModel)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, models.SuccessResponse{Data: resp})
}

func (h *Handler) DeleteItemFromCart(w http.ResponseWriter, r *http.Request) {
	var req dto.DeleteCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	if err := req.Validate(); err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	itemModel := req.ToModel()

	if err := h.service.DeleteItemFromCart(r.Context(), &itemModel); err != nil {
		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, models.SuccessResponse{Message: "item succesfully deleted"})
}

func (h *Handler) ClearCart(w http.ResponseWriter, r *http.Request) {
	var req dto.ClearCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	if err := req.Validate(); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	itemModel := req.ToModel()

	if err := h.service.ClearCart(r.Context(), &itemModel); err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, models.SuccessResponse{Message: "cart succesfully cleared"})
}
