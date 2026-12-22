package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/market"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type marketCreateRequest struct {
	MarketName string               `json:"marketName"`
	Address    string               `json:"address"`
	Location   *market.GeoJSONPoint `json:"location"`
	Image      string               `json:"image"`
	TypeMarket string               `json:"typeMarket"`
}
type marketUpdateRequest struct {
	MarketName *string              `json:"marketName"`
	Address    *string              `json:"address"`
	Location   *market.GeoJSONPoint `json:"location"`
	Image      *string              `json:"image"`
	TypeMarket *string              `json:"typeMarket"`
}

func (h *Handler) createMarket(w http.ResponseWriter, r *http.Request) {
	creator, ok := h.markets.(market.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "market creation is not configured")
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
	var input marketCreateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validMarketCreate(input) {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	location := input.Location
	if location == nil {
		if point := h.geocodeAddress(ctx, input.Address); point != nil {
			location = &market.GeoJSONPoint{Type: point.Type, Coordinates: point.Coordinates}
		}
	}
	created, err := creator.Create(ctx, market.Market{MarketName: strings.TrimSpace(input.MarketName), Author: author, Address: strings.TrimSpace(input.Address), Location: location, Image: strings.TrimSpace(input.Image), TypeMarket: strings.TrimSpace(input.TypeMarket)})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "message": "Market created successfully", "data": created})
}

func (h *Handler) updateMarket(w http.ResponseWriter, r *http.Request) {
	updater, ok := h.markets.(market.Updater)
	if !ok {
		writeError(w, http.StatusNotImplemented, "market update is not configured")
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
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/markets/")
	if _, err := bson.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	var input marketUpdateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validMarketUpdate(input) {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	location := input.Location
	if location == nil && input.Address != nil {
		if point := h.geocodeAddress(ctx, *input.Address); point != nil {
			location = &market.GeoJSONPoint{Type: point.Type, Coordinates: point.Coordinates}
		}
	}
	updated, err := updater.Update(ctx, id, market.UpdatePatch{MarketName: input.MarketName, Address: input.Address, Location: location, Image: input.Image, TypeMarket: input.TypeMarket})
	if err != nil {
		if errors.Is(err, market.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Market not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Market updated successfully", "data": updated})
}

func (h *Handler) deleteMarket(w http.ResponseWriter, r *http.Request) {
	deleter, ok := h.markets.(market.Deleter)
	if !ok {
		writeError(w, http.StatusNotImplemented, "market deletion is not configured")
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
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/markets/")
	if _, err := bson.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if _, err := deleter.Delete(ctx, id); err != nil {
		if errors.Is(err, market.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Market not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Market deleted successfully"})
}

func validMarketCreate(input marketCreateRequest) bool {
	return validMarketText(input.MarketName, 2, 100) && validMarketText(input.Address, 1, 200) && validMarketText(input.Image, 1, 500) && validMarketText(input.TypeMarket, 1, 100)
}
func validMarketUpdate(input marketUpdateRequest) bool {
	if input.MarketName != nil && !validMarketText(*input.MarketName, 2, 100) {
		return false
	}
	if input.Address != nil && !validMarketText(*input.Address, 1, 200) {
		return false
	}
	if input.Image != nil && !validMarketText(*input.Image, 1, 500) {
		return false
	}
	if input.TypeMarket != nil && !validMarketText(*input.TypeMarket, 1, 100) {
		return false
	}
	return true
}
func validMarketText(value string, min, max int) bool {
	n := len([]rune(strings.TrimSpace(value)))
	return n >= min && n <= max
}
