package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
)

type fakeRestaurantSearcher struct {
	fakeRepository
	query restaurant.SearchQuery
	items []restaurant.Restaurant
	total int
	err   error
}

func (f *fakeRestaurantSearcher) Search(_ context.Context, query restaurant.SearchQuery) ([]restaurant.Restaurant, int, error) {
	f.query = query
	return f.items, f.total, f.err
}

func TestRestaurantSearchFiltersAndPaginates(t *testing.T) {
	repo := &fakeRestaurantSearcher{items: []restaurant.Restaurant{{RestaurantName: "Vegan House"}}, total: 21}
	h := NewHandlerWithCatalogAndReview(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/search?q=vegan&cuisine=Mexican&page=2&limit=10&latitude=19.4&longitude=-99.1&radius=2500", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	if repo.query.Name != "vegan" || repo.query.Cuisine != "Mexican" || repo.query.Page != 2 || repo.query.Limit != 10 || repo.query.Location == nil || repo.query.Location.Coordinates != [2]float64{-99.1, 19.4} || repo.query.RadiusMeters != 2500 {
		t.Fatalf("query=%+v", repo.query)
	}
	var body struct {
		Pagination struct {
			CurrentPage int `json:"currentPage"`
			TotalItems  int `json:"totalItems"`
			TotalPages  int `json:"totalPages"`
		} `json:"pagination"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Pagination.CurrentPage != 2 || body.Pagination.TotalItems != 21 || body.Pagination.TotalPages != 3 {
		t.Fatalf("pagination=%+v", body.Pagination)
	}
}

func TestRestaurantSearchRejectsInvalidQuery(t *testing.T) {
	repo := &fakeRestaurantSearcher{}
	h := NewHandlerWithCatalogAndReview(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	for _, path := range []string{"/api/v1/restaurants/search", "/api/v1/restaurants/search?q=x&page=0", "/api/v1/restaurants/search?q=x&page=100001", "/api/v1/restaurants/search?cuisine=mexican&ignored=true"} {
		response := httptest.NewRecorder()
		h.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("%s status=%d, want 400", path, response.Code)
		}
	}
}

func TestRestaurantSearchRejectsIncompleteOrInvalidGeographicFilters(t *testing.T) {
	h := NewHandlerWithCatalogAndReview(&fakeRestaurantSearcher{}, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	for _, path := range []string{
		"/api/v1/restaurants/search?radius=1000",
		"/api/v1/restaurants/search?latitude=19.4",
		"/api/v1/restaurants/search?latitude=91&longitude=0",
		"/api/v1/restaurants/search?latitude=0&longitude=181",
	} {
		response := httptest.NewRecorder()
		h.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("%s status=%d, want 400", path, response.Code)
		}
	}
}
