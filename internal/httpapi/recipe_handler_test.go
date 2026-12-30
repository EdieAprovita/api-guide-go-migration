package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/recipe"
)

type fakeRecipeRepository struct {
	item     recipe.Recipe
	findErr  error
	readyErr error
}

func (f fakeRecipeRepository) FindByID(_ context.Context, _ string) (recipe.Recipe, error) {
	if f.findErr != nil {
		return recipe.Recipe{}, f.findErr
	}
	if f.item.ID.IsZero() {
		return recipe.Recipe{}, recipe.ErrNotFound
	}
	return f.item, nil
}

func (f fakeRecipeRepository) Ready(context.Context) error { return f.readyErr }

func recipeHandler(repo recipe.Repository) http.Handler {
	return NewHandlerWithCatalogAndRecipe(fakeRepository{}, nil, nil, nil, repo)
}

func TestRecipeByID(t *testing.T) {
	id := objectid.NewObjectID()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/recipes/"+id.Hex(), nil)
	res := httptest.NewRecorder()
	recipeHandler(fakeRecipeRepository{item: recipe.Recipe{ID: id, Title: "Tacos"}}).ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	if res.Header().Get("ETag") == "" {
		t.Fatal("missing ETag")
	}
}

func TestRecipeByIDValidationAndNotFound(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		want int
	}{
		{name: "invalid id", path: "/api/v1/recipes/nope", want: http.StatusNotFound},
		{name: "missing document", path: "/api/v1/recipes/" + objectid.NewObjectID().Hex(), want: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			recipeHandler(fakeRecipeRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
			if res.Code != test.want {
				t.Fatalf("status = %d, want %d", res.Code, test.want)
			}
		})
	}
}

func TestRecipeByIDDependencyFailure(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	recipeHandler(fakeRecipeRepository{findErr: errors.New("postgres unavailable")}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/recipes/"+id.Hex(), nil))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusInternalServerError)
	}
}

func TestRecipeByIDNotModified(t *testing.T) {
	id := objectid.NewObjectID()
	h := recipeHandler(fakeRecipeRepository{item: recipe.Recipe{ID: id, Title: "Tacos"}})
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/v1/recipes/"+id.Hex(), nil))
	secondRequest := httptest.NewRequest(http.MethodGet, "/api/v1/recipes/"+id.Hex(), nil)
	secondRequest.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	h.ServeHTTP(second, secondRequest)
	if second.Code != http.StatusNotModified {
		t.Fatalf("status = %d, want %d", second.Code, http.StatusNotModified)
	}
}

var _ recipe.Repository = fakeRecipeRepository{}
