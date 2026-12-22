package httpapi

import (
	"embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"go.mongodb.org/mongo-driver/v2/bson"
)

//go:embed testdata/restaurant-reviews-cases.json
var restaurantReviewsContractFixture embed.FS

func TestRestaurantReviewsContractFixture(t *testing.T) {
	data, err := restaurantReviewsContractFixture.ReadFile("testdata/restaurant-reviews-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []contractCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	id, err := bson.ObjectIDFromHex("000000000000000000000001")
	if err != nil {
		t.Fatal(err)
	}
	restaurantRepo := &restaurantReviewsRestaurantRepository{item: restaurant.Restaurant{ID: id}}
	reviewRepo := &restaurantReviewsReviewRepository{}
	h := NewHandlerWithCatalogAndReview(restaurantRepo, nil, nil, nil, nil, nil, nil, nil, nil, reviewRepo)
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Name == "missing_restaurant" {
				restaurantRepo.findErr = restaurant.ErrNotFound
			} else {
				restaurantRepo.findErr = nil
			}
			res := httptest.NewRecorder()
			h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.Path, nil))
			if res.Code != tc.ExpectedStatus {
				t.Fatalf("status = %d, want %d", res.Code, tc.ExpectedStatus)
			}
		})
	}
}

var _ review.ListRepository = (*restaurantReviewsReviewRepository)(nil)
