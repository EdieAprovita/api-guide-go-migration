package httpapi

import (
	"embed"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/review"
)

//go:embed testdata/restaurant-top-rated-cases.json
var restaurantTopRatedContractFixture embed.FS

func TestRestaurantTopRatedContractFixture(t *testing.T) {
	data, err := restaurantTopRatedContractFixture.ReadFile("testdata/restaurant-top-rated-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []contractCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			repo := fakeReviewRepository{topRated: []review.Review{{Rating: 5}}}
			if tc.Name == "dependency_failure" {
				repo.topErr = errors.New("postgres unavailable")
			}
			res := httptest.NewRecorder()
			NewHandlerWithCatalogAndReview(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, repo).
				ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.Path, nil))
			if res.Code != tc.ExpectedStatus {
				t.Fatalf("status = %d, want %d", res.Code, tc.ExpectedStatus)
			}
		})
	}
}

func TestRestaurantTopRatedResponse(t *testing.T) {
	res := httptest.NewRecorder()
	NewHandlerWithCatalogAndReview(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil,
		fakeReviewRepository{topRated: []review.Review{{Rating: 5}}}).
		ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/top-rated?sortBy=rating&sortOrder=desc", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	var body struct {
		Success bool            `json:"success"`
		Message string          `json:"message"`
		Data    []review.Review `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || body.Message != "Top rated restaurants fetched successfully" || len(body.Data) != 1 || body.Data[0].Rating != 5 {
		t.Fatalf("unexpected response: %+v", body)
	}
}
