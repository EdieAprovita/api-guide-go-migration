package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

func (h *Handler) createBusinessReview(w http.ResponseWriter, r *http.Request) {
	creator, ok := h.reviews.(review.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "business review creation is not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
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
	businessID := businessReviewID(r.URL.Path)
	entityID, err := objectid.ObjectIDFromHex(businessID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if h.businesses == nil {
		writeError(w, http.StatusNotImplemented, "business pilot is not configured")
		return
	}
	if _, err := h.businesses.FindByID(ctx, businessID); err != nil {
		if errors.Is(err, business.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Business not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch business")
		return
	}
	var input restaurantReviewCreateRequest
	if err := decodeJSONBody(w, r, &input, 2048); err != nil || !validRestaurantReviewCreate(input) {
		writeError(w, http.StatusBadRequest, "invalid review fields")
		return
	}
	created, err := creator.Create(ctx, review.Review{Rating: input.Rating, Title: strings.TrimSpace(input.Title), Content: strings.TrimSpace(input.Content), VisitDate: input.VisitDate, RecommendedDishes: trimReviewValues(input.RecommendedDishes), Tags: trimReviewValues(input.Tags), Author: author, EntityType: "Business", Entity: entityID})
	if err != nil {
		if errors.Is(err, review.ErrConflict) {
			writeError(w, http.StatusConflict, "User has already reviewed business")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable create review")
		return
	}
	if h.cacheInvalidator != nil {
		_ = h.cacheInvalidator.InvalidateReviewEntity(ctx, created.EntityType, businessID, created.ID.Hex())
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Review added successfully", "data": created})
}

func businessReviewID(path string) string {
	if strings.Contains(path, "/add-review/") {
		return strings.TrimPrefix(path, "/api/v1/businesses/add-review/")
	}
	return strings.TrimSuffix(strings.TrimPrefix(path, "/api/v1/businesses/"), "/reviews")
}
