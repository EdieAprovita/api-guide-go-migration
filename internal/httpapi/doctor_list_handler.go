package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/doctor"
)

func (h *Handler) doctorCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	lister, ok := h.doctors.(doctor.Lister)
	if !ok {
		writeError(w, http.StatusNotImplemented, "doctor listing is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	items, err := lister.List(ctx)
	if err != nil {
		writeError(w, http.StatusNotFound, "Unable fetch doctors")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Doctors fetched successfully",
		"data":    items,
	})
}

func isDoctorCollectionPath(path string) bool {
	return strings.TrimSuffix(path, "/") == "/api/v1/doctors"
}
