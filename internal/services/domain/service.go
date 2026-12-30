package domain

type Service struct {
	ID          uint
	Name        string
	Description string
	BasePrice   float64
}

func NewService(id uint, name string, description string, basePrice float64) *Service {
	return &Service{
		ID:          id,
		Name:        name,
		Description: description,
		BasePrice:   basePrice,
	}
}
