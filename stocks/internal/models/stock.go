package models

type StockItem struct {
	ID       int64
	UserID   int64
	SKU      uint64
	Name     string
	Type     string
	Count    uint16
	Price    uint32
	Location string
}

type ResultListByLocation []StockItem
