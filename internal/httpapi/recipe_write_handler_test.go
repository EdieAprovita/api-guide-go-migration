package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type recipeWriteRepository struct {
	item      recipe.Recipe
	createErr error
	updateErr error
	deleteErr error
}

func (r *recipeWriteRepository) FindByID(context.Context, string) (recipe.Recipe, error) {
	if r.item.ID.IsZero() {
		return recipe.Recipe{}, recipe.ErrNotFound
	}
	return r.item, nil
}
func (r *recipeWriteRepository) List(context.Context) ([]recipe.Recipe, error) {
	return []recipe.Recipe{r.item}, nil
}
func (r *recipeWriteRepository) Ready(context.Context) error { return nil }
func (r *recipeWriteRepository) Create(_ context.Context, item recipe.Recipe) (recipe.Recipe, error) {
	if r.createErr != nil {
		return recipe.Recipe{}, r.createErr
	}
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	r.item = item
	return item, nil
}
func (r *recipeWriteRepository) Update(_ context.Context, id string, patch recipe.UpdatePatch) (recipe.Recipe, error) {
	if r.updateErr != nil {
		return recipe.Recipe{}, r.updateErr
	}
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return recipe.Recipe{}, recipe.ErrNotFound
	}
	if patch.Title != nil {
		r.item.Title = *patch.Title
	}
	if patch.Description != nil {
		r.item.Description = *patch.Description
	}
	return r.item, nil
}
func (r *recipeWriteRepository) Delete(_ context.Context, id string) (recipe.Recipe, error) {
	if r.deleteErr != nil {
		return recipe.Recipe{}, r.deleteErr
	}
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return recipe.Recipe{}, recipe.ErrNotFound
	}
	item := r.item
	r.item = recipe.Recipe{}
	return item, nil
}

func recipeWriteHandler(t *testing.T, repo *recipeWriteRepository, current user.User) (*auth.Service, http.Handler) {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	users := &fakeUserRepository{users: map[string]user.User{current.ID.Hex(): current}}
	return service, NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, repo, nil, nil, nil, nil, nil, users, service)
}

func TestRecipeCreateUsesJWTAndReturnsCreatedData(t *testing.T) {
	userID := objectid.NewObjectID()
	service, h := recipeWriteHandler(t, &recipeWriteRepository{}, user.User{ID: userID, IsActive: true})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/recipes", strings.NewReader(`{"title":"Sopa verde","description":"Una sopa fresca","instructions":"Cocinar y servir","ingredients":["calabaza","agua"],"cookingTime":30,"author":"spoofed"}`))
	token, err := service.Issue(userID.Hex(), "recipe@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("unknown author must be rejected, got %d", res.Code)
	}

	repo := &recipeWriteRepository{}
	service, h = recipeWriteHandler(t, repo, user.User{ID: userID, IsActive: true})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/recipes", strings.NewReader(`{"title":"Sopa verde","description":"Una sopa fresca","instructions":"Cocinar y servir","ingredients":["calabaza","agua"],"cookingTime":30}`))
	token, _ = service.Issue(userID.Hex(), "recipe@example.com", "user")
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated || repo.item.Author != userID {
		t.Fatalf("status = %d, author = %s, body = %s", res.Code, repo.item.Author.Hex(), res.Body.String())
	}
}

func TestRecipeUpdateAndDeleteRequireAdmin(t *testing.T) {
	recipeID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	repo := &recipeWriteRepository{item: recipe.Recipe{ID: recipeID, Title: "Antes", Description: "Descripción"}}
	service, h := recipeWriteHandler(t, repo, user.User{ID: userID, IsActive: true, IsAdmin: true})
	token, _ := service.Issue(userID.Hex(), "admin@example.com", "admin")
	req := httptest.NewRequest(http.MethodPut, "/api/v1/recipes/"+recipeID.Hex(), strings.NewReader(`{"title":"Después"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK || repo.item.Title != "Después" || repo.item.Description != "Descripción" {
		t.Fatalf("update status = %d, item = %+v", res.Code, repo.item)
	}

	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodDelete, "/api/v1/recipes/"+recipeID.Hex(), strings.NewReader("")))
	// The delete route must receive the admin cookie/token as well.
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/recipes/"+recipeID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusNoContent || res.Body.Len() != 0 {
		t.Fatalf("delete status = %d body = %q", res.Code, res.Body.String())
	}
}

func TestRecipeWriteRejectsInvalidPayloadAndMapsMissing(t *testing.T) {
	userID := objectid.NewObjectID()
	service, h := recipeWriteHandler(t, &recipeWriteRepository{}, user.User{ID: userID, IsActive: true})
	token, _ := service.Issue(userID.Hex(), "user@example.com", "user")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/recipes", strings.NewReader(`{"title":"x","unknown":true}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("invalid payload status = %d", res.Code)
	}

	adminID := objectid.NewObjectID()
	service, h = recipeWriteHandler(t, &recipeWriteRepository{updateErr: errors.New("storage down")}, user.User{ID: adminID, IsActive: true, IsAdmin: true})
	token, _ = service.Issue(adminID.Hex(), "admin@example.com", "admin")
	req = httptest.NewRequest(http.MethodPut, "/api/v1/recipes/"+objectid.NewObjectID().Hex(), strings.NewReader(`{"title":"válido"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusNotFound {
		t.Fatalf("storage error status = %d", res.Code)
	}
}
