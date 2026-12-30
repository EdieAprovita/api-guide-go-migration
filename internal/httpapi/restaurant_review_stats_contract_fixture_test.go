package httpapi

import (
	"embed"
	"encoding/json"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/review"
)

//go:embed testdata/restaurant-review-stats-cases.json
var restaurantReviewStatsContractFixture embed.FS

func TestRestaurantReviewStatsContractFixture(t *testing.T) {
	data, err := restaurantReviewStatsContractFixture.ReadFile("testdata/restaurant-review-stats-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []contractCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	id, err := objectid.ObjectIDFromHex("000000000000000000000001")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			repo := fakeRepository{item: restaurant.Restaurant{ID: id}}
			if tc.Name == "missing_restaurant" {
				repo = fakeRepository{}
			}
			res := httptest.NewRecorder()
			NewHandlerWithCatalogAndReview(repo, nil, nil, nil, nil, nil, nil, nil, nil, restaurantStatsReviewRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.Path, nil))
			if res.Code != tc.ExpectedStatus {
				t.Fatalf("status = %d, want %d", res.Code, tc.ExpectedStatus)
			}
		})
	}
}

var _ review.StatsRepository = restaurantStatsReviewRepository{}
