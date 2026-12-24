package domain

import "errors"

var (
	ErrCustomerNotFound = errors.New("customer not found")
	ErrInvalidDocument  = errors.New("invalid CPF or CNPJ")
	ErrDocumentInUse    = errors.New("document already registered")
)
