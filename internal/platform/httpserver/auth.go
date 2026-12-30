package httpserver

import (
	"net/http"
	"strings"

	"github.com/postech-gr36/mecaniflow/internal/platform/token"
)

// Routes that work without a token, written as they are registered on the mux.
var publicRoutes = map[string]bool{
	"/health":    true,
	"POST /auth": true,
}

func requireAuth(mux *http.ServeMux, jwtSecret string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The pattern is empty when no route matches; the mux answers 404 or 405.
		_, pattern := mux.Handler(r)
		if pattern == "" || publicRoutes[pattern] {
			mux.ServeHTTP(w, r)
			return
		}

		bearer, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token.Validate(jwtSecret, bearer) != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
