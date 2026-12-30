package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type restaurantUpdateRequest struct {
	RestaurantName *string                  `json:"restaurantName"`
	Address        *string                  `json:"address"`
	Location       *restaurant.GeoJSONPoint `json:"location"`
	Contact        *[]restaurant.Contact    `json:"contact"`
	Cuisine        *[]string                `json:"cuisine"`
	Budget         *string                  `json:"budget"`
	Rating         *float64                 `json:"rating"`
}

func (r *restaurantUpdateRequest) UnmarshalJSON(data []byte) error {
	type plain restaurantUpdateRequest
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
	*r = restaurantUpdateRequest(value)
	return nil
}

func (h *Handler) updateRestaurant(w http.ResponseWriter, r *http.Request) {
	updater, ok := h.restaurants.(restaurant.Updater)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "restaurant update is not configured")
		return
	}
	if r.Method != http.MethodPut {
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
	if claims.Role != "admin" {
		writeError(w, http.StatusForbidden, "Admin access required")
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/v1/restaurants/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Restaurant ID required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	var input restaurantUpdateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validRestaurantUpdate(input) {
		writeError(w, http.StatusBadRequest, "invalid restaurant fields")
		return
	}
	location := input.Location
	if location == nil && input.Address != nil {
		if point := h.geocodeAddress(ctx, *input.Address); point != nil {
			location = &restaurant.GeoJSONPoint{Type: point.Type, Coordinates: point.Coordinates}
		}
	}
	updated, err := updater.Update(ctx, id, restaurant.UpdatePatch{
		RestaurantName: trimOptionalString(input.RestaurantName),
		Address:        trimOptionalString(input.Address),
		Location:       location,
		Contact:        input.Contact,
		Cuisine:        trimOptionalStrings(input.Cuisine),
		Budget:         trimOptionalString(input.Budget),
		Rating:         input.Rating,
	})
	if err != nil {
		switch {
		case errors.Is(err, restaurant.ErrNotFound):
			writeError(w, http.StatusNotFound, "Restaurant not found")
		case errors.Is(err, restaurant.ErrConflict):
			writeError(w, http.StatusConflict, "Restaurant already exists")
		default:
			writeError(w, http.StatusInternalServerError, "Unable update restaurant")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Restaurant updated successfully", "data": updated})
}

func validRestaurantUpdate(input restaurantUpdateRequest) bool {
	if input.RestaurantName != nil {
		length := len([]rune(strings.TrimSpace(*input.RestaurantName)))
		if length < 2 || length > 100 {
			return false
		}
	}
	if input.Address != nil {
		length := len([]rune(strings.TrimSpace(*input.Address)))
		if length == 0 || length > 200 {
			return false
		}
	}
	if input.Location != nil {
		point := input.Location
		if point.Type != "Point" || point.Coordinates[0] < -180 || point.Coordinates[0] > 180 || point.Coordinates[1] < -90 || point.Coordinates[1] > 90 {
			return false
		}
	}
	if input.Cuisine != nil {
		if len(*input.Cuisine) == 0 {
			return false
		}
		for _, value := range *input.Cuisine {
			if strings.TrimSpace(value) == "" {
				return false
			}
		}
	}
	if input.Budget != nil && *input.Budget != "$" && *input.Budget != "$$" && *input.Budget != "$$$" && *input.Budget != "$$$$" {
		return false
	}
	return input.Rating == nil || (*input.Rating >= 0 && *input.Rating <= 5)
}
