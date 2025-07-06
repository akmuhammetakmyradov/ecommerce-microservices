package integration

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
)

var onceStock sync.Once

func StartFakeStockService() {
	onceStock.Do(func() {
		mux := http.NewServeMux()

		mux.HandleFunc("/stock/", func(w http.ResponseWriter, r *http.Request) {
			sku := r.URL.Path[len("/stock/"):]
			switch sku {
			case "1001":
				resp := map[string]interface{}{
					"name":  "Item A",
					"price": 50,
					"count": 10,
				}
				_ = json.NewEncoder(w).Encode(resp)
			case "9999":
				http.Error(w, "not found", http.StatusNotFound)
			default:
				http.Error(w, "unknown SKU", http.StatusBadRequest)
			}
		})

		go func() {
			log.Println("📦 Starting fake stock service on :9090")
			err := http.ListenAndServe(":9090", mux)
			if err != nil {
				log.Fatalf("❌ Fake stock service failed: %v", err)
			}
		}()
	})
}
