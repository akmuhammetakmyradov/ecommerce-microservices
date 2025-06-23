package dto

import (
	"cart/internal/constants"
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
