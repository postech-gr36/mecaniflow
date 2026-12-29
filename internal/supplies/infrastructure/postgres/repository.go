package postgres

import (
	"errors"

	"gorm.io/gorm"

	"github.com/postech-gr36/mecaniflow/internal/supplies/domain"
)

type SupplyModel struct {
	gorm.Model
	Name            string  `gorm:"type:varchar(255);not null"`
	Description     string  `gorm:"type:varchar(255);not null"`
	Price           float64 `gorm:"type:numeric(8,2);not null"`
	QuantityInStock int     `gorm:"not null"`
	MinQuantity     int     `gorm:"not null"`
}

func (SupplyModel) TableName() string {
	return "supplies"
}

type SupplyRepository struct {
	db *gorm.DB
}

// Compile-time check that SupplyRepository implements domain.SupplyRepository.
var _ domain.SupplyRepository = (*SupplyRepository)(nil)

func NewSupplyRepository(db *gorm.DB) *SupplyRepository {
	return &SupplyRepository{db: db}
}

func (r *SupplyRepository) Save(supply *domain.Supply) error {
	model := &SupplyModel{
		Name:            supply.Name,
		Description:     supply.Description,
		Price:           supply.Price,
		QuantityInStock: supply.QuantityInStock,
		MinQuantity:     supply.MinQuantity,
	}

	result := r.db.Create(model)
	if result.Error != nil {
		return result.Error
	}

	supply.ID = model.ID
	return nil
}

func (r *SupplyRepository) FindByID(id uint) (*domain.Supply, error) {
	var model SupplyModel
	result := r.db.First(&model, id)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, domain.ErrSupplyNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}

	return toDomain(&model), nil
}

func (r *SupplyRepository) Update(supply *domain.Supply) error {
	model := &SupplyModel{
		Model:           gorm.Model{ID: supply.ID},
		Name:            supply.Name,
		Description:     supply.Description,
		Price:           supply.Price,
		QuantityInStock: supply.QuantityInStock,
		MinQuantity:     supply.MinQuantity,
	}

	result := r.db.Save(model)
	return result.Error
}

func (r *SupplyRepository) Delete(id uint) error {
	result := r.db.Delete(&SupplyModel{}, id)
	return result.Error
}

func (r *SupplyRepository) FindAll() ([]*domain.Supply, error) {
	var models []SupplyModel
	result := r.db.Find(&models)
	if result.Error != nil {
		return nil, result.Error
	}

	supplies := make([]*domain.Supply, len(models))
	for i, model := range models {
		supplies[i] = toDomain(&model)
	}

	return supplies, nil
}

func toDomain(model *SupplyModel) *domain.Supply {
	return &domain.Supply{
		ID:              model.ID,
		Name:            model.Name,
		Description:     model.Description,
		Price:           model.Price,
		QuantityInStock: model.QuantityInStock,
		MinQuantity:     model.MinQuantity,
	}
}
