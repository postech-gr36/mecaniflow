package domain

import (
	"errors"
	"testing"
)

type repoMock struct {
	services map[uint]*Service
	err      error
}

func newRepoMock() *repoMock {
	return &repoMock{services: map[uint]*Service{}}
}

func (m *repoMock) Save(c *Service) error {
	if m.err != nil {
		return m.err
	}
	c.ID = uint(len(m.services) + 1)
	m.services[c.ID] = c
	return nil
}

func (m *repoMock) FindByID(id uint) (*Service, error) {
	if m.err != nil {
		return nil, m.err
	}
	c, ok := m.services[id]
	if !ok {
		return nil, ErrServiceNotFound
	}
	return c, nil
}

func (m *repoMock) Update(c *Service) error {
	if m.err != nil {
		return m.err
	}
	m.services[c.ID] = c
	return nil
}

func (m *repoMock) FindAll() ([]*Service, error) {
	if m.err != nil {
		return nil, m.err
	}
	var list []*Service
	for _, c := range m.services {
		list = append(list, c)
	}
	return list, nil
}

func (m *repoMock) Delete(id uint) error {
	if m.err != nil {
		return m.err
	}
	delete(m.services, id)
	return nil
}

func TestServiceSrv(t *testing.T) {
	srv := NewServiceSrv(newRepoMock())

	service := &Service{Name: "Test Service", Description: "Test Service Description", BasePrice: 70.00}
	if err := srv.CreateService(service); err != nil {
		t.Fatal(err)
	}
	if service.ID != 1 {
		t.Errorf("expected id 1, got %d", service.ID)
	}

	found, err := srv.GetServiceByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if found.Name != "Test Service" {
		t.Errorf("expected Test Service, got %s", found.Name)
	}

	service.Name = "Test Service 2"
	if err := srv.UpdateService(service); err != nil {
		t.Fatal(err)
	}

	services, err := srv.GetAllServices()
	if err != nil {
		t.Fatal(err)
	}
	if len(services) != 1 || services[0].Name != "Test Service 2" {
		t.Errorf("unexpected services: %+v", services)
	}

	if err := srv.DeleteService(1); err != nil {
		t.Fatal(err)
	}
	if _, err := srv.GetServiceByID(1); err == nil {
		t.Error("expected error after delete")
	}
}

func TestServiceSrvErrors(t *testing.T) {
	repo := newRepoMock()
	repo.err = errors.New("db error")
	srv := NewServiceSrv(repo)

	if err := srv.CreateService(&Service{}); err == nil {
		t.Error("CreateService should fail")
	}
	if _, err := srv.GetAllServices(); err == nil {
		t.Error("GetAllServices should fail")
	}
	if _, err := srv.GetServiceByID(1); err == nil {
		t.Error("GetServiceByID should fail")
	}
	if err := srv.UpdateService(&Service{ID: 1}); err == nil {
		t.Error("UpdateService should fail")
	}
	if err := srv.DeleteService(1); err == nil {
		t.Error("DeleteService should fail")
	}
}

func TestUpdateServiceValidation(t *testing.T) {
	srv := NewServiceSrv(newRepoMock())
	testService := &Service{Name: "Test Service", Description: "Test Service Description", BasePrice: 12}
	if err := srv.CreateService(testService); err != nil {
		t.Fatal(err)
	}

	if err := srv.UpdateService(&Service{ID: testService.ID, BasePrice: 35}); err != nil {
		t.Errorf("updating should work, got %v", err)
	}
	if err := srv.UpdateService(&Service{ID: 99, BasePrice: 2500}); !errors.Is(err, ErrServiceNotFound) {
		t.Errorf("expected ErrServiceNotFound, got %v", err)
	}
}

func TestCreateServiceRepoError(t *testing.T) {
	repo := newRepoMock()
	repo.err = errors.New("db error")
	srv := NewServiceSrv(repo)

	if err := srv.CreateService(&Service{Description: "12345678909"}); !errors.Is(err, repo.err) {
		t.Errorf("expected db error, got %v", err)
	}
}
