package domain

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type AuthSrv struct {
	repo IdentityRepository
}

func NewAuthSrv(repo IdentityRepository) *AuthSrv {
	return &AuthSrv{repo: repo}
}

func (s *AuthSrv) Login(email string, password string) (*Identity, error) {
	identity, err := s.repo.FindByEmail(email)
	if errors.Is(err, ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(identity.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	return identity, nil
}
