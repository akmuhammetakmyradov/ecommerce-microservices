package dto

import "errors"

type DeleteStockRequest struct {
	UserID int64  `json:"userID"`
	SKU    uint32 `json:"sku"`
}

func (r *DeleteStockRequest) Validate() error {
	if r.UserID == 0 {
		return errors.New("userID is required")
	}

	if r.SKU == 0 {
		return errors.New("sku is required")
	}

	return nil
}
