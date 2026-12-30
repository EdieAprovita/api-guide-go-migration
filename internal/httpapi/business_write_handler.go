package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type businessCreateRequest struct {
	NamePlace    string                 `json:"namePlace"`
	Name         string                 `json:"name"`
	Address      string                 `json:"address"`
	Location     *business.GeoJSONPoint `json:"location"`
	Image        string                 `json:"image"`
	Contact      []business.Contact     `json:"contact"`
	Budget       float64                `json:"budget"`
	TypeBusiness string                 `json:"typeBusiness"`
	Category     string                 `json:"category"`
	Hours        []business.Hours       `json:"hours"`
}

func (h *Handler) createBusiness(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	creator, ok := h.businesses.(business.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "business creation is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	claims, err := h.authService.VerifyAccess(ctx, requestToken(r))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized access route")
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
		writeError(w, http.StatusInternalServerError, "Unable to load current user")
		return
	}
	if current.IsDeleted || !current.IsActive {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	var input businessCreateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validBusinessCreate(input) {
		writeError(w, http.StatusBadRequest, "invalid business fields")
		return
	}
	location := input.Location
	if location == nil {
		if point := h.geocodeAddress(ctx, input.Address); point != nil {
			location = &business.GeoJSONPoint{Type: point.Type, Coordinates: point.Coordinates}
		}
	}
	name := strings.TrimSpace(input.NamePlace)
	if name == "" {
		name = strings.TrimSpace(input.Name)
	}
	typeBusiness := strings.TrimSpace(input.TypeBusiness)
	if typeBusiness == "" {
		typeBusiness = strings.TrimSpace(input.Category)
	}
	item := business.Business{NamePlace: name, Author: author, Address: strings.TrimSpace(input.Address), Location: location, Image: strings.TrimSpace(input.Image), Contact: input.Contact, Budget: input.Budget, TypeBusiness: typeBusiness, Hours: input.Hours, Reviews: []objectid.ObjectID{}}
	created, err := creator.Create(ctx, item)
	if err != nil {
		if errors.Is(err, business.ErrConflict) {
			writeError(w, http.StatusConflict, "Business already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable create business")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "message": "Business created successfully", "data": created})
}

func validBusinessCreate(input businessCreateRequest) bool {
	name := input.NamePlace
	if strings.TrimSpace(name) == "" {
		name = input.Name
	}
	nameLength := len([]rune(strings.TrimSpace(name)))
	if nameLength < 2 || nameLength > 100 {
		return false
	}
	addressLength := len([]rune(strings.TrimSpace(input.Address)))
	if addressLength == 0 || addressLength > 200 {
		return false
	}
	if strings.TrimSpace(input.Image) == "" || input.Hours == nil {
		return false
	}
	if strings.TrimSpace(input.TypeBusiness) == "" && strings.TrimSpace(input.Category) == "" {
		return false
	}
	if input.Location != nil && (input.Location.Type != "Point" || input.Location.Coordinates[0] < -180 || input.Location.Coordinates[0] > 180 || input.Location.Coordinates[1] < -90 || input.Location.Coordinates[1] > 90) {
		return false
	}
	return true
}
