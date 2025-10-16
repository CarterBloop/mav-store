package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"mavstore/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type TelemetryHandler struct {
	DB *storage.DB
}

type TelemetryResponse struct {
	ID        int64     `json:"id"`
	SessionID uuid.UUID `json:"session_id"`
	Timestamp int64     `json:"timestamp"`
	SysID     int       `json:"sysid"`
	CompID    int       `json:"compid"`
	MsgID     int       `json:"msgid"`
	Payload   any       `json:"payload"`
}

func newTelemetryResponse(t storage.Telemetry) (TelemetryResponse, error) {
	// decode msg payload
	var decoded any
	if err := json.Unmarshal(t.Payload, &decoded); err != nil {
		return TelemetryResponse{}, err
	}

	return TelemetryResponse{
		ID:        t.ID,
		SessionID: t.SessionID,
		Timestamp: t.Timestamp,
		SysID:     t.SysID,
		CompID:    t.CompID,
		MsgID:     t.MsgID,
		Payload:   decoded,
	}, nil
}

// GET /sessions/{id}/telemetry
func (h *TelemetryHandler) GetTelemetry(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	sessionID, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid session id", http.StatusBadRequest)
		return
	}

	// filters
	var (
		msgidFilter int
		startTime   int64
		endTime     int64
		limit       int
	)
	if msgidStr := r.URL.Query().Get("msgid"); msgidStr != "" {
		msgidFilter, _ = strconv.Atoi(msgidStr)
	}
	if s := r.URL.Query().Get("start"); s != "" {
		startTime, _ = strconv.ParseInt(s, 10, 64)
	}
	if e := r.URL.Query().Get("end"); e != "" {
		endTime, _ = strconv.ParseInt(e, 10, 64)
	}
	if l := r.URL.Query().Get("limit"); l != "" {
		limit, _ = strconv.Atoi(l)
		if limit <= 0 {
			limit = 1000
		}
	} else {
		limit = 1000
	}

	telemetry, err := h.DB.GetTelemetryFiltered(sessionID, msgidFilter, startTime, endTime, limit)
	if err != nil {
		http.Error(w, "failed to fetch telemetry: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := make([]TelemetryResponse, len(telemetry))
	for i, t := range telemetry {
		if telResp, err := newTelemetryResponse(t); err == nil {
			resp[i] = telResp
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
