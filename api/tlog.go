package api

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"mavstore/internal/ingest"
	"mavstore/internal/storage"
)

type TlogHandler struct {
	DB *storage.DB
}

// POST /missions/{id}/tlog
func (h *TlogHandler) UploadTlog(w http.ResponseWriter, r *http.Request) {
	// handle file upload
	missionIDStr := chi.URLParam(r, "id")
	missionID, err := uuid.Parse(missionIDStr)
	if err != nil {
		http.Error(w, "invalid mission id", http.StatusBadRequest)
		return
	}

	err = r.ParseMultipartForm(32 << 20) // 32 MB max
	if err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file upload", http.StatusBadRequest)
		return
	}
	defer file.Close()

	tmpPath := filepath.Join(os.TempDir(), header.Filename)
	out, err := os.Create(tmpPath)
	if err != nil {
		http.Error(w, "failed to create temp file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		http.Error(w, "failed to save uploaded file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// ingest tlog file
	count, err := ingest.IngestTlog(h.DB, missionID, tmpPath)
	if err != nil {
		http.Error(w, "failed to ingest tlog: "+err.Error(), http.StatusInternalServerError)
		return
	}

	_ = os.Remove(tmpPath)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"mission_id": missionID.String(),
		"messages":   count,
		"status":     "ok",
	})
}
