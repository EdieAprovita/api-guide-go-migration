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

func (h *Handler) likePost(w http.ResponseWriter, r *http.Request) {
	h.postLikeAction(w, r, false)
}

func (h *Handler) unlikePost(w http.ResponseWriter, r *http.Request) {
	h.postLikeAction(w, r, true)
}

func (h *Handler) postLikeAction(w http.ResponseWriter, r *http.Request, unlike bool) {
	var action func(context.Context, string, string) ([]post.Like, error)
	if unlike {
		unliker, ok := h.posts.(post.Unliker)
		if !ok {
			writeError(w, http.StatusNotImplemented, "post unlikes are not configured")
			return
		}
		action = unliker.Unlike
	} else {
		liker, ok := h.posts.(post.Liker)
		if !ok {
			writeError(w, http.StatusNotImplemented, "post likes are not configured")
			return
		}
		action = liker.Like
	}
	if h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "post likes are not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	prefix := "/api/v1/posts/like/"
	if unlike {
		prefix = "/api/v1/posts/unlike/"
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, prefix), "/")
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
	if err != nil || errors.Is(err, user.ErrNotFound) || current.IsDeleted || !current.IsActive {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	likes, err := action(ctx, id, claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, post.ErrNotLiked):
			writeError(w, http.StatusNotFound, "User has not liked this post")
		case errors.Is(err, post.ErrAlreadyLiked):
			writeError(w, http.StatusConflict, "User has already liked this post")
		case errors.Is(err, post.ErrNotFound):
			writeError(w, http.StatusNotFound, "Post not found")
		default:
			writeError(w, http.StatusInternalServerError, "Unable to update post like")
		}
		return
	}
	message := "Post liked successfully"
	if unlike {
		message = "Post unliked successfully"
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": message, "data": likes})
}
