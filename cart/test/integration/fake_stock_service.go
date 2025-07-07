package integration

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync"
)

var onceStock sync.Once

type stockItem struct {
	Name  string `json:"name"`
	Price uint32 `json:"price"`
	Count uint32 `json:"count"`
}

type stockItemRequest struct {
	SKU uint32 `json:"sku"`
}

type apiResponse struct {
	Data stockItem `json:"data"`
}

var fakeStockDB = map[uint32]stockItem{
	1001: {Name: "Item A", Price: 50, Count: 10},
	1002: {Name: "Item B", Price: 75, Count: 5},
	1003: {Name: "Item C", Price: 20, Count: 0}, // out of stock
}

func StartFakeStockService() {
	onceStock.Do(func() {
		mux := http.NewServeMux()

		mux.HandleFunc("/stocks/item/get", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}

			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "failed to read request", http.StatusBadRequest)
				return
			}
			defer r.Body.Close()

			var req stockItemRequest
			if err := json.Unmarshal(body, &req); err != nil {
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				log.Printf("🔴 Invalid JSON: %v", err)
				return
			}

			item, ok := fakeStockDB[req.SKU]
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				log.Printf("⚠️ SKU not found: %v", req.SKU)
				return
			}

			resp := apiResponse{Data: item}

			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(resp); err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				log.Printf("❌ Failed to encode response: %v", err)
			}
		})

		go func() {
			addr := ":9090"
			log.Printf("📦 Starting fake stock service on %s", addr)
			if err := http.ListenAndServe(addr, mux); err != nil {
				log.Fatalf("❌ Fake stock service failed: %v", err)
			}
		}()
	})
}
