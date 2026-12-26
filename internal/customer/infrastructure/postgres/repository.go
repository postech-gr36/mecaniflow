package postgres

import (
	"errors"

	"gorm.io/gorm"

	"github.com/postech-gr36/mecaniflow/internal/customer/domain"
)

type CustomerModel struct {
	gorm.Model
	Name        string `gorm:"type:varchar(255);not null"`
	Document    string `gorm:"type:varchar(14);uniqueIndex;not null"`
	PhoneNumber string `gorm:"type:varchar(255);"`
	Email       string `gorm:"type:varchar(255);"`
}

func (CustomerModel) TableName() string {
	return "customers"
}

type CustomerRepository struct {
	db *gorm.DB
}

// Compile-time check that CustomerRepository implements domain.CustomerRepository.
var _ domain.CustomerRepository = (*CustomerRepository)(nil)

func NewCustomerRepository(db *gorm.DB) *CustomerRepository {
	return &CustomerRepository{db: db}
}

func (r *CustomerRepository) Save(customer *domain.Customer) error {
	model := &CustomerModel{
		Name:        customer.Name,
		Document:    customer.Document,
		PhoneNumber: customer.PhoneNumber,
		Email:       customer.Email,
	}

	result := r.db.Create(model)
	if result.Error != nil {
		return result.Error
	}

	customer.ID = model.ID
	return nil
}

func (r *CustomerRepository) FindByID(id uint) (*domain.Customer, error) {
	var model CustomerModel
	result := r.db.First(&model, id)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, domain.ErrCustomerNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}

	return toDomain(&model), nil
}

func (r *CustomerRepository) FindByDocument(document string) (*domain.Customer, error) {
	var model CustomerModel
	result := r.db.Where("document = ?", document).First(&model)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, domain.ErrCustomerNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}

	return toDomain(&model), nil
}

func (r *CustomerRepository) Update(customer *domain.Customer) error {
	model := &CustomerModel{
		Model:       gorm.Model{ID: customer.ID},
		Name:        customer.Name,
		Document:    customer.Document,
		PhoneNumber: customer.PhoneNumber,
		Email:       customer.Email,
	}

	result := r.db.Save(model)
	return result.Error
}

func (r *CustomerRepository) Delete(id uint) error {
	result := r.db.Delete(&CustomerModel{}, id)
	return result.Error
}

func (r *CustomerRepository) FindAll() ([]*domain.Customer, error) {
	var models []CustomerModel
	result := r.db.Find(&models)
	if result.Error != nil {
		return nil, result.Error
	}

	customers := make([]*domain.Customer, len(models))
	for i, model := range models {
		customers[i] = toDomain(&model)
	}

	return customers, nil
}

func toDomain(model *CustomerModel) *domain.Customer {
	return &domain.Customer{
		ID:          model.ID,
		Name:        model.Name,
		Document:    model.Document,
		PhoneNumber: model.PhoneNumber,
		Email:       model.Email,
	}
}
