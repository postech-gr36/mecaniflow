package infrastructure

type CustomerModel struct {
	ID          string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name        string `gorm:"type:varchar(255);not null"`
	Document    string `gorm:"type:varchar(255);"`
	PhoneNumber string `gorm:"type:varchar(255);"`
	Email       string `gorm:"type:varchar(255);"`
}
