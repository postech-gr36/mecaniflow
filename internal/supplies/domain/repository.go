package domain

type SupplyRepository interface {
	Save(supply *Supply) error
	FindByID(id uint) (*Supply, error)
	Update(supply *Supply) error
	FindAll() ([]*Supply, error)
	Delete(id uint) error
}
