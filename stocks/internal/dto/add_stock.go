package dto

type AddStockRequest struct {
	UserID   int64  `json:"userID"`
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Count    uint16 `json:"count"`
	Price    uint32 `json:"price"`
	Location string `json:"location"`
}
