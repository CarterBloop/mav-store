// Package api
package api

import (
	"encoding/json"
	"net/http"

	"mavstore/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type VehicleHandler struct {
	DB *storage.DB
}

// GET /vehicles
func (h *VehicleHandler) ListVehicles(w http.ResponseWriter, r *http.Request) {
	vehicles, err := h.DB.GetAllVehicles()
	if err != nil {
		http.Error(w, "failed to fetch vehicles: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vehicles)
}

// GET /vehicles/{id}
func (h *VehicleHandler) GetVehicle(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid vehicle id", http.StatusBadRequest)
		return
	}

	// get vehicle
	vehicle, err := h.DB.GetVehicle(id)
	if err != nil {
		http.Error(w, "vehicle not found: "+err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vehicle)
}

// POST /vehicles
func (h *VehicleHandler) CreateVehicle(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Model    string `json:"model"`
		Firmware string `json:"firmware"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// insert vehicle
	id, err := h.DB.InsertVehicle(req.Name, req.Model, req.Firmware)
	if err != nil {
		http.Error(w, "failed to insert vehicle: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := map[string]string{"id": id.String()}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// PUT /vehicles/{id}
func (h *VehicleHandler) UpdateVehicle(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid vehicle id", http.StatusBadRequest)
		return
	}

	var req struct {
		Name     string `json:"name"`
		Model    string `json:"model"`
		Firmware string `json:"firmware"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// update vehicle
	if req.Name == "" && req.Model == "" && req.Firmware == "" {
		http.Error(w, "no fields to update", http.StatusBadRequest)
		return
	}

	if err := h.DB.UpdateVehicle(id, req.Name, req.Model, req.Firmware); err != nil {
		http.Error(w, "failed to update vehicle: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DELETE /vehicles/{id}
func (h *VehicleHandler) DeleteVehicle(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid vehicle id", http.StatusBadRequest)
		return
	}

	// delete vehicle
	if err = h.DB.DeleteVehicle(id); err != nil {
		http.Error(w, "failed to delete vehicle: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
