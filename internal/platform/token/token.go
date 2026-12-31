// Package token creates and validates the JWT used by the administrative APIs.
package token

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const duration = 8 * time.Hour

func New(secret string, userID uint) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatUint(uint64(userID), 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func Validate(secret, token string) error {
	key := func(*jwt.Token) (any, error) { return []byte(secret), nil }
	_, err := jwt.Parse(token, key, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	return err
}
