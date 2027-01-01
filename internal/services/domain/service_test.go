package domain

import "testing"

func TestNewService(t *testing.T) {
	id := uint(1)
	name := "Test Service"
	description := "Test Description"
	basePrice := 70.00

	service := NewService(id, name, description, basePrice)

	if service.ID != id {
		t.Errorf("Expected ID: %d, got: %d", id, service.ID)
	}

	if service.Name != name {
		t.Errorf("Expected name: %s, got: %s", name, service.Name)
	}

	if service.Description != description {
		t.Errorf("Expected description: %s, got: %s", description, service.Description)
	}

	if service.BasePrice != basePrice {
		t.Errorf("Expected base price: %f, got: %f", basePrice, service.BasePrice)
	}
}
