package handlers

import (
	"encoding/json"
	"net/http"
)

type HealthResponse struct {
	Status     string `json:"status"`
	Enviroment string `json:"env"`
	Message    string `json:"message"`
}

func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:     "Healthy",
		Enviroment: "Development",
		Message:    "Server is healthy",
	}

	w.Header().Set("Content-Type", "application-json")
	w.WriteHeader(http.StatusOK)

	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, "Failed to encode JSON response", http.StatusInternalServerError)
	}
}
