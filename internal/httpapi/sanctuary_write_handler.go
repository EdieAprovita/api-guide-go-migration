package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type sanctuaryCreateRequest struct {
	SanctuaryName   string                  `json:"sanctuaryName"`
	Address         string                  `json:"address"`
	Location        *sanctuary.GeoJSONPoint `json:"location"`
	Image           string                  `json:"image"`
	TypeofSanctuary string                  `json:"typeofSanctuary"`
	Animals         []sanctuary.Animal      `json:"animals"`
	Capacity        int                     `json:"capacity"`
	Caretakers      []string                `json:"caretakers"`
	Contact         []sanctuary.Contact     `json:"contact"`
}
type sanctuaryUpdateRequest struct {
	SanctuaryName   *string                 `json:"sanctuaryName"`
	Address         *string                 `json:"address"`
	Location        *sanctuary.GeoJSONPoint `json:"location"`
	Image           *string                 `json:"image"`
	TypeofSanctuary *string                 `json:"typeofSanctuary"`
	Animals         *[]sanctuary.Animal     `json:"animals"`
	Capacity        *int                    `json:"capacity"`
	Caretakers      *[]string               `json:"caretakers"`
	Contact         *[]sanctuary.Contact    `json:"contact"`
}

func (h *Handler) createSanctuary(w http.ResponseWriter, r *http.Request) {
	creator, ok := h.sanctuaries.(sanctuary.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "sanctuary creation is not configured")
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
	if _, err := h.currentActiveUser(ctx, claims.UserID); err != nil {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	var input sanctuaryCreateRequest
	if err := decodeJSONBody(w, r, &input, 16384); err != nil || !validSanctuaryCreate(input) {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	location := input.Location
	if location == nil {
		if point := h.geocodeAddress(ctx, input.Address); point != nil {
			location = &sanctuary.GeoJSONPoint{Type: point.Type, Coordinates: point.Coordinates}
		}
	}
	created, err := creator.Create(ctx, sanctuary.Sanctuary{SanctuaryName: strings.TrimSpace(input.SanctuaryName), Author: author, Address: strings.TrimSpace(input.Address), Location: location, Image: strings.TrimSpace(input.Image), TypeofSanctuary: strings.TrimSpace(input.TypeofSanctuary), Animals: input.Animals, Capacity: input.Capacity, Caretakers: input.Caretakers, Contact: input.Contact})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "message": "sanctuary created successfully", "data": created})
}

func (h *Handler) updateSanctuary(w http.ResponseWriter, r *http.Request) {
	updater, ok := h.sanctuaries.(sanctuary.Updater)
	if !ok {
		writeError(w, http.StatusNotImplemented, "sanctuary update is not configured")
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
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/sanctuaries/")
	if _, err := bson.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	var input sanctuaryUpdateRequest
	if err := decodeJSONBody(w, r, &input, 16384); err != nil || !validSanctuaryUpdate(input) {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	location := input.Location
	if location == nil && input.Address != nil {
		if point := h.geocodeAddress(ctx, *input.Address); point != nil {
			location = &sanctuary.GeoJSONPoint{Type: point.Type, Coordinates: point.Coordinates}
		}
	}
	updated, err := updater.Update(ctx, id, sanctuary.UpdatePatch{SanctuaryName: input.SanctuaryName, Address: input.Address, Location: location, Image: input.Image, TypeofSanctuary: input.TypeofSanctuary, Animals: input.Animals, Capacity: input.Capacity, Caretakers: input.Caretakers, Contact: input.Contact})
	if err != nil {
		if errors.Is(err, sanctuary.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Sanctuary not found")
			return
		}
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "sanctuary updated successfully", "data": updated})
}

func (h *Handler) deleteSanctuary(w http.ResponseWriter, r *http.Request) {
	deleter, ok := h.sanctuaries.(sanctuary.Deleter)
	if !ok {
		writeError(w, http.StatusNotImplemented, "sanctuary deletion is not configured")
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
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/sanctuaries/")
	if _, err := bson.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if _, err := deleter.Delete(ctx, id); err != nil {
		if errors.Is(err, sanctuary.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Sanctuary not found")
			return
		}
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "sanctuary deleted successfully"})
}

func validSanctuaryCreate(input sanctuaryCreateRequest) bool {
	return validSanctuaryText(input.SanctuaryName, 2, 100) && validSanctuaryText(input.Image, 1, 500) && validSanctuaryText(input.TypeofSanctuary, 1, 100) && input.Capacity >= 0 && input.Animals != nil && input.Caretakers != nil
}
func validSanctuaryUpdate(input sanctuaryUpdateRequest) bool {
	if input.SanctuaryName != nil && !validSanctuaryText(*input.SanctuaryName, 2, 100) {
		return false
	}
	if input.Image != nil && !validSanctuaryText(*input.Image, 1, 500) {
		return false
	}
	if input.TypeofSanctuary != nil && !validSanctuaryText(*input.TypeofSanctuary, 1, 100) {
		return false
	}
	if input.Capacity != nil && *input.Capacity < 0 {
		return false
	}
	return true
}
func validSanctuaryText(value string, min, max int) bool {
	n := len([]rune(strings.TrimSpace(value)))
	return n >= min && n <= max
}
