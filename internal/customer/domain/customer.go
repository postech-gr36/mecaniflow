package domain

type Customer struct {
	ID          uint
	Name        string
	Document    string
	PhoneNumber string
	Email       string
}

func NewCustomer(ID uint, name, document, phoneNumber, email string) *Customer {
	return &Customer{
		ID:          ID,
		Name:        name,
		Document:    document,
		PhoneNumber: phoneNumber,
		Email:       email,
	}
}
