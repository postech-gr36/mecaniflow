package domain

type ServiceSrv struct {
	repo ServiceRepository
}

func NewServiceSrv(repo ServiceRepository) *ServiceSrv {
	return &ServiceSrv{repo: repo}
}

func (s *ServiceSrv) CreateService(service *Service) error {
	return s.repo.Save(service)
}

func (s *ServiceSrv) GetAllServices() ([]*Service, error) {
	services, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}
	return services, nil
}

func (s *ServiceSrv) GetServiceByID(id uint) (*Service, error) {
	service, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return service, nil
}

func (s *ServiceSrv) UpdateService(service *Service) error {
	if _, err := s.repo.FindByID(service.ID); err != nil {
		return err
	}
	return s.repo.Update(service)
}

func (s *ServiceSrv) DeleteService(id uint) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	return nil
}
