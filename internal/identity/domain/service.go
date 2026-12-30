package domain

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type AuthSrv struct {
	repo     IdentityRepository
	fakeHash []byte
}

func NewAuthSrv(repo IdentityRepository, fakeHash []byte) *AuthSrv {
	return &AuthSrv{repo: repo, fakeHash: fakeHash}
}

func (s *AuthSrv) Login(email string, password string) (*Identity, error) {
	identity, err := s.repo.FindByEmail(email)
	if errors.Is(err, ErrUserNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.fakeHash, []byte(password))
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
