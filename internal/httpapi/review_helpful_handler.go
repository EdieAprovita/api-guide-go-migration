package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"log"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

func (h *Handler) helpfulVote(w http.ResponseWriter, r *http.Request) {
	voter, ok := h.reviews.(review.HelpfulVoter)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "review voting is not configured")
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/reviews/"), "/helpful")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Review ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	claims, err := h.authService.VerifyAccess(ctx, requestToken(r))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized to access this route")
		return
	}
	if _, err := objectid.ObjectIDFromHex(claims.UserID); err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized to access this route")
		return
	}
	if h.users == nil {
		writeError(w, http.StatusNotImplemented, "user repository is not configured")
		return
	}
	current, err := h.users.FindByID(ctx, claims.UserID)
	if err != nil || current.IsDeleted || !current.IsActive || errors.Is(err, user.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	var item review.Review
	if r.Method == http.MethodPost {
		item, err = voter.AddHelpful(ctx, id, claims.UserID)
	} else {
		item, err = voter.RemoveHelpful(ctx, id, claims.UserID)
	}
	if err != nil {
		switch {
		case errors.Is(err, review.ErrAlreadyHelpful):
			writeError(w, http.StatusConflict, "User has already voted this review helpful")
		case errors.Is(err, review.ErrHelpfulNotFound), errors.Is(err, review.ErrNotFound):
			writeError(w, http.StatusNotFound, "Review or helpful vote not found")
		default:
			writeError(w, http.StatusInternalServerError, "Unable to update helpful vote")
		}
		return
	}
	if h.cacheInvalidator != nil {
		if cacheErr := h.cacheInvalidator.InvalidateReviewEntity(ctx, item.EntityType, item.Entity.Hex(), item.ID.Hex()); cacheErr != nil {
			log.Printf("review cache invalidation: %v", cacheErr)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": item})
}
