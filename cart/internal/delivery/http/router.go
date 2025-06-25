package httpapi

import (
	"cart/internal/delivery/http/handler"
	"log"
	"net/http"
	"time"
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
		start := time.Now()

		if r.Method != method {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		handlerFunc(w, r)

		log.Printf("%s %s - %v", r.Method, r.URL.Path, time.Since(start))
	}
}
