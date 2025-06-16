package http

import (
	"net/http"
	"stocks/internal/delivery/http/handler"
	"stocks/internal/service"
)

const (
	addStockURL             = "/stocks/item/add"
	deleteStockURL          = "/stocks/item/delete"
	listStocksByLocationURL = "/stocks/list/location"
	getStockBySkuURL        = "/stocks/item/get"
)

func NewRouter(stockService *service.Service) http.Handler {
	mux := http.NewServeMux()
	h := handler.NewHandler(stockService)

	mux.HandleFunc(addStockURL, methodHandler(http.MethodPost, h.AddItem))
	mux.HandleFunc(deleteStockURL, methodHandler(http.MethodPost, h.DeleteItem))
	mux.HandleFunc(listStocksByLocationURL, methodHandler(http.MethodPost, h.ListByLocation))
	mux.HandleFunc(getStockBySkuURL, methodHandler(http.MethodPost, h.GetItem))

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
