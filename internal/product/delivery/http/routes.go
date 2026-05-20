package http

import "net/http"

func ProductRouter() http.Handler {
	productMux := http.NewServeMux()

	productMux.HandleFunc("GET /test", TestProductHandler)

	return productMux
}
