package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/postech-gr36/mecaniflow/internal/services/domain"
)

type repoMock struct {
	services map[uint]*domain.Service
	err      error
}

func (m *repoMock) Save(c *domain.Service) error {
	if m.err != nil {
		return m.err
	}
	c.ID = uint(len(m.services) + 1)
	m.services[c.ID] = c
	return nil
}

func (m *repoMock) FindByID(id uint) (*domain.Service, error) {
	if m.err != nil {
		return nil, m.err
	}
	c, ok := m.services[id]
	if !ok {
		return nil, domain.ErrServiceNotFound
	}
	return c, nil
}

func (m *repoMock) Update(c *domain.Service) error {
	if m.err != nil {
		return m.err
	}
	m.services[c.ID] = c
	return nil
}

func (m *repoMock) FindAll() ([]*domain.Service, error) {
	if m.err != nil {
		return nil, m.err
	}
	var list []*domain.Service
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

const body = `{"name":"Troca de Oleo","Description":"Troca o oleo uai","basePrice":70.00}`

func setup(repoErr error) *http.ServeMux {
	repo := &repoMock{
		services: map[uint]*domain.Service{
			1: {ID: 1, Name: "Troca de Oleo", Description: "Troca o oleo uai", BasePrice: 50.00},
			2: {ID: 2, Name: "Troca de Pneu", Description: "Troca o pneu uai", BasePrice: 25.50},
		},
		err: repoErr,
	}
	mux := http.NewServeMux()
	NewServiceHandler(domain.NewServiceSrv(repo)).RegisterRoutes(mux)
	return mux
}

func request(mux *http.ServeMux, method, url, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, url, strings.NewReader(body)))
	return rec
}

func TestHandlerStatusCodes(t *testing.T) {
	dbErr := errors.New("db error")

	tests := []struct {
		name   string
		method string
		url    string
		body   string
		err    error
		status int
	}{
		{"create", http.MethodPost, "/services", body, nil, http.StatusCreated},
		{"create invalid body", http.MethodPost, "/services", "{", nil, http.StatusBadRequest},
		{"create db error", http.MethodPost, "/services", body, dbErr, http.StatusInternalServerError},

		{"get all", http.MethodGet, "/services", "", nil, http.StatusOK},
		{"get all db error", http.MethodGet, "/services", "", dbErr, http.StatusInternalServerError},

		{"get by id", http.MethodGet, "/services/1", "", nil, http.StatusOK},
		{"get by id not found", http.MethodGet, "/services/99", "", nil, http.StatusNotFound},
		{"get by id db error", http.MethodGet, "/services/1", "", dbErr, http.StatusInternalServerError},
		{"get by id invalid", http.MethodGet, "/services/abc", "", nil, http.StatusBadRequest},

		{"update", http.MethodPut, "/services/1", body, nil, http.StatusOK},
		{"update invalid id", http.MethodPut, "/services/abc", body, nil, http.StatusBadRequest},
		{"update invalid body", http.MethodPut, "/services/1", "{", nil, http.StatusBadRequest},
		{"update db error", http.MethodPut, "/services/1", body, dbErr, http.StatusInternalServerError},
		{"update not found", http.MethodPut, "/services/99", body, nil, http.StatusNotFound},

		{"delete", http.MethodDelete, "/services/1", "", nil, http.StatusNoContent},
		{"delete invalid id", http.MethodDelete, "/services/abc", "", nil, http.StatusBadRequest},
		{"delete db error", http.MethodDelete, "/services/1", "", dbErr, http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(setup(tt.err), tt.method, tt.url, tt.body)
			if rec.Code != tt.status {
				t.Errorf("expected %d, got %d", tt.status, rec.Code)
			}
		})
	}
}

func TestCreateServiceResponse(t *testing.T) {
	rec := request(setup(nil), http.MethodPost, "/services", body)

	var resp ServiceResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}

	expected := ServiceResponse{ID: 3, Name: "Troca de Oleo", Description: "Troca o oleo uai", BasePrice: 70.00}
	if resp != expected {
		t.Errorf("expected %+v, got %+v", expected, resp)
	}
}

func TestGetServiceByIDResponse(t *testing.T) {
	rec := request(setup(nil), http.MethodGet, "/services/1", "")

	var resp ServiceResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.ID != 1 || resp.Name != "Troca de Oleo" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

//func TestGetAllServicesResponse(t *testing.T) {
//	rec := request(setup(nil), http.MethodGet, "/services/", "")
//
//	var resp []ServiceResponse
//	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
//		t.Fatal(err)
//	}
//
//	if len(resp) < 1 {
//		t.Errorf("unexpected response: %+v", resp)
//	}
//}
//
//func TestUpdateServicesResponse(t *testing.T) {
//	rec := request(setup(nil), http.MethodPut, "/services/", body)
//
//	var resp ServiceResponse
//	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
//		t.Fatal(err)
//	}
//
//	if resp.BasePrice != 70.00 {
//		t.Errorf("unexpected response: %+v", resp)
//	}
//}

func TestDeleteServiceRemoves(t *testing.T) {
	mux := setup(nil)
	request(mux, http.MethodDelete, "/services/1", "")

	rec := request(mux, http.MethodGet, "/services/1", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 after delete, got %d", rec.Code)
	}
}
