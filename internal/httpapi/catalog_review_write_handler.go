package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/doctor"
	"github.com/eacm/api-guide-go-migration/internal/market"
	"github.com/eacm/api-guide-go-migration/internal/profession"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

// createCatalogReview contains the shared write contract for catalog entities.
// Express uses the same review schema and response for these six routes.
func (h *Handler) createCatalogReview(w http.ResponseWriter, r *http.Request, entityType, id, notFoundMessage string, find func(context.Context, string) error) {
	creator, ok := h.reviews.(review.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "catalog review creation is not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	entityID, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	claims, err := h.authService.VerifyAccess(ctx, requestToken(r))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized access route")
		return
	}
	author, err := objectid.ObjectIDFromHex(claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized to access this route")
		return
	}
	if h.users == nil {
		writeError(w, http.StatusNotImplemented, "user repository is not configured")
		return
	}
	current, err := h.users.FindByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			writeError(w, http.StatusNotFound, "User not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to load current user")
		return
	}
	if current.IsDeleted || !current.IsActive {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	if err := find(ctx, id); err != nil {
		if errors.Is(err, errCatalogEntityNotFound) {
			writeError(w, http.StatusNotFound, notFoundMessage)
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch entity")
		return
	}
	var input restaurantReviewCreateRequest
	if err := decodeJSONBody(w, r, &input, 2048); err != nil || !validRestaurantReviewCreate(input) {
		writeError(w, http.StatusBadRequest, "invalid review fields")
		return
	}
	created, err := creator.Create(ctx, review.Review{
		Rating:            input.Rating,
		Title:             strings.TrimSpace(input.Title),
		Content:           strings.TrimSpace(input.Content),
		VisitDate:         input.VisitDate,
		RecommendedDishes: trimReviewValues(input.RecommendedDishes),
		Tags:              trimReviewValues(input.Tags),
		Author:            author,
		EntityType:        entityType,
		Entity:            entityID,
	})
	if err != nil {
		if errors.Is(err, review.ErrConflict) {
			writeError(w, http.StatusConflict, "User has already reviewed entity")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable create review")
		return
	}
	if h.cacheInvalidator != nil {
		_ = h.cacheInvalidator.InvalidateReviewEntity(ctx, created.EntityType, id, created.ID.Hex())
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Review added successfully", "data": created})
}

var errCatalogEntityNotFound = errors.New("catalog entity not found")

func catalogReviewID(path, prefix string) (string, bool) {
	legacy := prefix + "/add-review/"
	if strings.HasPrefix(path, legacy) {
		id := strings.TrimPrefix(path, legacy)
		return id, id != "" && !strings.Contains(id, "/")
	}
	standard := strings.TrimPrefix(path, prefix+"/")
	if strings.HasSuffix(standard, "/reviews") {
		id := strings.TrimSuffix(standard, "/reviews")
		return id, id != "" && !strings.Contains(id, "/")
	}
	return "", false
}

func (h *Handler) createDoctorReview(w http.ResponseWriter, r *http.Request) {
	if h.doctors == nil {
		writeError(w, http.StatusNotImplemented, "doctor pilot is not configured")
		return
	}
	id, ok := catalogReviewID(r.URL.Path, "/api/v1/doctors")
	if !ok {
		writeError(w, http.StatusBadRequest, "Doctor ID is required")
		return
	}
	h.createCatalogReview(w, r, "Doctor", id, "Doctor not found", func(ctx context.Context, id string) error {
		_, err := h.doctors.FindByID(ctx, id)
		if errors.Is(err, doctor.ErrNotFound) {
			return errCatalogEntityNotFound
		}
		return err
	})
}

func (h *Handler) createMarketReview(w http.ResponseWriter, r *http.Request) {
	if h.markets == nil {
		writeError(w, http.StatusNotImplemented, "market pilot is not configured")
		return
	}
	id, ok := catalogReviewID(r.URL.Path, "/api/v1/markets")
	if !ok {
		writeError(w, http.StatusBadRequest, "Market ID is required")
		return
	}
	h.createCatalogReview(w, r, "Market", id, "Market not found", func(ctx context.Context, id string) error {
		_, err := h.markets.FindByID(ctx, id)
		if errors.Is(err, market.ErrNotFound) {
			return errCatalogEntityNotFound
		}
		return err
	})
}

func (h *Handler) createRecipeReview(w http.ResponseWriter, r *http.Request) {
	if h.recipes == nil {
		writeError(w, http.StatusNotImplemented, "recipe pilot is not configured")
		return
	}
	id, ok := catalogReviewID(r.URL.Path, "/api/v1/recipes")
	if !ok {
		writeError(w, http.StatusBadRequest, "Recipe ID is required")
		return
	}
	h.createCatalogReview(w, r, "Recipe", id, "Recipe not found", func(ctx context.Context, id string) error {
		_, err := h.recipes.FindByID(ctx, id)
		if errors.Is(err, recipe.ErrNotFound) {
			return errCatalogEntityNotFound
		}
		return err
	})
}

func (h *Handler) createProfessionReview(w http.ResponseWriter, r *http.Request) {
	if h.professions == nil {
		writeError(w, http.StatusNotImplemented, "profession pilot is not configured")
		return
	}
	id, ok := catalogReviewID(r.URL.Path, "/api/v1/professions")
	if !ok {
		writeError(w, http.StatusBadRequest, "Profession ID is required")
		return
	}
	// Express currently stores profession reviews as Business reviews; preserve that schema.
	h.createCatalogReview(w, r, "Business", id, "Profession not found", func(ctx context.Context, id string) error {
		_, err := h.professions.FindByID(ctx, id)
		if errors.Is(err, profession.ErrNotFound) {
			return errCatalogEntityNotFound
		}
		return err
	})
}

func (h *Handler) createSanctuaryReview(w http.ResponseWriter, r *http.Request) {
	if h.sanctuaries == nil {
		writeError(w, http.StatusNotImplemented, "sanctuary pilot is not configured")
		return
	}
	id, ok := catalogReviewID(r.URL.Path, "/api/v1/sanctuaries")
	if !ok {
		writeError(w, http.StatusBadRequest, "Sanctuary ID is required")
		return
	}
	h.createCatalogReview(w, r, "Sanctuary", id, "Sanctuary not found", func(ctx context.Context, id string) error {
		_, err := h.sanctuaries.FindByID(ctx, id)
		if errors.Is(err, sanctuary.ErrNotFound) {
			return errCatalogEntityNotFound
		}
		return err
	})
}

func (h *Handler) routeCatalogReview(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	for prefix, handler := range map[string]func(http.ResponseWriter, *http.Request){
		"/api/v1/doctors":     h.createDoctorReview,
		"/api/v1/markets":     h.createMarketReview,
		"/api/v1/recipes":     h.createRecipeReview,
		"/api/v1/professions": h.createProfessionReview,
		"/api/v1/sanctuaries": h.createSanctuaryReview,
	} {
		if strings.HasPrefix(r.URL.Path, prefix+"/") && (strings.Contains(r.URL.Path, "/add-review/") || strings.HasSuffix(r.URL.Path, "/reviews")) {
			handler(w, r)
			return true
		}
	}
	return false
}

func (h *Handler) routeCatalogMutation(w http.ResponseWriter, r *http.Request) bool {
	path := strings.TrimSuffix(r.URL.Path, "/")
	if path == "/api/v1/professionalProfile" && r.Method == http.MethodPost {
		h.createProfessionalProfile(w, r)
		return true
	}
	if strings.HasPrefix(path, "/api/v1/professionalProfile/") {
		switch r.Method {
		case http.MethodPut:
			h.updateProfessionalProfile(w, r)
			return true
		case http.MethodDelete:
			h.deleteProfessionalProfile(w, r)
			return true
		}
	}
	if path == "/api/v1/sanctuaries" && r.Method == http.MethodPost {
		h.createSanctuary(w, r)
		return true
	}
	if strings.HasPrefix(path, "/api/v1/sanctuaries/") && !strings.Contains(path, "/reviews") {
		switch r.Method {
		case http.MethodPut:
			h.updateSanctuary(w, r)
			return true
		case http.MethodDelete:
			h.deleteSanctuary(w, r)
			return true
		}
	}
	if path == "/api/v1/doctors" && r.Method == http.MethodPost {
		h.createDoctor(w, r)
		return true
	}
	if strings.HasPrefix(path, "/api/v1/doctors/") && !strings.Contains(path, "/reviews") {
		switch r.Method {
		case http.MethodPut:
			h.updateDoctor(w, r)
			return true
		case http.MethodDelete:
			h.deleteDoctor(w, r)
			return true
		}
	}
	if path == "/api/v1/markets" && r.Method == http.MethodPost {
		h.createMarket(w, r)
		return true
	}
	if strings.HasPrefix(path, "/api/v1/markets/") && !strings.Contains(path, "/reviews") {
		switch r.Method {
		case http.MethodPut:
			h.updateMarket(w, r)
			return true
		case http.MethodDelete:
			h.deleteMarket(w, r)
			return true
		}
	}
	if path == "/api/v1/professions" && r.Method == http.MethodPost {
		h.createProfession(w, r)
		return true
	}
	if strings.HasPrefix(path, "/api/v1/professions/") && !strings.Contains(path, "/reviews") {
		switch r.Method {
		case http.MethodPut:
			h.updateProfession(w, r)
			return true
		case http.MethodDelete:
			h.deleteProfession(w, r)
			return true
		}
	}
	if path == "/api/v1/recipes" && r.Method == http.MethodPost {
		h.createRecipe(w, r)
		return true
	}
	if strings.HasPrefix(path, "/api/v1/recipes/") && !strings.Contains(path, "/reviews") {
		switch r.Method {
		case http.MethodPut:
			h.updateRecipe(w, r)
			return true
		case http.MethodDelete:
			h.deleteRecipe(w, r)
			return true
		}
	}
	return false
}
