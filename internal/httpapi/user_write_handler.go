package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/user"
)

type profileUpdateRequest struct {
	Username  *string `json:"username"`
	FirstName *string `json:"firstName"`
	LastName  *string `json:"lastName"`
	Invalid   bool    `json:"-"`
}

func (p *profileUpdateRequest) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		p.Invalid = true
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for key, raw := range fields {
		if string(raw) == "null" {
			p.Invalid = true
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return err
		}
		value = strings.TrimSpace(value)
		switch key {
		case "username":
			p.Username = &value
		case "firstName":
			p.FirstName = &value
		case "lastName":
			p.LastName = &value
		default:
			return fmt.Errorf("unknown profile field %q", key)
		}
	}
	return nil
}

func (h *Handler) updateUserProfile(w http.ResponseWriter, r *http.Request) {
	h.updateUserProfileTarget(w, r, "")
}

func (h *Handler) updateUserProfileByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/users/profile/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	h.updateUserProfileTarget(w, r, id)
}

func (h *Handler) updateUserProfileTarget(w http.ResponseWriter, r *http.Request, targetID string) {
	if h.users == nil || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "auth pilot is not configured")
		return
	}
	updater, ok := h.users.(user.ProfileUpdater)
	if !ok {
		writeError(w, http.StatusNotImplemented, "profile updates are not configured")
		return
	}
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var input profileUpdateRequest
	if err := decodeJSONBody(w, r, &input, 4096); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if input.Invalid || !validProfileUpdate(input) {
		writeError(w, http.StatusBadRequest, "invalid profile fields")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	claims, err := h.authService.VerifyAccess(ctx, requestToken(r))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized to access this route")
		return
	}
	if targetID == "" {
		targetID = claims.UserID
	} else if targetID != claims.UserID && !h.businessAdmin(ctx, r) {
		writeError(w, http.StatusForbidden, "You can only update your own profile")
		return
	}
	current, err := h.users.FindByID(ctx, targetID)
	if err != nil {
		if err == user.ErrNotFound {
			writeError(w, http.StatusNotFound, "User not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to load profile")
		return
	}
	if current.IsDeleted || !current.IsActive {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	patch := user.ProfileUpdate{Username: trimPointer(input.Username), FirstName: trimPointer(input.FirstName), LastName: trimPointer(input.LastName)}
	updated, err := updater.UpdateProfile(ctx, targetID, patch)
	if err != nil {
		switch {
		case err == user.ErrNotFound:
			writeError(w, http.StatusNotFound, "User not found")
		case err == user.ErrInactive:
			writeError(w, http.StatusUnauthorized, "User account is inactive")
		case err == user.ErrConflict:
			writeError(w, http.StatusBadRequest, "Username already exists")
		default:
			writeError(w, http.StatusInternalServerError, "Unable to update profile")
		}
		return
	}
	writeJSON(w, http.StatusOK, updated.Public())
}

func validProfileUpdate(input profileUpdateRequest) bool {
	for _, value := range []*string{input.Username, input.FirstName, input.LastName} {
		if value != nil {
			length := len([]rune(strings.TrimSpace(*value)))
			if length < 2 || length > 50 {
				return false
			}
		}
	}
	return true
}

func trimPointer(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}
