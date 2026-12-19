package domain

type Customer struct {
	Name        string
	Document    string
	PhoneNumber string
	Email       string
}

func NewCustomer(name, document, phoneNumber, email string) *Customer {
	return &Customer{
		Name:        name,
		Document:    document,
		PhoneNumber: phoneNumber,
		Email:       email,
	}
}
