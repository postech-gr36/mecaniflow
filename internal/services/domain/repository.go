package domain

type ServiceRepository interface {
	Save(service *Service) error
	FindByID(id uint) (*Service, error)
	Update(service *Service) error
	FindAll() ([]*Service, error)
	Delete(id uint) error
}
