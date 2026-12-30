package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/saved"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

const savedRestaurantsPath = "/api/v1/saved/restaurants"

func WithSavedRestaurants(next http.Handler, repository saved.Repository, restaurants restaurant.Repository, users user.Repository, authService *auth.Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != savedRestaurantsPath && !strings.HasPrefix(r.URL.Path, savedRestaurantsPath+"/") {
			next.ServeHTTP(w, r)
			return
		}
		if repository == nil || restaurants == nil || users == nil || authService == nil || !authService.Enabled() {
			writeError(w, http.StatusNotImplemented, "saved restaurants are not configured")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
		defer cancel()
		claims, err := authService.VerifyAccess(ctx, requestToken(r))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		userID, err := objectid.ObjectIDFromHex(claims.UserID)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid user token")
			return
		}
		current, err := users.FindByID(ctx, claims.UserID)
		if err != nil || !current.IsActive || current.IsDeleted {
			writeError(w, http.StatusUnauthorized, "user account is inactive")
			return
		}
		remainder := strings.TrimPrefix(r.URL.Path, savedRestaurantsPath)
		if remainder == "" && r.Method == http.MethodGet {
			items, err := repository.ListRestaurants(ctx, userID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "unable to fetch saved restaurants")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": items})
			return
		}
		if remainder == "" && r.Method == http.MethodPost {
			var input struct {
				RestaurantID string `json:"restaurantId"`
			}
			if err := decodeJSONBody(w, r, &input, 256); err != nil {
				writeError(w, http.StatusBadRequest, "invalid restaurant id")
				return
			}
			restaurantID, err := objectid.ObjectIDFromHex(input.RestaurantID)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid restaurant id")
				return
			}
			if _, err := restaurants.FindByID(ctx, restaurantID.Hex()); err != nil {
				if errors.Is(err, restaurant.ErrNotFound) {
					writeError(w, http.StatusNotFound, "restaurant not found")
				} else {
					writeError(w, http.StatusInternalServerError, "unable to validate restaurant")
				}
				return
			}
			created, err := repository.SaveRestaurant(ctx, userID, restaurantID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "unable to save restaurant")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"success": true, "created": created})
			return
		}
		if r.Method == http.MethodDelete && strings.Count(strings.Trim(remainder, "/"), "/") == 0 && strings.Trim(remainder, "/") != "" {
			restaurantID, err := objectid.ObjectIDFromHex(strings.Trim(remainder, "/"))
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid restaurant id")
				return
			}
			if err := repository.RemoveRestaurant(ctx, userID, restaurantID); err != nil {
				writeError(w, http.StatusInternalServerError, "unable to remove saved restaurant")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"success": true})
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodPost && r.Method != http.MethodDelete {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeError(w, http.StatusNotFound, "saved restaurant route not found")
	})
}
