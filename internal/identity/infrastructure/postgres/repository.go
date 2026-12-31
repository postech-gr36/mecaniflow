package infrastructure

import (
	"errors"

	"github.com/postech-gr36/mecaniflow/internal/identity/domain"
	"gorm.io/gorm"
)

type IdentityModel struct {
	gorm.Model
	ID           uint               `gorm:"primaryKey"`
	Name         string             `gorm:"varchar(100);not null"`
	Email        string             `gorm:"uniqueIndex;varchar(255);not null"`
	PasswordHash string             `gorm:"varchar(255);not null"`
	AccessLevel  domain.AccessLevel `gorm:"smallint;not null"`
}

func (IdentityModel) TableName() string {
	return "identities"
}

type IdentityRepository struct {
	db *gorm.DB
}

// Compile-time check that IdentityRepository implements domain.IdentityRepository.
var _ domain.IdentityRepository = (*IdentityRepository)(nil)

func NewIdentityRepository(db *gorm.DB) *IdentityRepository {
	return &IdentityRepository{db: db}
}

func (r *IdentityRepository) FindByEmail(email string) (*domain.Identity, error) {
	var model IdentityModel
	result := r.db.Where("email = ?", email).First(&model)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, domain.ErrUserNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}

	return toDomain(&model), nil
}

func toDomain(model *IdentityModel) *domain.Identity {
	return &domain.Identity{
		ID:           model.ID,
		Name:         model.Name,
		Email:        model.Email,
		PasswordHash: model.PasswordHash,
		AccessLevel:  model.AccessLevel,
	}
}
