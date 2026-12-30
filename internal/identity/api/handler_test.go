package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tailscale/golang-x-crypto/bcrypt"

	"github.com/postech-gr36/mecaniflow/internal/identity/domain"
	"github.com/postech-gr36/mecaniflow/internal/platform/token"
)

const (
	secret    = "0123456789abcdef0123456789abcdef"
	email     = "admin@mecaniflow.com"
	password  = "s3cret"
	validBody = `{"email":"admin@mecaniflow.com","password":"s3cret"}`
)

type repoMock struct {
	identity *domain.Identity
	err      error
}

func (m *repoMock) FindByEmail(email string) (*domain.Identity, error) {
	if m.err != nil {
		return nil, m.err
	}
	if email != m.identity.Email {
		return nil, domain.ErrUserNotFound
	}
	return m.identity, nil
}

func login(t *testing.T, jwtSecret, body string, repoErr error) *httptest.ResponseRecorder {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo := &repoMock{
		identity: domain.NewIdentity(1, "Admin", email, string(hash), domain.AccessLevelAdmin),
		err:      repoErr,
	}
	mux := http.NewServeMux()
	NewAuthHandler(domain.NewAuthSrv(repo), jwtSecret).RegisterRoutes(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/auth", strings.NewReader(body)))
	return rec
}

func TestLoginStatusCodes(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
	}{
		{"valid credentials", validBody, nil, http.StatusOK},
		{"invalid body", "{", nil, http.StatusBadRequest},
		{"missing email", `{"password":"s3cret"}`, nil, http.StatusBadRequest},
		{"missing password", `{"email":"admin@mecaniflow.com"}`, nil, http.StatusBadRequest},
		{"wrong password", `{"email":"admin@mecaniflow.com","password":"wrong"}`, nil, http.StatusUnauthorized},
		{"unknown email", `{"email":"other@mecaniflow.com","password":"s3cret"}`, nil, http.StatusUnauthorized},
		{"repository error", validBody, errors.New("db error"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if rec := login(t, secret, tt.body, tt.err); rec.Code != tt.status {
				t.Errorf("expected %d, got %d (%s)", tt.status, rec.Code, rec.Body)
			}
		})
	}
}

func TestLoginReturnsValidToken(t *testing.T) {
	rec := login(t, secret, validBody, nil)

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("expected Cache-Control no-store, got %q", cc)
	}

	var resp LoginResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if err := token.Validate(secret, resp.Token); err != nil {
		t.Errorf("expected valid token, got %v", err)
	}
}
