package domain

import "errors"

type CustomerService struct {
	repo CustomerRepository
}

func NewCustomerService(repo CustomerRepository) *CustomerService {
	return &CustomerService{repo: repo}
}

func (s *CustomerService) CreateCustomer(customer *Customer) error {
	if err := s.checkDocument(customer); err != nil {
		return err
	}
	return s.repo.Save(customer)
}

func (s *CustomerService) GetAllCustomers() ([]*Customer, error) {
	customers, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}
	return customers, nil
}

func (s *CustomerService) GetCustomerByID(id uint) (*Customer, error) {
	customer, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *CustomerService) GetCustomerByDocument(document string) (*Customer, error) {
	customer, err := s.repo.FindByDocument(NormalizeDocument(document))
	if err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *CustomerService) UpdateCustomer(customer *Customer) error {
	if _, err := s.repo.FindByID(customer.ID); err != nil {
		return err
	}
	if err := s.checkDocument(customer); err != nil {
		return err
	}
	return s.repo.Update(customer)
}

func (s *CustomerService) DeleteCustomer(id uint) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	return nil
}

func (s *CustomerService) checkDocument(customer *Customer) error {
	customer.Document = NormalizeDocument(customer.Document)
	if !IsValidDocument(customer.Document) {
		return ErrInvalidDocument
	}

	existing, err := s.repo.FindByDocument(customer.Document)
	if errors.Is(err, ErrCustomerNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if existing.ID != customer.ID {
		return ErrDocumentInUse
	}
	return nil
}
