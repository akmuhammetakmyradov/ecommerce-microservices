package dto

type ListStockRequest struct {
	UserID      int64  `json:"userID"`
	Location    string `json:"location"`
	PageSize    int64  `json:"pageSize"`
	CurrentPage int64  `json:"currentPage"`
}

type ListStockResponse struct {
	Items []StockItemDTO `json:"items"`
}

type StockItemDTO struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Count    uint16 `json:"count"`
	Price    uint32 `json:"price"`
	Location string `json:"location"`
}
