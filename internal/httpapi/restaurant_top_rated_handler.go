package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/review"
)

func (h *Handler) restaurantTopRated(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !validTopRatedQuery(r) {
		writeError(w, http.StatusBadRequest, "invalid top-rated query")
		return
	}
	repo, ok := h.reviews.(review.TopRatedRepository)
	if !ok {
		writeError(w, http.StatusNotImplemented, "top-rated reviews are not configured")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	items, err := repo.TopRated(ctx, "Restaurant")
	if err != nil {
		// Preserve Express' legacy 404 mapping for this controller failure.
		writeError(w, http.StatusNotFound, "Unable fetch top-rated restaurants")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Top rated restaurants fetched successfully",
		"data":    items,
	})
}

func validTopRatedQuery(r *http.Request) bool {
	query := r.URL.Query()
	for key := range query {
		if key != "q" && key != "category" && key != "sortBy" && key != "sortOrder" && key != "page" && key != "limit" {
			return false
		}
		if len(query[key]) != 1 || query[key][0] == "" {
			return false
		}
	}
	if raw, ok := query["q"]; ok {
		value := strings.TrimSpace(raw[0])
		if len([]rune(value)) < 1 || len([]rune(value)) > 100 {
			return false
		}
	}
	if value := query.Get("sortBy"); value != "" && value != "name" && value != "rating" && value != "distance" && value != "createdAt" {
		return false
	}
	if value := query.Get("sortOrder"); value != "" && value != "asc" && value != "desc" {
		return false
	}
	if value := query.Get("page"); value != "" && !validPositiveInt(value, 0) {
		return false
	}
	if value := query.Get("limit"); value != "" && !validPositiveInt(value, 100) {
		return false
	}
	return true
}

func validPositiveInt(value string, max int) bool {
	parsed, err := strconv.Atoi(value)
	return err == nil && parsed >= 1 && (max == 0 || parsed <= max)
}
