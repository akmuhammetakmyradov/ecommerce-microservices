package httpapi

import (
	"log"
	"net/http"
	"stocks/internal/delivery/http/handler"
	"time"
)

const (
	addStockURL             = "/stocks/item/add"
	deleteStockURL          = "/stocks/item/delete"
	listStocksByLocationURL = "/stocks/list/location"
	getStockBySkuURL        = "/stocks/item/get"
)

func NewRouter(mux *http.ServeMux, h *handler.Handler) http.Handler {
	mux.HandleFunc(addStockURL, methodHandler(http.MethodPost, h.AddItem))
	mux.HandleFunc(deleteStockURL, methodHandler(http.MethodDelete, h.DeleteItem))
	mux.HandleFunc(listStocksByLocationURL, methodHandler(http.MethodPost, h.ListByLocation))
	mux.HandleFunc(getStockBySkuURL, methodHandler(http.MethodPost, h.GetItem))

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
