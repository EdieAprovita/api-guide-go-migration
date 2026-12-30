package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/professionalprofile"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type professionalProfileCreateRequest struct {
	Contact    []professionalprofile.Contact    `json:"contact"`
	Skills     []professionalprofile.Skill      `json:"skills"`
	Experience []professionalprofile.Experience `json:"experience"`
	Education  []professionalprofile.Education  `json:"education"`
	Social     []professionalprofile.Social     `json:"social"`
	Date       *time.Time                       `json:"date"`
}
type professionalProfileUpdateRequest struct {
	Contact    *[]professionalprofile.Contact    `json:"contact"`
	Skills     *[]professionalprofile.Skill      `json:"skills"`
	Experience *[]professionalprofile.Experience `json:"experience"`
	Education  *[]professionalprofile.Education  `json:"education"`
	Social     *[]professionalprofile.Social     `json:"social"`
	Date       *time.Time                        `json:"date"`
}

func (h *Handler) professionalProfileUser(ctx context.Context, r *http.Request, requireAdmin bool) (user.User, bool) {
	if h.authService == nil || !h.authService.Enabled() || h.users == nil {
		return user.User{}, false
	}
	claims, err := h.authService.VerifyAccess(ctx, requestToken(r))
	if err != nil || claims.Role != "professional" {
		return user.User{}, false
	}
	current, err := h.users.FindByID(ctx, claims.UserID)
	if err != nil || current.IsDeleted || !current.IsActive {
		return user.User{}, false
	}
	if requireAdmin && !current.IsAdmin {
		return user.User{}, false
	}
	return current, true
}

func (h *Handler) createProfessionalProfile(w http.ResponseWriter, r *http.Request) {
	creator, ok := h.professionalProfiles.(professionalprofile.Creator)
	if !ok {
		writeError(w, http.StatusNotImplemented, "professional profile creation is not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	current, ok := h.professionalProfileUser(ctx, r, false)
	if !ok {
		writeError(w, http.StatusForbidden, "Professional access required")
		return
	}
	var input professionalProfileCreateRequest
	if err := decodeJSONBody(w, r, &input, 32768); err != nil {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	created, err := creator.Create(ctx, professionalprofile.ProfessionalProfile{User: current.ID, Contact: input.Contact, Skills: input.Skills, Experience: input.Experience, Education: input.Education, Social: input.Social, Date: valueOrNow(input.Date)})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "message": "Profession created successfully", "data": created})
}

func (h *Handler) updateProfessionalProfile(w http.ResponseWriter, r *http.Request) {
	updater, ok := h.professionalProfiles.(professionalprofile.Updater)
	if !ok {
		writeError(w, http.StatusNotImplemented, "professional profile update is not configured")
		return
	}
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	current, ok := h.professionalProfileUser(ctx, r, false)
	if !ok {
		writeError(w, http.StatusForbidden, "Professional access required")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/professionalProfile/")
	if _, err := objectid.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	var input professionalProfileUpdateRequest
	if err := decodeJSONBody(w, r, &input, 32768); err != nil {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	updated, err := updater.Update(ctx, id, current.ID.Hex(), professionalprofile.UpdatePatch{Contact: input.Contact, Skills: input.Skills, Experience: input.Experience, Education: input.Education, Social: input.Social, Date: input.Date})
	if err != nil {
		if errors.Is(err, professionalprofile.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Professional profile not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Profession updated successfully", "data": updated})
}

func (h *Handler) deleteProfessionalProfile(w http.ResponseWriter, r *http.Request) {
	deleter, ok := h.professionalProfiles.(professionalprofile.Deleter)
	if !ok {
		writeError(w, http.StatusNotImplemented, "professional profile deletion is not configured")
		return
	}
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if _, ok := h.professionalProfileUser(ctx, r, true); !ok {
		writeError(w, http.StatusForbidden, "Admin access required")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/professionalProfile/")
	if _, err := objectid.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if _, err := deleter.Delete(ctx, id); err != nil {
		if errors.Is(err, professionalprofile.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Professional profile not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Profession deleted successfully"})
}

func valueOrNow(value *time.Time) time.Time {
	if value != nil {
		return *value
	}
	return time.Now().UTC()
}
