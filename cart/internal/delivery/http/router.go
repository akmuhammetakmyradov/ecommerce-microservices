package httpapi

import (
	"cart/internal/delivery/http/handler"
	"net/http"
)

const (
	addItemToCartURL      = "/cart/item/add"
	deleteItemFromCartURL = "/cart/item/delete"
	cartListURL           = "/cart/list"
	clearCartURL          = "/cart/clear"
)

func NewRouter(mux *http.ServeMux, h *handler.Handler) http.Handler {
	mux.HandleFunc(addItemToCartURL, methodHandler(http.MethodPost, h.AddItemToCart))
	mux.HandleFunc(deleteItemFromCartURL, methodHandler(http.MethodDelete, h.DeleteItemFromCart))
	mux.HandleFunc(cartListURL, methodHandler(http.MethodPost, h.CartList))
	mux.HandleFunc(clearCartURL, methodHandler(http.MethodPost, h.ClearCart))

	return mux
}

func methodHandler(method string, handlerFunc http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		handlerFunc(w, r)
	}
}
