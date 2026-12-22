package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/doctor"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type doctorCreateRequest struct {
	DoctorName string               `json:"doctorName"`
	Address    string               `json:"address"`
	Location   *doctor.GeoJSONPoint `json:"location"`
	Image      string               `json:"image"`
	Specialty  string               `json:"specialty"`
	Contact    []doctor.Contact     `json:"contact"`
}
type doctorUpdateRequest struct {
	DoctorName *string              `json:"doctorName"`
	Address    *string              `json:"address"`
	Location   *doctor.GeoJSONPoint `json:"location"`
	Image      *string              `json:"image"`
	Specialty  *string              `json:"specialty"`
	Contact    *[]doctor.Contact    `json:"contact"`
}

func (h *Handler) createDoctor(w http.ResponseWriter, r *http.Request) {
	creator, ok := h.doctors.(doctor.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "doctor creation is not configured")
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
	var input doctorCreateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validDoctorCreate(input) {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	location := input.Location
	if location == nil {
		if point := h.geocodeAddress(ctx, input.Address); point != nil {
			location = &doctor.GeoJSONPoint{Type: point.Type, Coordinates: point.Coordinates}
		}
	}
	created, err := creator.Create(ctx, doctor.Doctor{DoctorName: strings.TrimSpace(input.DoctorName), Author: author, Address: strings.TrimSpace(input.Address), Location: location, Image: strings.TrimSpace(input.Image), Specialty: strings.TrimSpace(input.Specialty), Contact: input.Contact})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "message": "Doctor created successfully", "data": created})
}

func (h *Handler) updateDoctor(w http.ResponseWriter, r *http.Request) {
	updater, ok := h.doctors.(doctor.Updater)
	if !ok {
		writeError(w, http.StatusNotImplemented, "doctor update is not configured")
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
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/doctors/")
	if _, err := bson.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	var input doctorUpdateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validDoctorUpdate(input) {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	location := input.Location
	if location == nil && input.Address != nil {
		if point := h.geocodeAddress(ctx, *input.Address); point != nil {
			location = &doctor.GeoJSONPoint{Type: point.Type, Coordinates: point.Coordinates}
		}
	}
	updated, err := updater.Update(ctx, id, doctor.UpdatePatch{DoctorName: input.DoctorName, Address: input.Address, Location: location, Image: input.Image, Specialty: input.Specialty, Contact: input.Contact})
	if err != nil {
		if errors.Is(err, doctor.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Doctor not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Doctor updated successfully", "data": updated})
}

func (h *Handler) deleteDoctor(w http.ResponseWriter, r *http.Request) {
	deleter, ok := h.doctors.(doctor.Deleter)
	if !ok {
		writeError(w, http.StatusNotImplemented, "doctor deletion is not configured")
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
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/doctors/")
	if _, err := bson.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if _, err := deleter.Delete(ctx, id); err != nil {
		if errors.Is(err, doctor.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Doctor not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Doctor deleted successfully"})
}

func validDoctorCreate(input doctorCreateRequest) bool {
	return validDoctorText(input.DoctorName, 2, 100) && validDoctorText(input.Address, 1, 200) && validDoctorText(input.Image, 1, 500) && validDoctorText(input.Specialty, 1, 100)
}
func validDoctorUpdate(input doctorUpdateRequest) bool {
	if input.DoctorName != nil && !validDoctorText(*input.DoctorName, 2, 100) {
		return false
	}
	if input.Address != nil && !validDoctorText(*input.Address, 1, 200) {
		return false
	}
	if input.Image != nil && !validDoctorText(*input.Image, 1, 500) {
		return false
	}
	if input.Specialty != nil && !validDoctorText(*input.Specialty, 1, 100) {
		return false
	}
	return true
}
func validDoctorText(value string, min, max int) bool {
	n := len([]rune(strings.TrimSpace(value)))
	return n >= min && n <= max
}
