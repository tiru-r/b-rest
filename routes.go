package main

import "net/http"

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello-world", HelloHandler)
	return mux
}