package postgres

import (
	"errors"
	"log/slog"

	"github.com/postech-gr36/mecaniflow/internal/services/domain"
	"gorm.io/gorm"
)

type ServiceModel struct {
	gorm.Model
	Name        string  `gorm:"type:varchar(255);not null"`
	Description string  `gorm:"type:varchar(255);not null"`
	BasePrice   float64 `gorm:"type:numeric(8,2);not null"`
}

func (ServiceModel) TableName() string { return "services" }

type ServiceRepository struct {
	db *gorm.DB
}

// Compile-time check that ServiceRepository implements domain.ServiceRepository.
var _ domain.ServiceRepository = (*ServiceRepository)(nil)

func NewServiceRepository(db *gorm.DB) *ServiceRepository { return &ServiceRepository{db: db} }

func (r *ServiceRepository) Save(service *domain.Service) error {
	slog.Debug("ServiceRepository :: saving service: ", slog.String("name", service.Name))
	model := &ServiceModel{
		Name:        service.Name,
		Description: service.Description,
		BasePrice:   service.BasePrice,
	}

	result := r.db.Create(model)
	if result.Error != nil {
		return result.Error
	}

	service.ID = model.ID

	slog.Debug("ServiceRepository :: service saved: ", slog.Uint64("id", uint64(service.ID)))

	return nil
}

func (r *ServiceRepository) FindByID(id uint) (*domain.Service, error) {
	slog.Debug("ServiceRepository :: looking service by id: ", slog.Uint64("id", uint64(id)))

	var model ServiceModel
	result := r.db.First(&model, id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, domain.ErrServiceNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}

	slog.Debug("ServiceRepository :: found service, returning")

	return toDomain(&model), nil
}

func (r *ServiceRepository) Update(service *domain.Service) error {
	slog.Debug("ServiceRepository :: updating service: ",
		slog.String("name", service.Name),
		slog.Uint64("id", uint64(service.ID)))

	model := &ServiceModel{
		Model:       gorm.Model{ID: service.ID},
		Name:        service.Name,
		Description: service.Description,
		BasePrice:   service.BasePrice,
	}

	result := r.db.Save(model)

	slog.Debug("ServiceRepository :: service updated, returning")

	return result.Error
}

func (r *ServiceRepository) Delete(id uint) error {
	slog.Debug("ServiceRepository :: deleting service: ", slog.Uint64("id", uint64(id)))

	result := r.db.Delete(&ServiceModel{}, id)

	slog.Debug("ServiceRepository :: service deleted , returning")

	return result.Error
}

func (r *ServiceRepository) FindAll() ([]*domain.Service, error) {
	slog.Debug("ServiceRepository :: getting all services")

	var models []ServiceModel
	result := r.db.Find(&models)
	if result.Error != nil {
		return nil, result.Error
	}

	Services := make([]*domain.Service, len(models))
	for i, model := range models {
		Services[i] = toDomain(&model)
	}

	slog.Debug("ServiceRepository :: done, returning")

	return Services, nil
}

func toDomain(model *ServiceModel) *domain.Service {
	return &domain.Service{
		ID:          model.ID,
		Name:        model.Name,
		Description: model.Description,
		BasePrice:   model.BasePrice,
	}
}
