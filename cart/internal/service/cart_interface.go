package service

import (
	"cart/internal/dto"
	"cart/internal/models"
	"context"
)

type CartService interface {
	AddItemToCart(ctx context.Context, params models.CartItem) error
	ListCartItems(ctx context.Context, params models.CartList) (dto.CartListResponse, error)
	DeleteItemFromCart(ctx context.Context, params models.DeleteCartItem) error
	ClearCart(ctx context.Context, params models.ClearCart) error
}
