package infrastructure

import (
	"fmt"
	"strings"

	"github.com/tailscale/golang-x-crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/postech-gr36/mecaniflow/internal/identity/domain"
)

func Seed(db *gorm.DB, name, email, password string, accessLevel domain.AccessLevel) (bool, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return false, fmt.Errorf("hash seed password: %w", err)
	}

	model := IdentityModel{
		Name:         name,
		Email:        strings.ToLower(strings.TrimSpace(email)),
		PasswordHash: string(hash),
		AccessLevel:  accessLevel,
	}
	result := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, DoNothing: true}).Create(&model)
	if result.Error != nil {
		return false, fmt.Errorf("seed identity %s: %w", model.Email, result.Error)
	}
	return result.RowsAffected == 1, nil
}
