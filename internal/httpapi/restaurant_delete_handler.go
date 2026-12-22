package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/user"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (h *Handler) deleteRestaurant(w http.ResponseWriter, r *http.Request) {
	deleter, ok := h.restaurants.(restaurant.Deleter)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "restaurant deletion is not configured")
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
	if claims.Role != "admin" {
		writeError(w, http.StatusForbidden, "Admin access required")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/restaurants/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Restaurant ID required")
		return
	}
	if _, err := bson.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if _, err := deleter.Delete(ctx, id); err != nil {
		if errors.Is(err, restaurant.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Restaurant not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable delete restaurant")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Restaurant deleted successfully"})
}
