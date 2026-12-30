package httpapi

import (
	"context"
	"fmt"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type savedRecipeCatalog struct{ id objectid.ObjectID }

func (r savedRecipeCatalog) FindByID(_ context.Context, id string) (recipe.Recipe, error) {
	if id != r.id.Hex() {
		return recipe.Recipe{}, fmt.Errorf("lookup: %w", recipe.ErrNotFound)
	}
	return recipe.Recipe{ID: r.id}, nil
}
func (savedRecipeCatalog) Ready(context.Context) error { return nil }

func TestSavedRecipesHTTPFlowIsIdempotentAndUserScoped(t *testing.T) {
	ownerID, otherID, recipeID := objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true}, otherID.Hex(): {ID: otherID, IsActive: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client", AccessTTL: time.Minute})
	ownerToken, _ := service.Issue(ownerID.Hex(), "owner@example.com", "user")
	otherToken, _ := service.Issue(otherID.Hex(), "other@example.com", "user")
	repo := &fakeSavedRepository{}
	handler := WithSavedRecipes(http.NotFoundHandler(), repo, savedRecipeCatalog{id: recipeID}, users, service)
	request := func(method, path, token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	body := `{"recipeId":"` + recipeID.Hex() + `"}`
	missingBody := `{"recipeId":"` + objectid.NewObjectID().Hex() + `"}`
	if got := request(http.MethodPost, savedRecipesPath, ownerToken, missingBody).Code; got != http.StatusNotFound {
		t.Fatalf("missing recipe status=%d, want 404", got)
	}
	if got := request(http.MethodPost, savedRecipesPath, ownerToken, body).Code; got != http.StatusCreated {
		t.Fatalf("first save status=%d", got)
	}
	if got := request(http.MethodPost, savedRecipesPath, ownerToken, body).Code; got != http.StatusOK {
		t.Fatalf("repeat save status=%d", got)
	}
	ownerList := request(http.MethodGet, savedRecipesPath, ownerToken, "")
	otherList := request(http.MethodGet, savedRecipesPath, otherToken, "")
	if ownerList.Code != http.StatusOK || !strings.Contains(ownerList.Body.String(), recipeID.Hex()) {
		t.Fatalf("owner list status=%d body=%s", ownerList.Code, ownerList.Body)
	}
	if otherList.Code != http.StatusOK || strings.Contains(otherList.Body.String(), recipeID.Hex()) {
		t.Fatalf("other list status=%d body=%s", otherList.Code, otherList.Body)
	}
	if got := request(http.MethodDelete, savedRecipesPath+"/"+recipeID.Hex(), ownerToken, "").Code; got != http.StatusOK {
		t.Fatalf("remove status=%d", got)
	}
}
