package dto

import "errors"

type StockItemRequest struct {
	SKU uint32 `json:"sku"`
}

func (r *StockItemRequest) Validate() error {
	if r.SKU == 0 {
		return errors.New("SKU must be greater than 0")
	}

	return nil
}
