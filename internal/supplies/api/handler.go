package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/postech-gr36/mecaniflow/internal/supplies/domain"
)

type SupplyRequest struct {
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Price           float64 `json:"price"`
	QuantityInStock int     `json:"quantity_in_stock"`
	MinQuantity     int     `json:"min_quantity"`
}

type SupplyResponse struct {
	ID              uint    `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Price           float64 `json:"price"`
	QuantityInStock int     `json:"quantity_in_stock"`
	MinQuantity     int     `json:"min_quantity"`
}

type SupplyHandler struct {
	service *domain.SupplyService
}

func NewSupplyHandler(service *domain.SupplyService) *SupplyHandler {
	return &SupplyHandler{service: service}
}

func (h *SupplyHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /supplies", h.CreateSupply)
	mux.HandleFunc("GET /supplies", h.GetAllSupplies)
	mux.HandleFunc("GET /supplies/{id}", h.GetSupplyByID)
	mux.HandleFunc("PUT /supplies/{id}", h.UpdateSupply)
	mux.HandleFunc("DELETE /supplies/{id}", h.DeleteSupply)
}

func (h *SupplyHandler) CreateSupply(w http.ResponseWriter, r *http.Request) {
	var req SupplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	supply := toDomainSupply(&req)
	if err := h.service.CreateSupply(supply); err != nil {
		writeError(w, err)
		return
	}

	resp := toSupplyResponse(supply)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *SupplyHandler) GetAllSupplies(w http.ResponseWriter, r *http.Request) {
	supplies, err := h.service.GetAllSupplies()
	if err != nil {
		http.Error(w, "Failed to retrieve supplies", http.StatusInternalServerError)
		return
	}

	var resp []SupplyResponse
	for _, supply := range supplies {
		resp = append(resp, *toSupplyResponse(supply))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *SupplyHandler) GetSupplyByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/supplies/"):]
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "Invalid supply ID", http.StatusBadRequest)
		return
	}

	supply, err := h.service.GetSupplyByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	resp := toSupplyResponse(supply)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *SupplyHandler) UpdateSupply(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/supplies/"):]
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "Invalid supply ID", http.StatusBadRequest)
		return
	}

	var req SupplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	supply := toDomainSupply(&req)
	supply.ID = id

	if err := h.service.UpdateSupply(supply); err != nil {
		writeError(w, err)
		return
	}

	resp := toSupplyResponse(supply)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *SupplyHandler) DeleteSupply(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/supplies/"):]
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "Invalid supply ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteSupply(id); err != nil {
		http.Error(w, "Failed to delete supply", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func toDomainSupply(req *SupplyRequest) *domain.Supply {
	return &domain.Supply{
		Name:            req.Name,
		Description:     req.Description,
		Price:           req.Price,
		QuantityInStock: req.QuantityInStock,
		MinQuantity:     req.MinQuantity,
	}
}

func toSupplyResponse(supply *domain.Supply) *SupplyResponse {
	return &SupplyResponse{
		ID:              supply.ID,
		Name:            supply.Name,
		Description:     supply.Description,
		Price:           supply.Price,
		QuantityInStock: supply.QuantityInStock,
		MinQuantity:     supply.MinQuantity,
	}
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrSupplyNotFound):
		http.Error(w, "Supply not found", http.StatusNotFound)
	default:
		slog.Error("supply request failed", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
