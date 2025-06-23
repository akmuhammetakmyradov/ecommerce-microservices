package dto

import (
	"cart/internal/constants"
	"cart/internal/models"
)

type DeleteCartItemRequest struct {
	UserID int64  `json:"userID"`
	SKU    uint32 `json:"sku"`
}

func (req *DeleteCartItemRequest) Validate() error {
	if req.UserID <= 0 {
		return constants.ErrInvalidUserID
	}

	if req.SKU == 0 {
		return constants.ErrInvalidSKU
	}

	return nil
}

func (r DeleteCartItemRequest) ToModel() models.DeleteCartItem {
	return models.DeleteCartItem{
		UserID: r.UserID,
		SKU:    r.SKU,
	}
}
