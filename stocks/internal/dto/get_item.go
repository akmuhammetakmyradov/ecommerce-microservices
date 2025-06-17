package dto

import "errors"

type GetItemRequest struct {
	Sku uint32 `json:"sku"`
}

func (r *GetItemRequest) Validate() error {
	if r.Sku == 0 {
		return errors.New("SKU must be greater than 0")
	}

	return nil
}
