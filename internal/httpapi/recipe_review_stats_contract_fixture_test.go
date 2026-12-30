package httpapi

import (
	"embed"
	"encoding/json"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/review"
)

//go:embed testdata/recipe-review-stats-cases.json
var recipeReviewStatsContractFixture embed.FS

func TestRecipeReviewStatsContractFixture(t *testing.T) {
	data, err := recipeReviewStatsContractFixture.ReadFile("testdata/recipe-review-stats-cases.json")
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
			repo := fakeRecipeRepository{item: recipe.Recipe{ID: id}}
			if tc.Name == "missing_recipe" {
				repo = fakeRecipeRepository{}
			}
			res := httptest.NewRecorder()
			NewHandlerWithCatalogAndReview(fakeRepository{}, nil, nil, nil, repo, nil, nil, nil, nil, recipeStatsReviewRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.Path, nil))
			if res.Code != tc.ExpectedStatus {
				t.Fatalf("status = %d, want %d", res.Code, tc.ExpectedStatus)
			}
		})
	}
}

var _ review.StatsRepository = recipeStatsReviewRepository{}
