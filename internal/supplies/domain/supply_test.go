package domain

import "testing"

func TestNewSupply(t *testing.T) {
	id := uint(1)
	name := "<supply name>"
	description := "<supply description>"
	price := 49.99
	quantityInStock := 40
	minQuantity := 10

	supply := NewSupply(id, name, description, price, quantityInStock, minQuantity)

	if supply.ID != id {
		t.Errorf("Expected ID: %d, got: %d", id, supply.ID)
	}
	if supply.Name != name {
		t.Errorf("Expected Name: %s, got: %s", name, supply.Name)
	}
	if supply.Description != description {
		t.Errorf("Expected Description: %s, got: %s", description, supply.Description)
	}
	if supply.Price != price {
		t.Errorf("Expected PhonePrice: %f, got: %f", price, supply.Price)
	}
	if supply.QuantityInStock != quantityInStock {
		t.Errorf("Expected QuantityInStock: %d, got: %d", quantityInStock, supply.QuantityInStock)
	}
	if supply.MinQuantity != minQuantity {
		t.Errorf("Expected MinQuantity: %d, got: %d", minQuantity, supply.MinQuantity)
	}
}
