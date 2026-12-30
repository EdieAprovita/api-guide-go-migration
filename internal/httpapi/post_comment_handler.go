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

type postCommentRequest struct {
	Text   string `json:"text"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}

func (r *postCommentRequest) UnmarshalJSON(data []byte) error {
	type plain postCommentRequest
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
	*r = postCommentRequest(value)
	return nil
}

func (h *Handler) commentPost(w http.ResponseWriter, r *http.Request) {
	commenter, ok := h.posts.(post.Commenter)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "post comments are not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/posts/comment/"), "/")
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
	authorID, err := objectid.ObjectIDFromHex(claims.UserID)
	if err != nil {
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
	var input postCommentRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validPostComment(input) {
		writeError(w, http.StatusBadRequest, "invalid comment fields")
		return
	}
	comments, err := commenter.Comment(ctx, id, claims.UserID, post.Comment{
		Username: authorID,
		Text:     strings.TrimSpace(input.Text),
		Name:     strings.TrimSpace(input.Name),
		Avatar:   strings.TrimSpace(input.Avatar),
	})
	if err != nil {
		if errors.Is(err, post.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Post not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to add comment")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "message": "Comment added successfully", "data": comments})
}

func validPostComment(input postCommentRequest) bool {
	textLength := len([]rune(strings.TrimSpace(input.Text)))
	if textLength == 0 || textLength > 2000 {
		return false
	}
	return len([]rune(strings.TrimSpace(input.Name))) <= 200 && len([]rune(strings.TrimSpace(input.Avatar))) <= 200
}
