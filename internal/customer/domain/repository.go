package domain

type CustomerRepository interface {
	Save(customer *Customer) error
	FindByID(id uint) (*Customer, error)
	FindByDocument(document string) (*Customer, error)
	Update(customer *Customer) error
	FindAll() ([]*Customer, error)
	Delete(id uint) error
}
