package models

type CartItem struct {
	UserID int64
	SKU    uint32
	Count  uint16
}

type ClearCart struct {
	UserID int64
}

type DeleteCartItem struct {
	UserID int64
	SKU    uint32
}

type CartList struct {
	UserID int64
}

type CartItemModel struct {
	SKU   uint32
	Count uint16
	Name  string
	Price uint32
}
