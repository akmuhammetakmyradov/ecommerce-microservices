package dto

import "cart/internal/constants"

type AddCartItemRequest struct {
	UserID int64  `json:"userID"`
	SKU    uint32 `json:"sku"`
	Count  uint16 `json:"count"`
}

func (req *AddCartItemRequest) Validate() error {
	if req.UserID <= 0 {
		return constants.ErrInvalidUserID
	}
	if req.SKU == 0 {
		return constants.ErrInvalidSKU
	}
	if req.Count == 0 {
		return constants.ErrInvalidCount
	}
	return nil
}
