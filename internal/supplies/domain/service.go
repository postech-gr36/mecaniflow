package domain

type SupplyService struct {
	repo SupplyRepository
}

func NewSupplyService(repo SupplyRepository) *SupplyService {
	return &SupplyService{repo: repo}
}

func (s *SupplyService) CreateSupply(supply *Supply) error {
	return s.repo.Save(supply)
}

func (s *SupplyService) GetAllSupplies() ([]*Supply, error) {
	supplies, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}
	return supplies, nil
}

func (s *SupplyService) GetSupplyByID(id uint) (*Supply, error) {
	supply, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return supply, nil
}

func (s *SupplyService) UpdateSupply(supply *Supply) error {
	if _, err := s.repo.FindByID(supply.ID); err != nil {
		return err
	}
	return s.repo.Update(supply)
}

func (s *SupplyService) DeleteSupply(id uint) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	return nil
}
