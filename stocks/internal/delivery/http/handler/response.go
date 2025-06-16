package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"stocks/internal/models"
)

func WriteError(w http.ResponseWriter, code int, msg string) {
	resp := models.ErrorResponse{Error: msg}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("failed to write error response: %v", err)
	}
}

func WriteSuccess(w http.ResponseWriter, data models.SuccessResponse) {
	resp, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "Failed to marshal response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(resp); err != nil {
		log.Printf("failed to write success response: %v", err)
	}
}
