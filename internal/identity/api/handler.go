package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/postech-gr36/mecaniflow/internal/identity/domain"
	"github.com/postech-gr36/mecaniflow/internal/platform/token"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type AuthHandler struct {
	srv       *domain.AuthSrv
	jwtSecret string
}

func NewAuthHandler(srv *domain.AuthSrv, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		srv:       srv,
		jwtSecret: jwtSecret,
	}
}

func (h *AuthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /auth", h.Login)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.Email == "" || req.Password == "" {
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	user, err := h.srv.Login(req.Email, req.Password)
	if err != nil {
		writeError(w, err)
		return
	}

	jwt, err := token.New(h.jwtSecret, user.ID)
	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(LoginResponse{Token: jwt}); err != nil {
		slog.Error("failed to encode login response", "error", err)
	}
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
	default:
		slog.Error("login failed", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
