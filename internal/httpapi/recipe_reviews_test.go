package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func recipeReviewsHandler(recipeRepo recipe.Repository, reviewRepo review.Repository) http.Handler {
	return NewHandlerWithCatalogAndReview(fakeRepository{}, nil, nil, nil, recipeRepo, nil, nil, nil, nil, reviewRepo)
}

func TestRecipeReviews(t *testing.T) {
	id := bson.NewObjectID()
	h := recipeReviewsHandler(
		fakeRecipeRepository{item: recipe.Recipe{ID: id, Title: "Tacos"}},
		fakeReviewRepository{},
	)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/recipes/"+id.Hex()+"/reviews?page=2&limit=5&rating=4&sort=-rating", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}

func TestRecipeReviewsValidationAndNotFound(t *testing.T) {
	id := bson.NewObjectID()
	for _, tc := range []struct {
		name string
		path string
		repo recipe.Repository
		want int
	}{
		{name: "invalid id", path: "/api/v1/recipes/nope/reviews", repo: fakeRecipeRepository{}, want: http.StatusBadRequest},
		{name: "missing recipe", path: "/api/v1/recipes/" + id.Hex() + "/reviews", repo: fakeRecipeRepository{}, want: http.StatusNotFound},
		{name: "dependency failure", path: "/api/v1/recipes/" + id.Hex() + "/reviews", repo: fakeRecipeRepository{findErr: errors.New("mongo unavailable")}, want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			recipeReviewsHandler(tc.repo, fakeReviewRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d", res.Code, tc.want)
			}
		})
	}
}

func TestRecipeReviewsListDependencyFailure(t *testing.T) {
	id := bson.NewObjectID()
	res := httptest.NewRecorder()
	recipeReviewsHandler(
		fakeRecipeRepository{item: recipe.Recipe{ID: id}},
		fakeReviewRepository{findErr: errors.New("mongo unavailable")},
	).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/recipes/"+id.Hex()+"/reviews", nil))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusInternalServerError)
	}
}

var _ review.ListRepository = fakeReviewRepository{}
