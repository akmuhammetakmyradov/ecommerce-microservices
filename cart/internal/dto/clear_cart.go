package dto

import (
	"cart/internal/constants"
	"cart/internal/models"
)

type ClearCartRequest struct {
	UserID int64 `json:"userID"`
}

func (req *ClearCartRequest) Validate() error {
	if req.UserID <= 0 {
		return constants.ErrInvalidUserID
	}

	return nil
}

func (r ClearCartRequest) ToModel() models.ClearCart {
	return models.ClearCart{
		UserID: r.UserID,
	}
}
