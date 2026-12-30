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

type restaurantStatsReviewRepository struct {
	err error
}

func (f restaurantStatsReviewRepository) FindByID(context.Context, string) (review.Review, error) {
	return review.Review{}, review.ErrNotFound
}

func (f restaurantStatsReviewRepository) Ready(context.Context) error { return nil }

func (f restaurantStatsReviewRepository) GetStats(context.Context, string, string) (review.Stats, error) {
	if f.err != nil {
		return review.Stats{}, f.err
	}
	return review.Stats{TotalReviews: 2, AverageRating: 4.5, RatingDistribution: map[string]int{"1": 0, "2": 0, "3": 0, "4": 1, "5": 1}}, nil
}

func TestRestaurantReviewStats(t *testing.T) {
	id := objectid.NewObjectID()
	h := NewHandlerWithCatalogAndReview(fakeRepository{item: restaurant.Restaurant{ID: id}}, nil, nil, nil, nil, nil, nil, nil, nil, restaurantStatsReviewRepository{})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/"+id.Hex()+"/reviews/stats", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}

func TestRestaurantReviewStatsValidationAndErrors(t *testing.T) {
	id := objectid.NewObjectID()
	for _, tc := range []struct {
		name    string
		path    string
		repo    restaurant.Repository
		reviews review.Repository
		want    int
	}{
		{name: "invalid id", path: "/api/v1/restaurants/nope/reviews/stats", repo: fakeRepository{}, reviews: restaurantStatsReviewRepository{}, want: http.StatusBadRequest},
		{name: "missing restaurant", path: "/api/v1/restaurants/" + id.Hex() + "/reviews/stats", repo: fakeRepository{}, reviews: restaurantStatsReviewRepository{}, want: http.StatusNotFound},
		{name: "restaurant dependency failure", path: "/api/v1/restaurants/" + id.Hex() + "/reviews/stats", repo: fakeRepository{readyErr: errors.New("unused"), findErr: errors.New("postgres unavailable")}, reviews: restaurantStatsReviewRepository{}, want: http.StatusInternalServerError},
		{name: "stats dependency failure", path: "/api/v1/restaurants/" + id.Hex() + "/reviews/stats", repo: fakeRepository{item: restaurant.Restaurant{ID: id}}, reviews: restaurantStatsReviewRepository{err: errors.New("postgres unavailable")}, want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			NewHandlerWithCatalogAndReview(tc.repo, nil, nil, nil, nil, nil, nil, nil, nil, tc.reviews).ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d", res.Code, tc.want)
			}
		})
	}
}

var _ review.StatsRepository = restaurantStatsReviewRepository{}
