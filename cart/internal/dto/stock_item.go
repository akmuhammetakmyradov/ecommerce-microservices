package dto

type StockItemResponse struct {
	SKU      uint32 `json:"sku"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Count    uint16 `json:"count"`
	Price    uint32 `json:"price"`
	Location string `json:"location"`
}

type StockItemRequest struct {
	SKU uint32 `json:"sku"`
}

var ErrorResponse struct {
	Message string `json:"message"`
}
