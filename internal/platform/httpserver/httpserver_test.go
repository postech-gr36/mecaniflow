package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type pingHandler struct{}

func (pingHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("pong"))
	})
}

func TestNew(t *testing.T) {
	server := New("8080", secret, pingHandler{})

	if server.Addr != ":8080" {
		t.Errorf("expected :8080, got %s", server.Addr)
	}

	tests := []struct {
		path   string
		status int
		body   string
	}{
		{"/health", http.StatusOK, "OK"},
		{"/ping", http.StatusUnauthorized, "Unauthorized\n"},
		{"/notfound", http.StatusNotFound, "404 page not found\n"},
	}

	for _, tt := range tests {
		rec := httptest.NewRecorder()
		server.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

		if rec.Code != tt.status {
			t.Errorf("%s: expected %d, got %d", tt.path, tt.status, rec.Code)
		}
		if rec.Body.String() != tt.body {
			t.Errorf("%s: expected %q, got %q", tt.path, tt.body, rec.Body.String())
		}
	}
}
