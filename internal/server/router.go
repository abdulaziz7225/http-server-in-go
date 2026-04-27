package server

import (
	"net/http"

	"example.com/httpserver/internal/handlers"
	"example.com/httpserver/internal/middleware"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.GetRoot)
	mux.HandleFunc("/hello", handlers.GetHello)
	mux.HandleFunc("/api/message", handlers.HandleJSON)

	handler := middleware.Headers(mux)
	handler = middleware.Logging(handler)
	return handler
}
