package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type restaurantReviewCreateRequest struct {
	Rating            int        `json:"rating"`
	Title             string     `json:"title"`
	Content           string     `json:"content"`
	VisitDate         *time.Time `json:"visitDate"`
	RecommendedDishes []string   `json:"recommendedDishes"`
	Tags              []string   `json:"tags"`
}

func (r *restaurantReviewCreateRequest) UnmarshalJSON(data []byte) error {
	type plain restaurantReviewCreateRequest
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
	for _, name := range []string{"visitDate", "recommendedDishes", "tags"} {
		if raw, ok := fields[name]; ok && bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return errors.New(name + " cannot be null")
		}
	}
	*r = restaurantReviewCreateRequest(value)
	return nil
}

func (h *Handler) createRestaurantReview(w http.ResponseWriter, r *http.Request) {
	creator, ok := h.reviews.(review.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "restaurant review creation is not configured")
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

	restaurantID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/restaurants/"), "/reviews")
	if restaurantID == "" || strings.Contains(restaurantID, "/") {
		writeError(w, http.StatusBadRequest, "Restaurant ID is required")
		return
	}
	entityID, err := objectid.ObjectIDFromHex(restaurantID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if h.restaurants == nil {
		writeError(w, http.StatusNotImplemented, "restaurant repository is not configured")
		return
	}
	if _, err := h.restaurants.FindByID(ctx, restaurantID); err != nil {
		if errors.Is(err, restaurant.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Restaurant not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch restaurant")
		return
	}

	var input restaurantReviewCreateRequest
	if err := decodeJSONBody(w, r, &input, 2048); err != nil || !validRestaurantReviewCreate(input) {
		writeError(w, http.StatusBadRequest, "invalid review fields")
		return
	}
	item := review.Review{
		Rating:            input.Rating,
		Title:             strings.TrimSpace(input.Title),
		Content:           strings.TrimSpace(input.Content),
		VisitDate:         input.VisitDate,
		RecommendedDishes: trimReviewValues(input.RecommendedDishes),
		Tags:              trimReviewValues(input.Tags),
		Author:            author,
		EntityType:        "Restaurant",
		Entity:            entityID,
		Restaurant:        &entityID,
	}
	created, err := creator.Create(ctx, item)
	if err != nil {
		if errors.Is(err, review.ErrConflict) {
			writeError(w, http.StatusConflict, "User has already reviewed this restaurant")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable create review")
		return
	}
	if h.cacheInvalidator != nil {
		_ = h.cacheInvalidator.InvalidateReviewEntity(ctx, created.EntityType, restaurantID, created.ID.Hex())
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "data": created})
}

func validRestaurantReviewCreate(input restaurantReviewCreateRequest) bool {
	if input.Rating < 1 || input.Rating > 5 {
		return false
	}
	if titleLength := len([]rune(strings.TrimSpace(input.Title))); titleLength < 5 || titleLength > 100 {
		return false
	}
	if contentLength := len([]rune(strings.TrimSpace(input.Content))); contentLength < 10 || contentLength > 1000 {
		return false
	}
	if input.VisitDate != nil && input.VisitDate.After(time.Now()) {
		return false
	}
	for _, value := range input.RecommendedDishes {
		value = strings.TrimSpace(value)
		if value == "" || len([]rune(value)) > 50 {
			return false
		}
	}
	for _, value := range input.Tags {
		value = strings.TrimSpace(value)
		if value == "" || len([]rune(value)) > 30 {
			return false
		}
	}
	return true
}

func trimReviewValues(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, strings.TrimSpace(value))
	}
	return result
}
