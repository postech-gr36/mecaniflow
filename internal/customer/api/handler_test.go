package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/postech-gr36/mecaniflow/internal/customer/domain"
)

type repoMock struct {
	customers map[uint]*domain.Customer
	err       error
}

func (m *repoMock) Save(c *domain.Customer) error {
	if m.err != nil {
		return m.err
	}
	c.ID = uint(len(m.customers) + 1)
	m.customers[c.ID] = c
	return nil
}

func (m *repoMock) FindByID(id uint) (*domain.Customer, error) {
	if m.err != nil {
		return nil, m.err
	}
	c, ok := m.customers[id]
	if !ok {
		return nil, domain.ErrCustomerNotFound
	}
	return c, nil
}

func (m *repoMock) FindByDocument(document string) (*domain.Customer, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, c := range m.customers {
		if c.Document == document {
			return c, nil
		}
	}
	return nil, domain.ErrCustomerNotFound
}

func (m *repoMock) Update(c *domain.Customer) error {
	if m.err != nil {
		return m.err
	}
	m.customers[c.ID] = c
	return nil
}

func (m *repoMock) FindAll() ([]*domain.Customer, error) {
	if m.err != nil {
		return nil, m.err
	}
	var list []*domain.Customer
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

const body = `{"name":"João","document":"12345678909","phone_number":"11999999999","email":"joao@email.com"}`

func setup(repoErr error) *http.ServeMux {
	repo := &repoMock{
		customers: map[uint]*domain.Customer{
			1: {ID: 1, Name: "Maria", Document: "98765432100"},
			2: {ID: 2, Name: "Oficina", Document: "11222333000181"},
		},
		err: repoErr,
	}
	mux := http.NewServeMux()
	NewCustomerHandler(domain.NewCustomerService(repo)).RegisterRoutes(mux)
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
		{"create", http.MethodPost, "/customers", body, nil, http.StatusCreated},
		{"create invalid body", http.MethodPost, "/customers", "{", nil, http.StatusBadRequest},
		{"create db error", http.MethodPost, "/customers", body, dbErr, http.StatusInternalServerError},
		{"create invalid document", http.MethodPost, "/customers", `{"name":"João","document":"12345678900"}`, nil, http.StatusBadRequest},
		{"create document in use", http.MethodPost, "/customers", `{"name":"João","document":"987.654.321-00"}`, nil, http.StatusConflict},

		{"get all", http.MethodGet, "/customers", "", nil, http.StatusOK},
		{"get all db error", http.MethodGet, "/customers", "", dbErr, http.StatusInternalServerError},

		{"get by id", http.MethodGet, "/customers/1", "", nil, http.StatusOK},
		{"get by id not found", http.MethodGet, "/customers/99", "", nil, http.StatusNotFound},
		{"get by id db error", http.MethodGet, "/customers/1", "", dbErr, http.StatusInternalServerError},
		{"get by id invalid", http.MethodGet, "/customers/abc", "", nil, http.StatusBadRequest},

		{"get by document", http.MethodGet, "/customers/document/98765432100", "", nil, http.StatusOK},
		{"get by document not found", http.MethodGet, "/customers/document/11111111111", "", nil, http.StatusNotFound},
		{"get by document masked", http.MethodGet, "/customers/document/987.654.321-00", "", nil, http.StatusOK},
		{"get by document db error", http.MethodGet, "/customers/document/98765432100", "", dbErr, http.StatusInternalServerError},
		{"get by document empty", http.MethodGet, "/customers/document/", "", nil, http.StatusNotFound},

		{"update", http.MethodPut, "/customers/1", body, nil, http.StatusOK},
		{"update invalid id", http.MethodPut, "/customers/abc", body, nil, http.StatusBadRequest},
		{"update invalid body", http.MethodPut, "/customers/1", "{", nil, http.StatusBadRequest},
		{"update db error", http.MethodPut, "/customers/1", body, dbErr, http.StatusInternalServerError},
		{"update not found", http.MethodPut, "/customers/99", body, nil, http.StatusNotFound},
		{"update invalid document", http.MethodPut, "/customers/1", `{"name":"Maria","document":"11111111111"}`, nil, http.StatusBadRequest},
		{"update document in use", http.MethodPut, "/customers/1", `{"name":"Maria","document":"11222333000181"}`, nil, http.StatusConflict},

		{"delete", http.MethodDelete, "/customers/1", "", nil, http.StatusNoContent},
		{"delete invalid id", http.MethodDelete, "/customers/abc", "", nil, http.StatusBadRequest},
		{"delete db error", http.MethodDelete, "/customers/1", "", dbErr, http.StatusInternalServerError},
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

func TestCreateCustomerResponse(t *testing.T) {
	rec := request(setup(nil), http.MethodPost, "/customers", body)

	var resp CustomerResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}

	expected := CustomerResponse{ID: 3, Name: "João", Document: "12345678909", PhoneNumber: "11999999999", Email: "joao@email.com"}
	if resp != expected {
		t.Errorf("expected %+v, got %+v", expected, resp)
	}
}

func TestGetCustomerByIDResponse(t *testing.T) {
	rec := request(setup(nil), http.MethodGet, "/customers/1", "")

	var resp CustomerResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.ID != 1 || resp.Name != "Maria" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestDeleteCustomerRemoves(t *testing.T) {
	mux := setup(nil)
	request(mux, http.MethodDelete, "/customers/1", "")

	rec := request(mux, http.MethodGet, "/customers/1", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 after delete, got %d", rec.Code)
	}
}

func TestGetCustomerByDocumentResponse(t *testing.T) {
	rec := request(setup(nil), http.MethodGet, "/customers/document/98765432100", "")

	var resp CustomerResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.ID != 1 || resp.Name != "Maria" || resp.Document != "98765432100" {
		t.Errorf("unexpected response: %+v", resp)
	}
}
