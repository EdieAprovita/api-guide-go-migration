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

	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type reviewUpdateRequest struct {
	Rating            *int       `json:"rating"`
	Title             *string    `json:"title"`
	Content           *string    `json:"content"`
	VisitDate         *time.Time `json:"visitDate"`
	RecommendedDishes *[]string  `json:"recommendedDishes"`
	Tags              *[]string  `json:"tags"`
	present           map[string]bool
}

func (r *reviewUpdateRequest) UnmarshalJSON(data []byte) error {
	type plain reviewUpdateRequest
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
	*r = reviewUpdateRequest(value)
	r.present = make(map[string]bool, len(fields))
	for name := range fields {
		r.present[name] = true
	}
	return nil
}

func (h *Handler) updateReview(w http.ResponseWriter, r *http.Request) {
	updater, ok := h.reviews.(review.Updater)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "review update is not configured")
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

	id := strings.TrimPrefix(r.URL.Path, "/api/v1/reviews/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Review ID required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid review ID format")
		return
	}
	var input reviewUpdateRequest
	if err := decodeJSONBody(w, r, &input, 2048); err != nil || !validReviewUpdate(input) {
		writeError(w, http.StatusBadRequest, "invalid review fields")
		return
	}
	patch := review.UpdatePatch{
		Rating:            input.Rating,
		Title:             trimOptionalString(input.Title),
		Content:           trimOptionalString(input.Content),
		VisitDate:         input.VisitDate,
		VisitDateSet:      input.present["visitDate"],
		RecommendedDishes: trimOptionalStrings(input.RecommendedDishes),
		Tags:              trimOptionalStrings(input.Tags),
	}
	updated, err := updater.Update(ctx, id, author.Hex(), patch)
	if err != nil {
		switch {
		case errors.Is(err, review.ErrNotFound):
			writeError(w, http.StatusNotFound, "Review not found")
		case errors.Is(err, review.ErrForbidden):
			writeError(w, http.StatusForbidden, "Unauthorized to update this review")
		default:
			writeError(w, http.StatusInternalServerError, "Unable update review")
		}
		return
	}
	if h.cacheInvalidator != nil {
		_ = h.cacheInvalidator.InvalidateReviewEntity(ctx, updated.EntityType, updated.Entity.Hex(), updated.ID.Hex())
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": updated})
}

func validReviewUpdate(input reviewUpdateRequest) bool {
	if input.Rating != nil && (*input.Rating < 1 || *input.Rating > 5) {
		return false
	}
	if input.Title != nil {
		length := len([]rune(strings.TrimSpace(*input.Title)))
		if length < 5 || length > 100 {
			return false
		}
	}
	if input.Content != nil {
		length := len([]rune(strings.TrimSpace(*input.Content)))
		if length < 10 || length > 1000 {
			return false
		}
	}
	if input.VisitDate != nil && input.VisitDate.After(time.Now()) {
		return false
	}
	if input.RecommendedDishes != nil && !validReviewValues(*input.RecommendedDishes, 50) {
		return false
	}
	if input.Tags != nil && !validReviewValues(*input.Tags, 30) {
		return false
	}
	return true
}

func validReviewValues(values []string, maxLength int) bool {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || len([]rune(value)) > maxLength {
			return false
		}
	}
	return true
}

func trimOptionalString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

func trimOptionalStrings(value *[]string) *[]string {
	if value == nil {
		return nil
	}
	trimmed := make([]string, 0, len(*value))
	for _, item := range *value {
		trimmed = append(trimmed, strings.TrimSpace(item))
	}
	return &trimmed
}
