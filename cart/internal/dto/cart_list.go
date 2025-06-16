package dto

import "cart/internal/constants"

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
