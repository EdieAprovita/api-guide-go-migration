package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/post"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type postUpdateRequest struct {
	Text    *string `json:"text"`
	Name    *string `json:"name"`
	Avatar  *string `json:"avatar"`
	present map[string]bool
}

func (r *postUpdateRequest) UnmarshalJSON(data []byte) error {
	type plain postUpdateRequest
	var value plain
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for name, raw := range fields {
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return errors.New(name + " cannot be null")
		}
	}
	*r = postUpdateRequest(value)
	r.present = make(map[string]bool, len(fields))
	for name := range fields {
		r.present[name] = true
	}
	return nil
}

func (h *Handler) updatePost(w http.ResponseWriter, r *http.Request) {
	updater, ok := h.posts.(post.Updater)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "post update is not configured")
		return
	}
	if r.Method != http.MethodPut {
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
		writeError(w, http.StatusInternalServerError, "Unable to load user")
		return
	}
	if current.IsDeleted || !current.IsActive {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	var input postUpdateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validPostUpdate(input) {
		writeError(w, http.StatusBadRequest, "invalid post fields")
		return
	}
	updated, err := updater.Update(ctx, id, author.Hex(), post.UpdatePatch{
		Text:   trimOptionalString(input.Text),
		Name:   trimOptionalString(input.Name),
		Avatar: trimOptionalString(input.Avatar),
	})
	if err != nil {
		switch {
		case errors.Is(err, post.ErrNotFound):
			writeError(w, http.StatusNotFound, "Post not found")
		case errors.Is(err, post.ErrForbidden):
			writeError(w, http.StatusForbidden, "Unauthorized to update this post")
		default:
			writeError(w, http.StatusInternalServerError, "Unable to update post")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Post updated successfully", "data": updated})
}

func validPostUpdate(input postUpdateRequest) bool {
	if len(input.present) == 0 {
		return false
	}
	if input.Text != nil {
		length := len([]rune(strings.TrimSpace(*input.Text)))
		if length == 0 || length > 5000 {
			return false
		}
	}
	if input.Name != nil && len([]rune(strings.TrimSpace(*input.Name))) > 200 {
		return false
	}
	return input.Avatar == nil || len([]rune(strings.TrimSpace(*input.Avatar))) <= 200
}
