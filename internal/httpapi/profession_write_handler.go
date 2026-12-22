package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/profession"
	"github.com/eacm/api-guide-go-migration/internal/user"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type professionCreateRequest struct {
	ProfessionName string                   `json:"professionName"`
	Address        string                   `json:"address"`
	Location       *profession.GeoJSONPoint `json:"location"`
	Specialty      string                   `json:"specialty"`
	Contact        []profession.Contact     `json:"contact"`
}
type professionUpdateRequest struct {
	ProfessionName *string                  `json:"professionName"`
	Address        *string                  `json:"address"`
	Location       *profession.GeoJSONPoint `json:"location"`
	Specialty      *string                  `json:"specialty"`
	Contact        *[]profession.Contact    `json:"contact"`
}

func (h *Handler) createProfession(w http.ResponseWriter, r *http.Request) {
	creator, ok := h.professions.(profession.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "profession creation is not configured")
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
		writeError(w, http.StatusUnauthorized, "Not authorized access route")
		return
	}
	author, err := bson.ObjectIDFromHex(claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized to access this route")
		return
	}
	current, err := h.currentActiveUser(ctx, claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	_ = current
	var input professionCreateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validProfessionCreate(input) {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	created, err := creator.Create(ctx, profession.Profession{ProfessionName: strings.TrimSpace(input.ProfessionName), Author: author, Address: strings.TrimSpace(input.Address), Location: input.Location, Specialty: strings.TrimSpace(input.Specialty), Contact: input.Contact})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "message": "Profession created successfully", "data": created})
}

func (h *Handler) updateProfession(w http.ResponseWriter, r *http.Request) {
	updater, ok := h.professions.(profession.Updater)
	if !ok {
		writeError(w, http.StatusNotImplemented, "profession update is not configured")
		return
	}
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if !h.businessAdmin(ctx, r) {
		writeError(w, http.StatusForbidden, "Admin access required")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/professions/")
	if _, err := bson.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	var input professionUpdateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validProfessionUpdate(input) {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	updated, err := updater.Update(ctx, id, profession.UpdatePatch{ProfessionName: input.ProfessionName, Address: input.Address, Location: input.Location, Specialty: input.Specialty, Contact: input.Contact})
	if err != nil {
		if errors.Is(err, profession.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Profession not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Profession updated successfully", "data": updated})
}

func (h *Handler) deleteProfession(w http.ResponseWriter, r *http.Request) {
	deleter, ok := h.professions.(profession.Deleter)
	if !ok {
		writeError(w, http.StatusNotImplemented, "profession deletion is not configured")
		return
	}
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if !h.businessAdmin(ctx, r) {
		writeError(w, http.StatusForbidden, "Admin access required")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/professions/")
	if _, err := bson.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if _, err := deleter.Delete(ctx, id); err != nil {
		if errors.Is(err, profession.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Profession not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Profession deleted successfully"})
}

func (h *Handler) currentActiveUser(ctx context.Context, id string) (user.User, error) {
	if h.users == nil {
		return user.User{}, user.ErrNotFound
	}
	current, err := h.users.FindByID(ctx, id)
	if err != nil {
		return user.User{}, err
	}
	if current.IsDeleted || !current.IsActive {
		return user.User{}, errors.New("inactive user")
	}
	return current, nil
}

func validProfessionCreate(input professionCreateRequest) bool {
	return validProfessionText(input.ProfessionName, 2, 100) && validProfessionText(input.Address, 1, 200) && validProfessionText(input.Specialty, 1, 100)
}
func validProfessionUpdate(input professionUpdateRequest) bool {
	if input.ProfessionName != nil && !validProfessionText(*input.ProfessionName, 2, 100) {
		return false
	}
	if input.Address != nil && !validProfessionText(*input.Address, 1, 200) {
		return false
	}
	if input.Specialty != nil && !validProfessionText(*input.Specialty, 1, 100) {
		return false
	}
	return true
}
func validProfessionText(value string, min, max int) bool {
	n := len([]rune(strings.TrimSpace(value)))
	return n >= min && n <= max
}
