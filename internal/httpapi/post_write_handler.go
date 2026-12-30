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

type postCreateRequest struct {
	Text   string `json:"text"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	// Username is accepted for compatibility with older clients but never trusted.
	Username string `json:"username"`
}

func (r *postCreateRequest) UnmarshalJSON(data []byte) error {
	type plain postCreateRequest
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
	*r = postCreateRequest(value)
	return nil
}

func (h *Handler) createPost(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h.postCollection(w, r)
		return
	}
	creator, ok := h.posts.(post.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "post creation is not configured")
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
	var input postCreateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validPostCreate(input) {
		writeError(w, http.StatusBadRequest, "invalid post fields")
		return
	}
	created, err := creator.Create(ctx, post.Post{
		Username: &author,
		Text:     strings.TrimSpace(input.Text),
		Name:     strings.TrimSpace(input.Name),
		Avatar:   strings.TrimSpace(input.Avatar),
		Likes:    []post.Like{},
		Comments: []post.Comment{},
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable create post")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "message": "Post created successfully", "data": created})
}

func validPostCreate(input postCreateRequest) bool {
	textLength := len([]rune(strings.TrimSpace(input.Text)))
	if textLength == 0 || textLength > 5000 {
		return false
	}
	return len([]rune(strings.TrimSpace(input.Name))) <= 200 && len([]rune(strings.TrimSpace(input.Avatar))) <= 200
}
