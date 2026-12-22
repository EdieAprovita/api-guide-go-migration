package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/market"
)

func (h *Handler) marketCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	lister, ok := h.markets.(market.Lister)
	if !ok {
		writeError(w, http.StatusNotImplemented, "market listing is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	items, err := lister.List(ctx)
	if err != nil {
		writeError(w, http.StatusNotFound, "Unable fetch markets")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Markets fetched successfully",
		"data":    items,
	})
}

func isMarketCollectionPath(path string) bool {
	return strings.TrimSuffix(path, "/") == "/api/v1/markets"
}
