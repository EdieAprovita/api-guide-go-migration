package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/review"
)

type fakeRepository struct {
	item     restaurant.Restaurant
	findErr  error
	readyErr error
	items    []restaurant.Restaurant
	listErr  error
}

func TestRestaurantDetailUsesReviewCollectionSummary(t *testing.T) {
	id := objectid.NewObjectID()
	h := NewHandlerWithCatalogAndReview(fakeRepository{item: restaurant.Restaurant{ID: id, Rating: 2, NumReviews: 9}}, nil, nil, nil, nil, nil, nil, nil, nil, fakeReviewRepository{stats: review.Stats{TotalReviews: 3, AverageRating: 4.5, RatingDistribution: map[string]int{"1": 0, "2": 0, "3": 0, "4": 1, "5": 2}}})
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/"+id.Hex(), nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var body struct {
		Data restaurant.Restaurant `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Data.Rating != 4.5 || body.Data.NumReviews != 3 {
		t.Fatalf("summary rating=%v reviews=%d", body.Data.Rating, body.Data.NumReviews)
	}
}

func (f fakeRepository) FindByID(_ context.Context, _ string) (restaurant.Restaurant, error) {
	if f.findErr != nil {
		return restaurant.Restaurant{}, f.findErr
	}
	if f.item.ID.IsZero() {
		return restaurant.Restaurant{}, restaurant.ErrNotFound
	}
	return f.item, nil
}
func (f fakeRepository) Ready(context.Context) error { return f.readyErr }

func (f fakeRepository) List(context.Context) ([]restaurant.Restaurant, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.items, nil
}

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	res := httptest.NewRecorder()
	NewHandler(fakeRepository{}).ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d", res.Code)
	}
}

func TestReadinessFailure(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	res := httptest.NewRecorder()
	NewHandler(fakeRepository{readyErr: errors.New("postgres unavailable")}).ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", res.Code)
	}
}

func TestConfiguredPostgresHealthDependency(t *testing.T) {
	handler := WithHealthDependency(NewHandler(fakeRepository{}), "postgres", func(context.Context) error {
		return errors.New("postgres unavailable")
	})
	ready := httptest.NewRecorder()
	handler.ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if ready.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness status = %d, want %d", ready.Code, http.StatusServiceUnavailable)
	}
	deep := httptest.NewRecorder()
	handler.ServeHTTP(deep, httptest.NewRequest(http.MethodGet, "/health/deep", nil))
	if deep.Code != http.StatusServiceUnavailable {
		t.Fatalf("deep health status = %d, want %d", deep.Code, http.StatusServiceUnavailable)
	}
	var body struct {
		Services map[string]bool `json:"services"`
	}
	if err := json.NewDecoder(deep.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Services["postgres"] {
		t.Fatal("deep health reported unavailable PostgreSQL as healthy")
	}
}

func TestDeepHealthHealthy(t *testing.T) {
	res := httptest.NewRecorder()
	NewHandler(fakeRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/health/deep", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	if got := res.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content type = %q, want application/json", got)
	}
	var body struct {
		Status   string          `json:"status"`
		Uptime   string          `json:"uptime"`
		Services map[string]bool `json:"services"`
		Memory   struct {
			RSS       string `json:"rss"`
			HeapUsed  string `json:"heapUsed"`
			HeapTotal string `json:"heapTotal"`
		} `json:"memory"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "healthy" || !body.Services["postgres"] {
		t.Fatalf("unexpected health body: %+v", body)
	}
	if !strings.HasSuffix(body.Uptime, " minutes") || !strings.HasSuffix(body.Memory.RSS, "MB") || !strings.HasSuffix(body.Memory.HeapUsed, "MB") || !strings.HasSuffix(body.Memory.HeapTotal, "MB") {
		t.Fatalf("unexpected health metrics: %+v", body)
	}
}

func TestDeepHealthDegradedWhenPostgresUnavailable(t *testing.T) {
	res := httptest.NewRecorder()
	NewHandler(fakeRepository{readyErr: errors.New("postgres unavailable")}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/health/deep", nil))
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusServiceUnavailable)
	}
	var body struct {
		Status   string          `json:"status"`
		Services map[string]bool `json:"services"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "degraded" || body.Services["postgres"] {
		t.Fatalf("unexpected degraded health body: %+v", body)
	}
}

func TestRestaurantByID(t *testing.T) {
	id := objectid.NewObjectID()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/"+id.Hex(), nil)
	res := httptest.NewRecorder()
	NewHandler(fakeRepository{item: restaurant.Restaurant{ID: id, RestaurantName: "Verde"}}).ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d", res.Code)
	}
	if res.Header().Get("ETag") == "" {
		t.Fatal("missing ETag")
	}
}

func TestRestaurantList(t *testing.T) {
	id := objectid.NewObjectID()
	h := NewHandler(fakeRepository{items: []restaurant.Restaurant{{ID: id, RestaurantName: "Verde"}}})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/restaurants", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	if got := res.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content type = %q, want application/json", got)
	}
	var body struct {
		Success bool                    `json:"success"`
		Message string                  `json:"message"`
		Data    []restaurant.Restaurant `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !body.Success || body.Message != "Restaurants fetched successfully" || len(body.Data) != 1 || body.Data[0].ID != id {
		t.Fatalf("unexpected list response: %+v", body)
	}
}

func TestRestaurantListDependencyFailure(t *testing.T) {
	h := NewHandler(fakeRepository{listErr: errors.New("postgres down")})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/restaurants", nil))
	if res.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusNotFound)
	}
}

func TestRestaurantListEmptyReturnsArray(t *testing.T) {
	res := httptest.NewRecorder()
	NewHandler(fakeRepository{items: []restaurant.Restaurant{}}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/restaurants", nil))
	var body struct {
		Data []restaurant.Restaurant `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Data == nil {
		t.Fatal("data must be an empty array, not null")
	}
}

func TestRestaurantListRejectsInvalidQuery(t *testing.T) {
	h := NewHandler(fakeRepository{items: []restaurant.Restaurant{}})
	for _, path := range []string{
		"/api/v1/restaurants?latitude=19.4",
		"/api/v1/restaurants?latitude=91&longitude=-99",
		"/api/v1/restaurants?radius=0",
		"/api/v1/restaurants?radius=",
		"/api/v1/restaurants?limit=101",
		"/api/v1/restaurants?limit=10&limit=20",
	} {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != http.StatusBadRequest {
			t.Errorf("%s status = %d, want %d", path, res.Code, http.StatusBadRequest)
		}
	}
}

func TestRestaurantByIDValidationAndNotFound(t *testing.T) {
	h := NewHandler(fakeRepository{})
	for _, test := range []struct {
		path   string
		status int
	}{
		{"/api/v1/restaurants/nope", http.StatusBadRequest},
		{"/api/v1/restaurants/" + objectid.NewObjectID().Hex(), http.StatusNotFound},
	} {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
		if res.Code != test.status {
			t.Errorf("%s status = %d, want %d", test.path, res.Code, test.status)
		}
	}
}

func TestRestaurantByIDNotModified(t *testing.T) {
	id := objectid.NewObjectID()
	h := NewHandler(fakeRepository{item: restaurant.Restaurant{ID: id, RestaurantName: "Verde"}})
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/"+id.Hex(), nil))
	second := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/"+id.Hex(), nil)
	req.Header.Set("If-None-Match", first.Header().Get("ETag"))
	h.ServeHTTP(second, req)
	if second.Code != http.StatusNotModified {
		t.Fatalf("status = %d", second.Code)
	}
}
