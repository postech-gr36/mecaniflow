package infrastructure

import "gorm.io/gorm"

type CustomerModel struct {
	gorm.Model
	Name        string `gorm:"type:varchar(255);not null"`
	Document    string `gorm:"type:varchar(14);uniqueindex;not null"`
	PhoneNumber string `gorm:"type:varchar(255);"`
	Email       string `gorm:"type:varchar(255);"`
}

func (CustomerModel) TableName() string {
	return "customers"
}

type CustomerRepository struct {
	db *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) *CustomerRepository {
	return &CustomerRepository{db: db}
}
