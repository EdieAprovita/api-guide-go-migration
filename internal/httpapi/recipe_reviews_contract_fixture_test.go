package httpapi

import (
	"embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"go.mongodb.org/mongo-driver/v2/bson"
)

//go:embed testdata/recipe-reviews-cases.json
var recipeReviewsContractFixture embed.FS

func TestRecipeReviewsContractFixture(t *testing.T) {
	data, err := recipeReviewsContractFixture.ReadFile("testdata/recipe-reviews-cases.json")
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
	repo := fakeRecipeRepository{item: recipe.Recipe{ID: id, Title: "Receta"}}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Name == "missing_recipe" {
				repo = fakeRecipeRepository{}
			} else {
				repo = fakeRecipeRepository{item: recipe.Recipe{ID: id, Title: "Receta"}}
			}
			res := httptest.NewRecorder()
			recipeReviewsHandler(repo, fakeReviewRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.Path, nil))
			if res.Code != tc.ExpectedStatus {
				t.Fatalf("status = %d, want %d", res.Code, tc.ExpectedStatus)
			}
		})
	}
}

var _ review.ListRepository = fakeReviewRepository{}
