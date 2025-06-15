package dto

type DeleteStockRequest struct {
	UserID int64  `json:"userID"`
	SKU    string `json:"sku"`
}
