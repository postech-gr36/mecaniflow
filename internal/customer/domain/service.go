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
