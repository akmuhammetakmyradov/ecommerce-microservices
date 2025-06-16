package dto

type DeleteStockRequest struct {
	UserID int64  `json:"userID"`
	SKU    uint32 `json:"sku"`
}
