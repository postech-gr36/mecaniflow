package domain

type SupplySrv struct {
	repo SupplyRepository
}

func NewSupplySrv(repo SupplyRepository) *SupplySrv {
	return &SupplySrv{repo: repo}
}

func (s *SupplySrv) CreateSupply(supply *Supply) error {
	return s.repo.Save(supply)
}

func (s *SupplySrv) GetAllSupplies() ([]*Supply, error) {
	supplies, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}
	return supplies, nil
}

func (s *SupplySrv) GetSupplyByID(id uint) (*Supply, error) {
	supply, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return supply, nil
}

func (s *SupplySrv) UpdateSupply(supply *Supply) error {
	if _, err := s.repo.FindByID(supply.ID); err != nil {
		return err
	}
	return s.repo.Update(supply)
}

func (s *SupplySrv) DeleteSupply(id uint) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	return nil
}
