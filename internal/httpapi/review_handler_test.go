package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/review"
)

type fakeReviewRepository struct {
	item     review.Review
	findErr  error
	readyErr error
	topRated []review.Review
	topErr   error
	stats    review.Stats
	statsErr error
}

func (f fakeReviewRepository) FindByID(_ context.Context, _ string) (review.Review, error) {
	if f.findErr != nil {
		return review.Review{}, f.findErr
	}
	if f.item.ID.IsZero() {
		return review.Review{}, review.ErrNotFound
	}
	return f.item, nil
}

func (f fakeReviewRepository) Ready(context.Context) error { return f.readyErr }

func (f fakeReviewRepository) GetStats(context.Context, string, string) (review.Stats, error) {
	if f.statsErr != nil {
		return review.Stats{}, f.statsErr
	}
	if f.stats.RatingDistribution != nil {
		return f.stats, nil
	}
	return review.Stats{RatingDistribution: map[string]int{"1": 0, "2": 0, "3": 0, "4": 0, "5": 0}}, nil
}

func (f fakeReviewRepository) ListByEntity(context.Context, string, string, int, int, *int, string) (review.ListResult, error) {
	if f.findErr != nil {
		return review.ListResult{}, f.findErr
	}
	return review.ListResult{Data: []review.Review{}, Pagination: review.Pagination{CurrentPage: 1, ItemsPerPage: 10}}, nil
}

func (f fakeReviewRepository) TopRated(context.Context, string) ([]review.Review, error) {
	if f.topErr != nil {
		return nil, f.topErr
	}
	return f.topRated, nil
}

func reviewHandler(repo review.Repository) http.Handler {
	return NewHandlerWithCatalogAndReview(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, repo)
}

func TestReviewByID(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	reviewHandler(fakeReviewRepository{item: review.Review{ID: id, Rating: 5, Title: "Excelente", Content: "Muy recomendable", RecommendedDishes: []string{}, Tags: []string{}, HelpfulVotes: []objectid.ObjectID{}}}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/reviews/"+id.Hex(), nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}

func TestReviewByIDValidationAndNotFound(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		want int
	}{
		{name: "invalid id", path: "/api/v1/reviews/nope", want: http.StatusBadRequest},
		{name: "missing document", path: "/api/v1/reviews/" + objectid.NewObjectID().Hex(), want: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			reviewHandler(fakeReviewRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
			if res.Code != test.want {
				t.Fatalf("status = %d, want %d", res.Code, test.want)
			}
		})
	}
}

func TestReviewByIDDependencyFailure(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	reviewHandler(fakeReviewRepository{findErr: errors.New("postgres unavailable")}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/reviews/"+id.Hex(), nil))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusInternalServerError)
	}
}

func TestReviewByIDNotModified(t *testing.T) {
	id := objectid.NewObjectID()
	item := review.Review{ID: id, Rating: 5, Title: "Excelente", Content: "Muy recomendable", RecommendedDishes: []string{}, Tags: []string{}, HelpfulVotes: []objectid.ObjectID{}}
	h := reviewHandler(fakeReviewRepository{item: item})
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/v1/reviews/"+id.Hex(), nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/reviews/"+id.Hex(), nil)
	req.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	h.ServeHTTP(second, req)
	if second.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", second.Code, http.StatusOK)
	}
}

var _ review.Repository = fakeReviewRepository{}
