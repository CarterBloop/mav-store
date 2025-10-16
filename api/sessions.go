package api

import (
	"encoding/json"
	"net/http"

	"mavstore/internal/analytics"
	"mavstore/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type SessionHandler struct {
	DB *storage.DB
}

// GET /vehicles/{id}/sessions
func (h *SessionHandler) GetSessionsForVehicle(w http.ResponseWriter, r *http.Request) {
	vehicleIDStr := chi.URLParam(r, "id")
	vehicleID, err := uuid.Parse(vehicleIDStr)
	if err != nil {
		http.Error(w, "invalid vehicle id", http.StatusBadRequest)
		return
	}

	// get sessions for vehicle
	sessions, err := h.DB.GetSessionsForVehicle(vehicleID)
	if err != nil {
		http.Error(w, "failed to fetch sessions: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

// GET /sessions/{id}
func (h *SessionHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid session id", http.StatusBadRequest)
		return
	}

	// get session
	session, err := h.DB.GetSession(id)
	if err != nil {
		http.Error(w, "session not found: "+err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session)
}

// POST /vehicles/{id}/sessions
func (h *SessionHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	vehicleIDStr := chi.URLParam(r, "id")
	vehicleID, err := uuid.Parse(vehicleIDStr)
	if err != nil {
		http.Error(w, "invalid vehicle id", http.StatusBadRequest)
		return
	}

	var req struct {
		Source string `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// get vehicle
	vehicle, err := h.DB.GetVehicle(vehicleID)
	if err != nil {
		http.Error(w, "vehicle not found", http.StatusNotFound)
		return
	}

	// insert session
	id, err := h.DB.InsertSession(vehicle.ID, 1, req.Source)
	if err != nil {
		http.Error(w, "failed to insert session: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := map[string]string{"id": id.String()}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// PUT /sessions/{id}
func (h *SessionHandler) UpdateSession(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid session id", http.StatusBadRequest)
		return
	}

	var req struct {
		PrimarySysID int    `json:"primary_sysid"`
		Source       string `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.DB.UpdateSession(id, req.PrimarySysID, req.Source); err != nil {
		http.Error(w, "failed to update session: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DELETE /sessions/{id}
func (h *SessionHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid session id", http.StatusBadRequest)
		return
	}

	// delete session
	err = h.DB.DeleteSession(id)
	if err != nil {
		http.Error(w, "failed to delete session: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GET /sessions/{id}/metrics
func (h *SessionHandler) GetSessionMetrics(w http.ResponseWriter, r *http.Request) {
	sessionIDStr := chi.URLParam(r, "id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		http.Error(w, "invalid session id", http.StatusBadRequest)
		return
	}

	// get gps data
	points, err := h.DB.GetGlobalPositionData(sessionID)
	if err != nil {
		http.Error(w, "failed to fetch telemetry: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if len(points) == 0 {
		http.Error(w, "no GPS data found for this session", http.StatusNotFound)
		return
	}

	// get metrics
	resp, err := analytics.GetFlightMetrics(points)
	if err != nil {
		http.Error(w, "failed to compute metrics: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// set session id
	resp.SessionID = sessionID

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
