package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type restaurantCreateRequest struct {
	RestaurantName string                   `json:"restaurantName"`
	Address        string                   `json:"address"`
	Location       *restaurant.GeoJSONPoint `json:"location"`
	Contact        []restaurant.Contact     `json:"contact"`
	Cuisine        []string                 `json:"cuisine"`
	Budget         string                   `json:"budget"`
	Rating         float64                  `json:"rating"`
	Author         string                   `json:"author"`
}

func (h *Handler) createRestaurant(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h.listRestaurants(w, r)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	creator, ok := h.restaurants.(restaurant.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "restaurant creation is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	claims, err := h.authService.VerifyAccess(ctx, requestToken(r))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized to access this route")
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
		writeError(w, http.StatusInternalServerError, "Unable to load user")
		return
	}
	if current.IsDeleted || !current.IsActive {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	var input restaurantCreateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validRestaurantCreate(input) {
		writeError(w, http.StatusBadRequest, "invalid restaurant fields")
		return
	}
	location := input.Location
	if location == nil {
		if point := h.geocodeAddress(ctx, input.Address); point != nil {
			location = &restaurant.GeoJSONPoint{Type: point.Type, Coordinates: point.Coordinates}
		}
	}
	item := restaurant.Restaurant{
		RestaurantName: strings.TrimSpace(input.RestaurantName),
		Address:        strings.TrimSpace(input.Address),
		Location:       location,
		Contact:        input.Contact,
		Cuisine:        trimCuisine(input.Cuisine),
		Budget:         input.Budget,
		Rating:         input.Rating,
		Author:         author,
	}
	created, err := creator.Create(ctx, item)
	if err != nil {
		if err == restaurant.ErrConflict {
			writeError(w, http.StatusConflict, "Restaurant already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to create restaurant")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "message": "Restaurant created successfully", "data": created})
}

func (h *Handler) listRestaurants(w http.ResponseWriter, r *http.Request) {
	if !validRestaurantListQuery(r) {
		writeError(w, http.StatusBadRequest, "invalid restaurant query")
		return
	}
	lister, ok := h.restaurants.(restaurant.Lister)
	if !ok {
		writeError(w, http.StatusNotImplemented, "restaurant listing is not configured")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	items, err := lister.List(ctx)
	if err != nil {
		// Preserve Express' legacy 404 for collection-service failures.
		writeError(w, http.StatusNotFound, "Unable fetch restaurants")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Restaurants fetched successfully",
		"data":    items,
	})
}

func (h *Handler) searchRestaurants(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	query := r.URL.Query()
	if !validRestaurantSearchQuery(query) {
		writeError(w, http.StatusBadRequest, "invalid restaurant search query")
		return
	}
	searcher, ok := h.restaurants.(restaurant.Searcher)
	if !ok {
		writeError(w, http.StatusNotImplemented, "restaurant search is not configured")
		return
	}
	page, limit := 1, 10
	if query.Has("page") {
		page, _ = strconv.Atoi(query.Get("page"))
	}
	if query.Has("limit") {
		limit, _ = strconv.Atoi(query.Get("limit"))
	}
	var location *restaurant.GeoJSONPoint
	radiusMeters := 5000.0
	if query.Has("latitude") {
		latitude, _ := strconv.ParseFloat(query.Get("latitude"), 64)
		longitude, _ := strconv.ParseFloat(query.Get("longitude"), 64)
		location = &restaurant.GeoJSONPoint{Type: "Point", Coordinates: [2]float64{longitude, latitude}}
		if query.Has("radius") {
			radiusMeters, _ = strconv.ParseFloat(query.Get("radius"), 64)
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	items, total, err := searcher.Search(ctx, restaurant.SearchQuery{Name: strings.TrimSpace(query.Get("q")), Cuisine: strings.TrimSpace(query.Get("cuisine")), Page: page, Limit: limit, Location: location, RadiusMeters: radiusMeters})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to search restaurants")
		return
	}
	pages := 0
	if total > 0 {
		pages = (total + limit - 1) / limit
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success":    true,
		"message":    "Restaurants searched successfully",
		"data":       items,
		"pagination": map[string]int{"currentPage": page, "itemsPerPage": limit, "totalItems": total, "totalPages": pages},
	})
}

func validRestaurantSearchQuery(query url.Values) bool {
	for key, values := range query {
		if (key != "q" && key != "cuisine" && key != "page" && key != "limit" && key != "latitude" && key != "longitude" && key != "radius") || len(values) != 1 || strings.TrimSpace(values[0]) == "" {
			return false
		}
	}
	if strings.TrimSpace(query.Get("q")) == "" && strings.TrimSpace(query.Get("cuisine")) == "" {
		if !query.Has("latitude") || !query.Has("longitude") {
			return false
		}
	}
	if value := query.Get("q"); len([]rune(strings.TrimSpace(value))) > 100 {
		return false
	}
	if value := query.Get("cuisine"); len([]rune(strings.TrimSpace(value))) > 50 {
		return false
	}
	if value := query.Get("page"); value != "" && !validInt(value, 1, 100000) {
		return false
	}
	if value := query.Get("limit"); value != "" && !validInt(value, 1, 100) {
		return false
	}
	if query.Has("latitude") != query.Has("longitude") || (query.Has("radius") && !query.Has("latitude")) {
		return false
	}
	if query.Has("latitude") && (!validFloat(query.Get("latitude"), -90, 90) || !validFloat(query.Get("longitude"), -180, 180)) {
		return false
	}
	if query.Has("radius") && !validFloat(query.Get("radius"), 1, 50000) {
		return false
	}
	return true
}

func validRestaurantListQuery(r *http.Request) bool {
	query := r.URL.Query()
	for key := range query {
		if key != "latitude" && key != "longitude" && key != "radius" && key != "page" && key != "limit" {
			return false
		}
		if len(query[key]) != 1 {
			return false
		}
	}
	latitude, hasLatitude := query["latitude"]
	longitude, hasLongitude := query["longitude"]
	if hasLatitude != hasLongitude {
		return false
	}
	if _, hasRadius := query["radius"]; hasRadius && !hasLatitude {
		return false
	}
	if hasLatitude && (!validFloat(latitude[0], -90, 90) || !validFloat(longitude[0], -180, 180)) {
		return false
	}
	if radius, ok := query["radius"]; ok && !validFloat(radius[0], 1, 50000) {
		return false
	}
	if page, ok := query["page"]; ok && !validInt(page[0], 1, 0) {
		return false
	}
	if limit, ok := query["limit"]; ok && !validInt(limit[0], 1, 100) {
		return false
	}
	return true
}

func validFloat(value string, min, max float64) bool {
	parsed, err := strconv.ParseFloat(value, 64)
	return err == nil && parsed >= min && parsed <= max
}

func validInt(value string, min, max int) bool {
	parsed, err := strconv.Atoi(value)
	return err == nil && parsed >= min && (max == 0 || parsed <= max)
}

func validRestaurantCreate(input restaurantCreateRequest) bool {
	nameLength := len([]rune(strings.TrimSpace(input.RestaurantName)))
	addressLength := len([]rune(strings.TrimSpace(input.Address)))
	if nameLength < 2 || nameLength > 100 || addressLength == 0 || addressLength > 200 || len(input.Cuisine) == 0 || input.Rating < 0 || input.Rating > 5 {
		return false
	}
	if input.Budget != "" && input.Budget != "$" && input.Budget != "$$" && input.Budget != "$$$" && input.Budget != "$$$$" {
		return false
	}
	for _, cuisine := range input.Cuisine {
		if strings.TrimSpace(cuisine) == "" {
			return false
		}
	}
	if input.Location != nil {
		if input.Location.Type != "Point" || input.Location.Coordinates[0] < -180 || input.Location.Coordinates[0] > 180 || input.Location.Coordinates[1] < -90 || input.Location.Coordinates[1] > 90 {
			return false
		}
	}
	return true
}

func trimCuisine(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, strings.TrimSpace(value))
	}
	return result
}
