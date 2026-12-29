package domain

import (
	"errors"
	"testing"
)

type repoMock struct {
	supplies  map[uint]*Supply
	err       error
}

func newRepoMock() *repoMock {
	return &repoMock{supplies: map[uint]*Supply{}}
}

func (m *repoMock) Save(c *Supply) error {
	if m.err != nil {
		return m.err
	}
	c.ID = uint(len(m.supplies) + 1)
	m.supplies[c.ID] = c
	return nil
}

func (m *repoMock) FindByID(id uint) (*Supply, error) {
	if m.err != nil {
		return nil, m.err
	}
	c, ok := m.supplies[id]
	if !ok {
		return nil, ErrSupplyNotFound
	}
	return c, nil
}

func (m *repoMock) Update(c *Supply) error {
	if m.err != nil {
		return m.err
	}
	m.supplies[c.ID] = c
	return nil
}

func (m *repoMock) FindAll() ([]*Supply, error) {
	if m.err != nil {
		return nil, m.err
	}
	var list []*Supply
	for _, c := range m.supplies {
		list = append(list, c)
	}
	return list, nil
}

func (m *repoMock) Delete(id uint) error {
	if m.err != nil {
		return m.err
	}
	delete(m.supplies, id)
	return nil
}

func TestSupplyService(t *testing.T) {
	service := NewSupplyService(newRepoMock())

	supply := &Supply{Name: "<supply name>", Description: "<supply description>"}
	if err := service.CreateSupply(supply); err != nil {
		t.Fatal(err)
	}
	if supply.ID != 1 {
		t.Errorf("expected id 1, got %d", supply.ID)
	}

	found, err := service.GetSupplyByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if found.Name != "<supply name>" {
		t.Errorf("expected João, got %s", found.Name)
	}

	supply.Name = "<another supply name>"
	if err := service.UpdateSupply(supply); err != nil {
		t.Fatal(err)
	}

	supplies, err := service.GetAllSupplies()
	if err != nil {
		t.Fatal(err)
	}
	if len(supplies) != 1 || supplies[0].Name != "<another supply name>" {
		t.Errorf("unexpected supplies: %+v", supplies)
	}

	if err := service.DeleteSupply(1); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetSupplyByID(1); err == nil {
		t.Error("expected error after delete")
	}
}

func TestSupplyServiceErrors(t *testing.T) {
	repo := newRepoMock()
	repo.err = errors.New("db error")
	service := NewSupplyService(repo)

	if err := service.CreateSupply(&Supply{}); err == nil {
		t.Error("CreateSupply should fail")
	}
	if _, err := service.GetAllSupplies(); err == nil {
		t.Error("GetAllSupplies should fail")
	}
	if _, err := service.GetSupplyByID(1); err == nil {
		t.Error("GetSupplyByID should fail")
	}
	if err := service.UpdateSupply(&Supply{ID: 1}); err == nil {
		t.Error("UpdateSupply should fail")
	}
	if err := service.DeleteSupply(1); err == nil {
		t.Error("DeleteSupply should fail")
	}
}

func TestCreateSupplyRepoError(t *testing.T) {
	repo := newRepoMock()
	repo.err = errors.New("db error")
	service := NewSupplyService(repo)

	if err := service.CreateSupply(&Supply{Name: "<supply name>"}); !errors.Is(err, repo.err) {
		t.Errorf("expected db error, got %v", err)
	}
}
