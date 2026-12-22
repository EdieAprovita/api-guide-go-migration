package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/profession"
	"github.com/eacm/api-guide-go-migration/internal/professionalprofile"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
)

func (h *Handler) businessCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		h.createBusiness(w, r)
		return
	}
	lister, ok := h.businesses.(business.Lister)
	if !ok {
		writeError(w, http.StatusNotImplemented, "business listing is not configured")
		return
	}
	listCatalog(w, r, func(ctx context.Context) (any, error) { return lister.List(ctx) }, "Businesses fetched successfully", true)
}

func (h *Handler) recipeCollection(w http.ResponseWriter, r *http.Request) {
	lister, ok := h.recipes.(recipe.Lister)
	if !ok {
		writeError(w, http.StatusNotImplemented, "recipe listing is not configured")
		return
	}
	listCatalog(w, r, func(ctx context.Context) (any, error) { return lister.List(ctx) }, "", false)
}

func (h *Handler) professionCollection(w http.ResponseWriter, r *http.Request) {
	lister, ok := h.professions.(profession.Lister)
	if !ok {
		writeError(w, http.StatusNotImplemented, "profession listing is not configured")
		return
	}
	listCatalog(w, r, func(ctx context.Context) (any, error) { return lister.List(ctx) }, "Professions fetched successfully", true)
}

func (h *Handler) sanctuaryCollection(w http.ResponseWriter, r *http.Request) {
	lister, ok := h.sanctuaries.(sanctuary.Lister)
	if !ok {
		writeError(w, http.StatusNotImplemented, "sanctuary listing is not configured")
		return
	}
	listCatalog(w, r, func(ctx context.Context) (any, error) { return lister.List(ctx) }, "Sanctuaries fetched successfully", true)
}

func (h *Handler) professionalProfileCollection(w http.ResponseWriter, r *http.Request) {
	lister, ok := h.professionalProfiles.(professionalprofile.Lister)
	if !ok {
		writeError(w, http.StatusNotImplemented, "professional profile listing is not configured")
		return
	}
	listCatalog(w, r, func(ctx context.Context) (any, error) { return lister.List(ctx) }, "Professions fetched successfully", true)
}

func listCatalog(w http.ResponseWriter, r *http.Request, list func(context.Context) (any, error), message string, includeMessage bool) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	items, err := list(ctx)
	if err != nil {
		writeError(w, http.StatusNotFound, "Unable fetch catalog")
		return
	}
	body := map[string]any{"success": true, "data": items}
	if includeMessage {
		body["message"] = message
	}
	writeJSON(w, http.StatusOK, body)
}

func collectionPath(path, prefix string) bool { return strings.TrimSuffix(path, "/") == prefix }
