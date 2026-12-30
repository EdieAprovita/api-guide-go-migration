package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/post"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

func (h *Handler) deletePost(w http.ResponseWriter, r *http.Request) {
	deleter, ok := h.posts.(post.Deleter)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "post deletion is not configured")
		return
	}
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/posts/"), "/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Post ID is required")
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
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			writeError(w, http.StatusNotFound, "User not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to load user")
		return
	}
	if current.IsDeleted || !current.IsActive {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	if _, err := deleter.Delete(ctx, id, claims.UserID); err != nil {
		switch {
		case errors.Is(err, post.ErrNotFound):
			writeError(w, http.StatusNotFound, "Post not found")
		case errors.Is(err, post.ErrForbidden):
			writeError(w, http.StatusForbidden, "Unauthorized to delete this post")
		default:
			writeError(w, http.StatusInternalServerError, "Unable to delete post")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Post deleted successfully"})
}
