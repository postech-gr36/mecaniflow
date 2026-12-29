package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/postech-gr36/mecaniflow/internal/supplies/domain"
)

type repoMock struct {
	supplies  map[uint]*domain.Supply
	err       error
}

func (m *repoMock) Save(c *domain.Supply) error {
	if m.err != nil {
		return m.err
	}
	c.ID = uint(len(m.supplies) + 1)
	m.supplies[c.ID] = c
	return nil
}

func (m *repoMock) FindByID(id uint) (*domain.Supply, error) {
	if m.err != nil {
		return nil, m.err
	}
	c, ok := m.supplies[id]
	if !ok {
		return nil, domain.ErrSupplyNotFound
	}
	return c, nil
}

func (m *repoMock) Update(c *domain.Supply) error {
	if m.err != nil {
		return m.err
	}
	m.supplies[c.ID] = c
	return nil
}

func (m *repoMock) FindAll() ([]*domain.Supply, error) {
	if m.err != nil {
		return nil, m.err
	}
	var list []*domain.Supply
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

const body = `{"name":"<supply name>","description":"<supply description>","price":19.99,"quantity_in_stock":40,"min_quantity":10}`

func setup(repoErr error) *http.ServeMux {
	repo := &repoMock{
		supplies: map[uint]*domain.Supply{
			1: {ID: 1, Name: "<supply 1>", Description: "<supply 1 description>"},
			2: {ID: 2, Name: "<supply 2>", Description: "<supply 2 description>"},
		},
		err: repoErr,
	}
	mux := http.NewServeMux()
	NewSupplyHandler(domain.NewSupplyService(repo)).RegisterRoutes(mux)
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
		{"create", http.MethodPost, "/supplies", body, nil, http.StatusCreated},
		{"create invalid body", http.MethodPost, "/supplies", "{", nil, http.StatusBadRequest},
		{"create db error", http.MethodPost, "/supplies", body, dbErr, http.StatusInternalServerError},

		{"get all", http.MethodGet, "/supplies", "", nil, http.StatusOK},
		{"get all db error", http.MethodGet, "/supplies", "", dbErr, http.StatusInternalServerError},

		{"get by id", http.MethodGet, "/supplies/1", "", nil, http.StatusOK},
		{"get by id not found", http.MethodGet, "/supplies/99", "", nil, http.StatusNotFound},
		{"get by id db error", http.MethodGet, "/supplies/1", "", dbErr, http.StatusInternalServerError},
		{"get by id invalid", http.MethodGet, "/supplies/abc", "", nil, http.StatusBadRequest},

		{"update", http.MethodPut, "/supplies/1", body, nil, http.StatusOK},
		{"update invalid id", http.MethodPut, "/supplies/abc", body, nil, http.StatusBadRequest},
		{"update invalid body", http.MethodPut, "/supplies/1", "{", nil, http.StatusBadRequest},
		{"update db error", http.MethodPut, "/supplies/1", body, dbErr, http.StatusInternalServerError},
		{"update not found", http.MethodPut, "/supplies/99", body, nil, http.StatusNotFound},

		{"delete", http.MethodDelete, "/supplies/1", "", nil, http.StatusNoContent},
		{"delete invalid id", http.MethodDelete, "/supplies/abc", "", nil, http.StatusBadRequest},
		{"delete db error", http.MethodDelete, "/supplies/1", "", dbErr, http.StatusInternalServerError},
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

func TestCreateSupplyResponse(t *testing.T) {
	rec := request(setup(nil), http.MethodPost, "/supplies", body)

	var resp SupplyResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}

	expected := SupplyResponse{ID: 3, Name: "<supply name>", Description: "<supply description>", Price: 19.99, QuantityInStock: 40, MinQuantity: 10 }
	if resp != expected {
		t.Errorf("expected %+v, got %+v", expected, resp)
	}
}

func TestGetSupplyByIDResponse(t *testing.T) {
	rec := request(setup(nil), http.MethodGet, "/supplies/1", "")

	var resp SupplyResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.ID != 1 || resp.Name != "<supply 1>" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestDeleteSupplyRemoves(t *testing.T) {
	mux := setup(nil)
	request(mux, http.MethodDelete, "/supplies/1", "")

	rec := request(mux, http.MethodGet, "/supplies/1", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 after delete, got %d", rec.Code)
	}
}
