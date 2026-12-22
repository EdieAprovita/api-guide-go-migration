package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type businessUpdateRequest struct {
	NamePlace    *string                `json:"namePlace"`
	Name         *string                `json:"name"`
	Address      *string                `json:"address"`
	Location     *business.GeoJSONPoint `json:"location"`
	Image        *string                `json:"image"`
	Contact      *[]business.Contact    `json:"contact"`
	Budget       *float64               `json:"budget"`
	TypeBusiness *string                `json:"typeBusiness"`
	Category     *string                `json:"category"`
	Hours        *[]business.Hours      `json:"hours"`
}

func (h *Handler) businessAdmin(ctx context.Context, r *http.Request) bool {
	if h.authService == nil || !h.authService.Enabled() || h.users == nil {
		return false
	}
	claims, err := h.authService.VerifyAccess(ctx, requestToken(r))
	if err != nil {
		return false
	}
	current, err := h.users.FindByID(ctx, claims.UserID)
	return err == nil && current.IsActive && !current.IsDeleted && (current.IsAdmin || claims.Role == "admin")
}

func (h *Handler) updateBusiness(w http.ResponseWriter, r *http.Request) {
	updater, ok := h.businesses.(business.Updater)
	if !ok {
		writeError(w, http.StatusNotImplemented, "business update is not configured")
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
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/businesses/")
	if _, err := bson.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	var input businessUpdateRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid business fields")
		return
	}
	if !validBusinessUpdate(input) {
		writeError(w, http.StatusBadRequest, "invalid business fields")
		return
	}
	location := input.Location
	if location == nil && input.Address != nil {
		if point := h.geocodeAddress(ctx, *input.Address); point != nil {
			location = &business.GeoJSONPoint{Type: point.Type, Coordinates: point.Coordinates}
		}
	}
	name := input.NamePlace
	if name == nil {
		name = input.Name
	}
	typeBusiness := input.TypeBusiness
	if typeBusiness == nil {
		typeBusiness = input.Category
	}
	updated, err := updater.Update(ctx, id, business.UpdatePatch{NamePlace: name, Address: input.Address, Location: location, Image: input.Image, Contact: input.Contact, Budget: input.Budget, TypeBusiness: typeBusiness, Hours: input.Hours})
	if err != nil {
		if errors.Is(err, business.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Business not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable update business")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Business updated successfully", "data": updated})
}

func validBusinessUpdate(input businessUpdateRequest) bool {
	if input.NamePlace != nil && (len([]rune(strings.TrimSpace(*input.NamePlace))) < 2 || len([]rune(strings.TrimSpace(*input.NamePlace))) > 100) {
		return false
	}
	if input.Name != nil && (len([]rune(strings.TrimSpace(*input.Name))) < 2 || len([]rune(strings.TrimSpace(*input.Name))) > 100) {
		return false
	}
	if input.Address != nil && (len([]rune(strings.TrimSpace(*input.Address))) == 0 || len([]rune(strings.TrimSpace(*input.Address))) > 200) {
		return false
	}
	if input.Location != nil && (input.Location.Type != "Point" || input.Location.Coordinates[0] < -180 || input.Location.Coordinates[0] > 180 || input.Location.Coordinates[1] < -90 || input.Location.Coordinates[1] > 90) {
		return false
	}
	if input.Image != nil && strings.TrimSpace(*input.Image) == "" {
		return false
	}
	if input.TypeBusiness != nil && strings.TrimSpace(*input.TypeBusiness) == "" {
		return false
	}
	if input.Category != nil && strings.TrimSpace(*input.Category) == "" {
		return false
	}
	return true
}

func (h *Handler) deleteBusiness(w http.ResponseWriter, r *http.Request) {
	deleter, ok := h.businesses.(business.Deleter)
	if !ok {
		writeError(w, http.StatusNotImplemented, "business deletion is not configured")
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
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/businesses/")
	if _, err := bson.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if _, err := deleter.Delete(ctx, id); err != nil {
		if errors.Is(err, business.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Business not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable delete business")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Business deleted successfully"})
}
