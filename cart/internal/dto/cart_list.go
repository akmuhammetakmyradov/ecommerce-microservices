package dto

import (
	"cart/internal/constants"
	"cart/internal/models"
)

type CartListRequest struct {
	UserID int64 `json:"userID"`
}

type CartItemDTO struct {
	SKU   uint32 `json:"sku"`
	Count uint16 `json:"count"`
	Name  string `json:"name"`
	Price uint32 `json:"price"`
}

type CartListResponse struct {
	Items      []CartItemDTO `json:"items"`
	TotalPrice uint32        `json:"totalPrice"`
}

func (req *CartListRequest) Validate() error {
	if req.UserID <= 0 {
		return constants.ErrInvalidUserID
	}

	return nil
}

func (r CartItemDTO) ToModel() models.CartItemModel {
	return models.CartItemModel{
		Name:  r.Name,
		SKU:   r.SKU,
		Count: r.Count,
		Price: r.Price,
	}
}

func ToCartListResponse(cart models.CartItemsList) CartListResponse {
	items := make([]CartItemDTO, 0, len(cart.Items))

	for _, item := range cart.Items {
		items = append(items, CartItemDTO{
			SKU:   item.SKU,
			Count: item.Count,
			Name:  item.Name,
			Price: item.Price,
		})
	}

	return CartListResponse{
		Items:      items,
		TotalPrice: cart.TotalPrice,
	}
}
