package handler

import (
	"cart/internal/constants"
	"cart/internal/dto"
	"cart/internal/service"
	"encoding/json"
	"errors"
	"net/http"
)

type Handler struct {
	service service.CartService
}

func NewHandler(service service.CartService) *Handler {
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

	if err := h.service.AddItemToCart(r.Context(), req.ToModel()); err != nil {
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

	WriteSuccess(w, SuccessResponse{Message: "item succesfully added"})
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

	resp, err := h.service.ListCartItems(r.Context(), req.UserID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, SuccessResponse{Data: dto.ToCartListResponse(resp)})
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

	if err := h.service.DeleteItemFromCart(r.Context(), req.ToModel()); err != nil {
		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)
		return
	}

	WriteSuccess(w, SuccessResponse{Message: "item succesfully deleted"})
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

	if err := h.service.ClearCart(r.Context(), req.UserID); err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			WriteError(w, http.StatusNotFound, err.Error())
			return
		}

		WriteError(w, http.StatusInternalServerError, constants.InternalServerErrMessage)

		return
	}

	WriteSuccess(w, SuccessResponse{Message: "cart succesfully cleared"})
}
