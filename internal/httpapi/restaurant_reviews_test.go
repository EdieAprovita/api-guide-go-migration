package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/review"
)

type restaurantReviewsRestaurantRepository struct {
	item    restaurant.Restaurant
	findErr error
}

type restaurantReviewsReviewRepository struct {
	listErr error
	page    int
	limit   int
	rating  *int
	sort    string
}

func (f *restaurantReviewsRestaurantRepository) FindByID(context.Context, string) (restaurant.Restaurant, error) {
	if f.findErr != nil {
		return restaurant.Restaurant{}, f.findErr
	}
	if f.item.ID.IsZero() {
		return restaurant.Restaurant{}, restaurant.ErrNotFound
	}
	return f.item, nil
}

func (f *restaurantReviewsRestaurantRepository) Ready(context.Context) error { return nil }

func (f *restaurantReviewsReviewRepository) FindByID(context.Context, string) (review.Review, error) {
	return review.Review{}, review.ErrNotFound
}

func (f *restaurantReviewsReviewRepository) Ready(context.Context) error { return nil }

func (f *restaurantReviewsReviewRepository) GetStats(context.Context, string, string) (review.Stats, error) {
	return review.Stats{}, nil
}

func (f *restaurantReviewsReviewRepository) ListByEntity(_ context.Context, _ string, _ string, page, limit int, rating *int, sort string) (review.ListResult, error) {
	f.page, f.limit, f.rating, f.sort = page, limit, rating, sort
	if f.listErr != nil {
		return review.ListResult{}, f.listErr
	}
	return review.ListResult{Data: []review.Review{}, Pagination: review.Pagination{
		CurrentPage: page, TotalPages: 1, TotalItems: 0, ItemsPerPage: limit,
	}}, nil
}

func TestRestaurantReviews(t *testing.T) {
	id := objectid.NewObjectID()
	restaurantRepo := &restaurantReviewsRestaurantRepository{item: restaurant.Restaurant{ID: id, RestaurantName: "Verde"}}
	reviewRepo := &restaurantReviewsReviewRepository{}
	h := NewHandlerWithCatalogAndReview(restaurantRepo, nil, nil, nil, nil, nil, nil, nil, nil, reviewRepo)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/"+id.Hex()+"/reviews?page=2&limit=5&rating=4&sort=-rating", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	if reviewRepo.page != 2 || reviewRepo.limit != 5 || reviewRepo.rating == nil || *reviewRepo.rating != 4 || reviewRepo.sort != "-rating" {
		t.Fatalf("query forwarded incorrectly: page=%d limit=%d rating=%v sort=%q", reviewRepo.page, reviewRepo.limit, reviewRepo.rating, reviewRepo.sort)
	}
}

func TestRestaurantReviewsValidationAndNotFound(t *testing.T) {
	id := objectid.NewObjectID()
	cases := []struct {
		name string
		path string
		err  error
		want int
	}{
		{name: "invalid id", path: "/api/v1/restaurants/nope/reviews", want: http.StatusBadRequest},
		{name: "missing restaurant", path: "/api/v1/restaurants/" + id.Hex() + "/reviews", err: restaurant.ErrNotFound, want: http.StatusNotFound},
		{name: "dependency failure", path: "/api/v1/restaurants/" + id.Hex() + "/reviews", err: errors.New("down"), want: http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			restaurantRepo := &restaurantReviewsRestaurantRepository{item: restaurant.Restaurant{ID: id}, findErr: tc.err}
			h := NewHandlerWithCatalogAndReview(restaurantRepo, nil, nil, nil, nil, nil, nil, nil, nil, &restaurantReviewsReviewRepository{})
			res := httptest.NewRecorder()
			h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d", res.Code, tc.want)
			}
		})
	}
}

var _ review.ListRepository = (*restaurantReviewsReviewRepository)(nil)
