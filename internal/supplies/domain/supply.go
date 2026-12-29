package domain

type Supply struct {
	ID              uint
	Name            string
	Description     string
	Price           float64
	QuantityInStock int
	MinQuantity     int
}

func NewSupply(ID uint, name, description string, price float64, quantityInStock, minQuantity int) *Supply {
	return &Supply{
		ID:              ID,
		Name:            name,
		Description:     description,
		Price:           price,
		QuantityInStock: quantityInStock,
		MinQuantity:     minQuantity,
	}
}
