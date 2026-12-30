package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/review"
)

type recipeStatsReviewRepository struct {
	err error
}

func (f recipeStatsReviewRepository) FindByID(context.Context, string) (review.Review, error) {
	return review.Review{}, review.ErrNotFound
}

func (f recipeStatsReviewRepository) Ready(context.Context) error { return nil }

func (f recipeStatsReviewRepository) GetStats(context.Context, string, string) (review.Stats, error) {
	if f.err != nil {
		return review.Stats{}, f.err
	}
	return review.Stats{TotalReviews: 2, AverageRating: 4.5, RatingDistribution: map[string]int{"1": 0, "2": 0, "3": 0, "4": 1, "5": 1}}, nil
}

func TestRecipeReviewStats(t *testing.T) {
	id := objectid.NewObjectID()
	h := NewHandlerWithCatalogAndReview(fakeRepository{}, nil, nil, nil, fakeRecipeRepository{item: recipe.Recipe{ID: id}}, nil, nil, nil, nil, recipeStatsReviewRepository{})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/recipes/"+id.Hex()+"/reviews/stats", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}

func TestRecipeReviewStatsValidationAndErrors(t *testing.T) {
	id := objectid.NewObjectID()
	for _, tc := range []struct {
		name    string
		path    string
		repo    recipe.Repository
		reviews review.Repository
		want    int
	}{
		{name: "invalid id", path: "/api/v1/recipes/nope/reviews/stats", repo: fakeRecipeRepository{}, reviews: recipeStatsReviewRepository{}, want: http.StatusBadRequest},
		{name: "missing recipe", path: "/api/v1/recipes/" + id.Hex() + "/reviews/stats", repo: fakeRecipeRepository{}, reviews: recipeStatsReviewRepository{}, want: http.StatusNotFound},
		{name: "recipe dependency failure", path: "/api/v1/recipes/" + id.Hex() + "/reviews/stats", repo: fakeRecipeRepository{findErr: errors.New("postgres unavailable")}, reviews: recipeStatsReviewRepository{}, want: http.StatusInternalServerError},
		{name: "stats dependency failure", path: "/api/v1/recipes/" + id.Hex() + "/reviews/stats", repo: fakeRecipeRepository{item: recipe.Recipe{ID: id}}, reviews: recipeStatsReviewRepository{err: errors.New("postgres unavailable")}, want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			NewHandlerWithCatalogAndReview(fakeRepository{}, nil, nil, nil, tc.repo, nil, nil, nil, nil, tc.reviews).ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d", res.Code, tc.want)
			}
		})
	}
}

var _ review.StatsRepository = recipeStatsReviewRepository{}
