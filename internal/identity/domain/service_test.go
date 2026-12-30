package domain

import (
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

type fakeIdentityRepository struct {
	identity    *Identity
	err         error
	calledEmail string
}

func (f *fakeIdentityRepository) FindByEmail(email string) (*Identity, error) {
	f.calledEmail = email
	return f.identity, f.err
}

func hashPassword(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return string(hash)
}

func TestLogin(t *testing.T) {
	const (
		email      = "janedoe@email.com"
		password   = "s3cret"
		fakeSecret = "fake-secret"
	)
	fakeHash := []byte(hashPassword(t, fakeSecret))
	errDB := errors.New("connection refused")

	tests := []struct {
		name     string
		repo     *fakeIdentityRepository
		password string
		wantErr  error
	}{
		{
			name:     "valid credentials",
			repo:     &fakeIdentityRepository{identity: NewIdentity(1, "Jane Doe", email, hashPassword(t, password), AccessLevelAdmin)},
			password: password,
		},
		{
			name:     "wrong password",
			repo:     &fakeIdentityRepository{identity: NewIdentity(1, "Jane Doe", email, hashPassword(t, password), AccessLevelAdmin)},
			password: "wrong",
			wantErr:  ErrInvalidCredentials,
		},
		{
			name:     "empty password",
			repo:     &fakeIdentityRepository{identity: NewIdentity(1, "Jane Doe", email, hashPassword(t, password), AccessLevelAdmin)},
			password: "",
			wantErr:  ErrInvalidCredentials,
		},
		{
			name:     "malformed stored hash",
			repo:     &fakeIdentityRepository{identity: NewIdentity(1, "Jane Doe", email, "not-a-bcrypt-hash", AccessLevelAdmin)},
			password: password,
			wantErr:  ErrInvalidCredentials,
		},
		{
			name:     "user not found",
			repo:     &fakeIdentityRepository{err: ErrUserNotFound},
			password: password,
			wantErr:  ErrInvalidCredentials,
		},
		{
			name:     "user not found with the fake secret as password",
			repo:     &fakeIdentityRepository{err: ErrUserNotFound},
			password: fakeSecret,
			wantErr:  ErrInvalidCredentials,
		},
		{
			name:     "repository error is propagated",
			repo:     &fakeIdentityRepository{err: errDB},
			password: password,
			wantErr:  errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := NewAuthSrv(tt.repo, fakeHash)

			identity, err := srv.Login(email, tt.password)

			if tt.repo.calledEmail != email {
				t.Errorf("expected repository to be queried with %q, got %q", email, tt.repo.calledEmail)
			}
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				if identity != nil {
					t.Errorf("expected nil identity on error, got %+v", identity)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if identity != tt.repo.identity {
				t.Errorf("expected identity %+v, got %+v", tt.repo.identity, identity)
			}
		})
	}
}
