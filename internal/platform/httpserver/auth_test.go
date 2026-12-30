package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/postech-gr36/mecaniflow/internal/platform/token"
)

const secret = "0123456789abcdef0123456789abcdef"

func TestRequireAuth(t *testing.T) {
	valid, err := token.New(secret, 1)
	if err != nil {
		t.Fatal(err)
	}
	server := New("8080", secret, pingHandler{})

	tests := []struct {
		name   string
		path   string
		header string
		status int
	}{
		{"public route", "/health", "", http.StatusOK},
		{"without token", "/ping", "", http.StatusUnauthorized},
		{"without Bearer", "/ping", valid, http.StatusUnauthorized},
		{"invalid token", "/ping", "Bearer abc", http.StatusUnauthorized},
		{"valid token", "/ping", "Bearer " + valid, http.StatusOK},
		{"unknown route", "/notfound", "", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			server.Handler.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Errorf("expected %d, got %d", tt.status, rec.Code)
			}
			if tt.status == http.StatusUnauthorized && rec.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Errorf("expected WWW-Authenticate: Bearer header on 401")
			}
		})
	}
}
