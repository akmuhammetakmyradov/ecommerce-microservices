package models

type StockItem struct {
	SKU      string
	Name     string
	Type     string
	Count    uint16
	Price    uint32
	Location string
}
