package domain

import (
	"errors"
	"testing"
)

type repoMock struct {
	customers map[uint]*Customer
	err       error
}

func newRepoMock() *repoMock {
	return &repoMock{customers: map[uint]*Customer{}}
}

func (m *repoMock) Save(c *Customer) error {
	if m.err != nil {
		return m.err
	}
	c.ID = uint(len(m.customers) + 1)
	m.customers[c.ID] = c
	return nil
}

func (m *repoMock) FindByID(id uint) (*Customer, error) {
	if m.err != nil {
		return nil, m.err
	}
	c, ok := m.customers[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return c, nil
}

func (m *repoMock) FindByDocument(document string) (*Customer, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, c := range m.customers {
		if c.Document == document {
			return c, nil
		}
	}
	return nil, errors.New("not found")
}

func (m *repoMock) Update(c *Customer) error {
	if m.err != nil {
		return m.err
	}
	m.customers[c.ID] = c
	return nil
}

func (m *repoMock) FindAll() ([]*Customer, error) {
	if m.err != nil {
		return nil, m.err
	}
	var list []*Customer
	for _, c := range m.customers {
		list = append(list, c)
	}
	return list, nil
}

func (m *repoMock) Delete(id uint) error {
	if m.err != nil {
		return m.err
	}
	delete(m.customers, id)
	return nil
}

func TestCustomerService(t *testing.T) {
	service := NewCustomerService(newRepoMock())

	customer := &Customer{Name: "João", Document: "12345678909"}
	if err := service.CreateCustomer(customer); err != nil {
		t.Fatal(err)
	}
	if customer.ID != 1 {
		t.Errorf("expected id 1, got %d", customer.ID)
	}

	found, err := service.GetCustomerByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if found.Name != "João" {
		t.Errorf("expected João, got %s", found.Name)
	}

	found, err = service.GetCustomerByDocument("12345678909")
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != 1 {
		t.Errorf("expected id 1, got %d", found.ID)
	}

	if _, err := service.GetCustomerByDocument("00000000000"); err == nil {
		t.Error("expected error for unknown document")
	}

	customer.Name = "João Silva"
	if err := service.UpdateCustomer(customer); err != nil {
		t.Fatal(err)
	}

	customers, err := service.GetAllCustomers()
	if err != nil {
		t.Fatal(err)
	}
	if len(customers) != 1 || customers[0].Name != "João Silva" {
		t.Errorf("unexpected customers: %+v", customers)
	}

	if err := service.DeleteCustomer(1); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetCustomerByID(1); err == nil {
		t.Error("expected error after delete")
	}
}

func TestCustomerServiceErrors(t *testing.T) {
	repo := newRepoMock()
	repo.err = errors.New("db error")
	service := NewCustomerService(repo)

	if err := service.CreateCustomer(&Customer{}); err == nil {
		t.Error("CreateCustomer should fail")
	}
	if _, err := service.GetAllCustomers(); err == nil {
		t.Error("GetAllCustomers should fail")
	}
	if _, err := service.GetCustomerByID(1); err == nil {
		t.Error("GetCustomerByID should fail")
	}
	if _, err := service.GetCustomerByDocument("12345678909"); err == nil {
		t.Error("GetCustomerByDocument should fail")
	}
	if err := service.UpdateCustomer(&Customer{ID: 1}); err == nil {
		t.Error("UpdateCustomer should fail")
	}
	if err := service.DeleteCustomer(1); err == nil {
		t.Error("DeleteCustomer should fail")
	}
}
