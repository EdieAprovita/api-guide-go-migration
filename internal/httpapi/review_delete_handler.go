package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

func (h *Handler) deleteReview(w http.ResponseWriter, r *http.Request) {
	deleter, ok := h.reviews.(review.Deleter)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "review deletion is not configured")
		return
	}
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	claims, err := h.authService.VerifyAccess(ctx, requestToken(r))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized access this route")
		return
	}
	author, err := objectid.ObjectIDFromHex(claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized access this route")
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
		writeError(w, http.StatusInternalServerError, "Unable load user")
		return
	}
	if current.IsDeleted || !current.IsActive {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/v1/reviews/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Review ID required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid review ID format")
		return
	}
	deleted, err := deleter.Delete(ctx, id, author.Hex())
	if err != nil {
		switch {
		case errors.Is(err, review.ErrNotFound):
			writeError(w, http.StatusNotFound, "Review not found")
		case errors.Is(err, review.ErrForbidden):
			writeError(w, http.StatusForbidden, "Unauthorized to delete this review")
		default:
			writeError(w, http.StatusInternalServerError, "Unable delete review")
		}
		return
	}
	if h.cacheInvalidator != nil {
		_ = h.cacheInvalidator.InvalidateReviewEntity(ctx, deleted.EntityType, deleted.Entity.Hex(), deleted.ID.Hex())
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Review deleted successfully"})
}
