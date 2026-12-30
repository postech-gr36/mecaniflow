// Package httpserver builds the HTTP server: router, JWT authentication middleware,
// error handling and Swagger UI.
package httpserver

import (
	"net/http"
	"time"
)

type Routes interface {
	// RegisterRoutes registers the routes for the HTTP server.
	RegisterRoutes(mux *http.ServeMux)
}

func New(port, jwtSecret string, handlers ...Routes) *http.Server {
	mux := http.NewServeMux()

	// TODO Implements error handling and Swagger UI.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	for _, handler := range handlers {
		handler.RegisterRoutes(mux)
	}

	return &http.Server{
		Addr:              ":" + port,
		Handler:           requireAuth(mux, jwtSecret),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
}
