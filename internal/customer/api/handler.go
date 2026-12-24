package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/postech-gr36/mecaniflow/internal/customer/domain"
)

type CustomerRequest struct {
	Name        string `json:"name"`
	Document    string `json:"document"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
}

type CustomerResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Document    string `json:"document"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
}

type CustomerHandler struct {
	service *domain.CustomerService
}

func NewCustomerHandler(service *domain.CustomerService) *CustomerHandler {
	return &CustomerHandler{service: service}
}

func (h *CustomerHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /customers", h.CreateCustomer)
	mux.HandleFunc("GET /customers", h.GetAllCustomers)
	mux.HandleFunc("GET /customers/{id}", h.GetCustomerByID)
	mux.HandleFunc("GET /customers/document/{document}", h.GetCustomerByDocument)
	mux.HandleFunc("PUT /customers/{id}", h.UpdateCustomer)
	mux.HandleFunc("DELETE /customers/{id}", h.DeleteCustomer)
}

func (h *CustomerHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var req CustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	customer := toDomainCustomer(&req)
	if err := h.service.CreateCustomer(customer); err != nil {
		writeError(w, err)
		return
	}

	resp := toCustomerResponse(customer)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CustomerHandler) GetAllCustomers(w http.ResponseWriter, r *http.Request) {
	customers, err := h.service.GetAllCustomers()
	if err != nil {
		http.Error(w, "Failed to retrieve customers", http.StatusInternalServerError)
		return
	}

	var resp []CustomerResponse
	for _, customer := range customers {
		resp = append(resp, *toCustomerResponse(customer))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CustomerHandler) GetCustomerByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/customers/"):]
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return
	}

	customer, err := h.service.GetCustomerByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	resp := toCustomerResponse(customer)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CustomerHandler) GetCustomerByDocument(w http.ResponseWriter, r *http.Request) {
	document := r.PathValue("document")

	customer, err := h.service.GetCustomerByDocument(document)
	if err != nil {
		writeError(w, err)
		return
	}

	resp := toCustomerResponse(customer)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CustomerHandler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/customers/"):]
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return
	}

	var req CustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	customer := toDomainCustomer(&req)
	customer.ID = id

	if err := h.service.UpdateCustomer(customer); err != nil {
		writeError(w, err)
		return
	}

	resp := toCustomerResponse(customer)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CustomerHandler) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/customers/"):]
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteCustomer(id); err != nil {
		http.Error(w, "Failed to delete customer", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func toDomainCustomer(req *CustomerRequest) *domain.Customer {
	return &domain.Customer{
		Name:        req.Name,
		Document:    req.Document,
		PhoneNumber: req.PhoneNumber,
		Email:       req.Email,
	}
}

func toCustomerResponse(customer *domain.Customer) *CustomerResponse {
	return &CustomerResponse{
		ID:          customer.ID,
		Name:        customer.Name,
		Document:    customer.Document,
		PhoneNumber: customer.PhoneNumber,
		Email:       customer.Email,
	}
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidDocument):
		http.Error(w, "Invalid CPF or CNPJ", http.StatusBadRequest)
	case errors.Is(err, domain.ErrDocumentInUse):
		http.Error(w, "Document already registered", http.StatusConflict)
	case errors.Is(err, domain.ErrCustomerNotFound):
		http.Error(w, "Customer not found", http.StatusNotFound)
	default:
		slog.Error("customer request failed", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
