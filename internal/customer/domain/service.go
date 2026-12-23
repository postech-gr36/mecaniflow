package domain

type CustomerService struct {
	repo CustomerRepository
}

func NewCustomerService(repo CustomerRepository) *CustomerService {
	return &CustomerService{repo: repo}
}

func (s *CustomerService) CreateCustomer(customer *Customer) error {
	err := s.repo.Save(customer)
	if err != nil {
		return err
	}
	return nil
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
	customer, err := s.repo.FindByDocument(document)
	if err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *CustomerService) UpdateCustomer(customer *Customer) error {
	err := s.repo.Update(customer)
	if err != nil {
		return err
	}
	return nil
}

func (s *CustomerService) DeleteCustomer(id uint) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	return nil
}
