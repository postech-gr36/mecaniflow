package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/postech-gr36/mecaniflow/internal/services/domain"
)

type ServiceRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	BasePrice   float64 `json:"basePrice"`
}

type ServiceResponse struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	BasePrice   float64 `json:"basePrice"`
}

type ServiceHandler struct {
	srv *domain.ServiceSrv
}

func NewServiceHandler(service *domain.ServiceSrv) *ServiceHandler {
	return &ServiceHandler{srv: service}
}

func (h *ServiceHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /services", h.CreateService)
	mux.HandleFunc("GET /services", h.GetAllServices)
	mux.HandleFunc("GET /services/{id}", h.GetServiceByID)
	mux.HandleFunc("PUT /services/{id}", h.UpdateService)
	mux.HandleFunc("DELETE /services/{id}", h.DeleteService)
}

func (h *ServiceHandler) CreateService(w http.ResponseWriter, r *http.Request) {
	slog.Info("ServiceHandler :: creating service")

	var req ServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("ServiceHandler :: invalid request body", slog.Any("error", err))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	slog.Debug("ServiceHandler :: CreateService input: ", slog.Any("body", req))

	service := toDomainService(&req)
	if err := h.srv.CreateService(service); err != nil {
		writeError(w, err)
		return
	}

	resp := toServiceResponse(service)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("ServiceHandler :: failed to encode response", slog.Any("error", err))
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	slog.Info("ServiceHandler :: service created, returning")

}

func (h *ServiceHandler) GetAllServices(w http.ResponseWriter, _ *http.Request) {
	slog.Info("ServiceHandler :: getting all services")

	services, err := h.srv.GetAllServices()
	if err != nil {
		slog.Error("ServiceHandler :: failed to retrieve services", slog.Any("error", err))
		http.Error(w, "Failed to retrieve services", http.StatusInternalServerError)
		return
	}

	var resp []ServiceResponse
	for _, service := range services {
		resp = append(resp, *toServiceResponse(service))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("ServiceHandler :: failed to encode response", slog.Any("error", err))
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	slog.Info("ServiceHandler :: done, returning services")
}

func (h *ServiceHandler) GetServiceByID(w http.ResponseWriter, r *http.Request) {
	slog.Info("ServiceHandler :: getting service")

	idStr := r.URL.Path[len("/services/"):]
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		slog.Error("ServiceHandler :: failed to parse service ID", slog.Any("error", err))
		http.Error(w, "Invalid service ID", http.StatusBadRequest)
		return
	}

	slog.Debug("ServiceHandler :: GetServiceByID: ", slog.Uint64("id", uint64(id)))

	service, err := h.srv.GetServiceByID(id)
	if err != nil {
		slog.Error("ServiceHandler :: failed to retrieve service", slog.Any("error", err))
		writeError(w, err)
		return
	}

	resp := toServiceResponse(service)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("ServiceHandler :: failed to encode response", slog.Any("error", err))
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	slog.Info("ServiceHandler :: done, returning service")
}

func (h *ServiceHandler) UpdateService(w http.ResponseWriter, r *http.Request) {
	slog.Info("ServiceHandler :: updating service")

	idStr := r.URL.Path[len("/services/"):]
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		slog.Error("ServiceHandler :: failed to parse service ID", slog.Any("error", err))
		http.Error(w, "Invalid service ID", http.StatusBadRequest)
		return
	}

	var req ServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("ServiceHandler :: failed to decode request body", slog.Any("error", err))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	slog.Debug("ServiceHandler :: UpdateService input: ",
		slog.Uint64("id", uint64(id)),
		slog.Any("body", req))

	service := toDomainService(&req)
	service.ID = id

	if err := h.srv.UpdateService(service); err != nil {
		slog.Error("ServiceHandler :: failed to update service", slog.Any("error", err))
		writeError(w, err)
		return
	}

	resp := toServiceResponse(service)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("ServiceHandler :: failed to encode response", slog.Any("error", err))
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	slog.Info("ServiceHandler :: done, returning updated service")
}

func (h *ServiceHandler) DeleteService(w http.ResponseWriter, r *http.Request) {
	slog.Info("ServiceHandler :: deleting service")

	idStr := r.URL.Path[len("/services/"):]
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		slog.Error("ServiceHandler :: failed to parse service ID", slog.Any("error", err))
		http.Error(w, "Invalid service ID", http.StatusBadRequest)
		return
	}

	slog.Debug("ServiceHandler :: DeleteService: ", slog.Uint64("id", uint64(id)))

	if err := h.srv.DeleteService(id); err != nil {
		slog.Error("ServiceHandler :: failed to delete service", slog.Any("error", err))
		http.Error(w, "Failed to delete service", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)

	slog.Info("ServiceHandler :: done, returning")
}

func toDomainService(req *ServiceRequest) *domain.Service {
	return &domain.Service{
		Name:        req.Name,
		Description: req.Description,
		BasePrice:   req.BasePrice,
	}
}

func toServiceResponse(service *domain.Service) *ServiceResponse {
	return &ServiceResponse{
		ID:          service.ID,
		Name:        service.Name,
		Description: service.Description,
		BasePrice:   service.BasePrice,
	}
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrServiceNotFound):
		http.Error(w, "Service not found", http.StatusNotFound)
	default:
		slog.Error("service request failed", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
