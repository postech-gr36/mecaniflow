package domain_test

import (
	"testing"

	"github.com/postech-gr36/mecaniflow/internal/customer/domain"
)

func TestNewCustomer(t *testing.T) {
	name := "John Doe"
	document := "12345678901"
	phoneNumber := "123-456-7890"
	email := "john.doe@example.com"

	customer := domain.NewCustomer(name, document, phoneNumber, email)

	if customer.Name != name {
		t.Errorf("Expected Name: %s, got: %s", name, customer.Name)
	}
	if customer.Document != document {
		t.Errorf("Expected Document: %s, got: %s", document, customer.Document)
	}
	if customer.PhoneNumber != phoneNumber {
		t.Errorf("Expected PhoneNumber: %s, got: %s", phoneNumber, customer.PhoneNumber)
	}
	if customer.Email != email {
		t.Errorf("Expected Email: %s, got: %s", email, customer.Email)
	}
}
