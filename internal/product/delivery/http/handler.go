package http

import (
	"encoding/json"
	"net/http"
)

type ProductTestResponse struct {
	Message string `json:"msg"`
	App     string `json:"app"`
}

func TestProductHandler(w http.ResponseWriter, r *http.Request) {
	testResp := ProductTestResponse{
		Message: "Welcome from Product module",
		App:     "Product",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(testResp); err != nil {
		http.Error(w, "Failed to encode product JSON", http.StatusInternalServerError)
	}
}
