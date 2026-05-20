package app

import (
	"Ecommerce/internal/handlers"
	"net/http"

	productHttp "Ecommerce/internal/product/delivery/http"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", handlers.HealthCheckHandler)
	// make separate routes or routers for every app
	mux.Handle("/products/", http.StripPrefix("/products", productHttp.ProductRouter()))
}
