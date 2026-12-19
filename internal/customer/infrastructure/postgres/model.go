package infrastructure

import "gorm.io/gorm"

type CustomerModel struct {
	Name        string `gorm:"type:varchar(255);not null"`
	Document    string `gorm:"type:varchar(14);uniqueindex;not null"`
	PhoneNumber string `gorm:"type:varchar(255);"`
	Email       string `gorm:"type:varchar(255);"`
	gorm.Model
}
