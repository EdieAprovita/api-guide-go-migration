package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeRepository struct {
	item     restaurant.Restaurant
	findErr  error
	readyErr error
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
	NewHandler(fakeRepository{readyErr: errors.New("mongo down")}).ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", res.Code)
	}
}

func TestRestaurantByID(t *testing.T) {
	id := bson.NewObjectID()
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

func TestRestaurantByIDValidationAndNotFound(t *testing.T) {
	h := NewHandler(fakeRepository{})
	for _, test := range []struct {
		path   string
		status int
	}{
		{"/api/v1/restaurants/nope", http.StatusBadRequest},
		{"/api/v1/restaurants/" + bson.NewObjectID().Hex(), http.StatusNotFound},
	} {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
		if res.Code != test.status {
			t.Errorf("%s status = %d, want %d", test.path, res.Code, test.status)
		}
	}
}

func TestRestaurantByIDNotModified(t *testing.T) {
	id := bson.NewObjectID()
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
