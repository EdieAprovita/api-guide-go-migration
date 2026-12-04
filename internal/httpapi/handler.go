package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Handler struct {
	restaurants restaurant.Repository
}

const dependencyTimeout = 5 * time.Second

func NewHandler(restaurants restaurant.Repository) http.Handler {
	h := &Handler{restaurants: restaurants}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.health)
	mux.HandleFunc("/health/ready", h.ready)
	mux.HandleFunc("/api/v1/restaurants/", h.restaurantByID)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	if err := h.restaurants.Ready(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "service unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
}

func (h *Handler) restaurantByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/restaurants/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Restaurant ID is required")
		return
	}
	if _, err := bson.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.restaurants.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, restaurant.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Restaurant not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to fetch restaurant")
		return
	}
	body, err := json.Marshal(map[string]any{
		"success": true,
		"message": "Restaurant fetched successfully",
		"data":    item,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to encode response")
		return
	}
	etagBytes := sha256.Sum256(body)
	etag := fmt.Sprintf("\"%s\"", hex.EncodeToString(etagBytes[:]))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=60")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"success": false, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
