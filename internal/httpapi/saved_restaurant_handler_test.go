package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/saved"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type fakeSavedRepository struct {
	items   map[string]saved.Restaurant
	recipes map[string]saved.Recipe
}

func (f *fakeSavedRepository) EnsureIndexes(context.Context) error { return nil }
func (f *fakeSavedRepository) SaveRestaurant(_ context.Context, userID, restaurantID objectid.ObjectID) (bool, error) {
	if f.items == nil {
		f.items = map[string]saved.Restaurant{}
	}
	key := userID.Hex() + ":" + restaurantID.Hex()
	if _, exists := f.items[key]; exists {
		return false, nil
	}
	f.items[key] = saved.Restaurant{UserID: userID, RestaurantID: restaurantID}
	return true, nil
}
func (f *fakeSavedRepository) ListRestaurants(_ context.Context, userID objectid.ObjectID) ([]saved.Restaurant, error) {
	items := make([]saved.Restaurant, 0)
	for _, item := range f.items {
		if item.UserID == userID {
			items = append(items, item)
		}
	}
	return items, nil
}
func (f *fakeSavedRepository) RemoveRestaurant(_ context.Context, userID, restaurantID objectid.ObjectID) error {
	delete(f.items, userID.Hex()+":"+restaurantID.Hex())
	return nil
}

func (f *fakeSavedRepository) SaveRecipe(_ context.Context, userID, recipeID objectid.ObjectID) (bool, error) {
	if f.recipes == nil {
		f.recipes = map[string]saved.Recipe{}
	}
	key := userID.Hex() + ":" + recipeID.Hex()
	if _, ok := f.recipes[key]; ok {
		return false, nil
	}
	f.recipes[key] = saved.Recipe{UserID: userID, RecipeID: recipeID}
	return true, nil
}
func (f *fakeSavedRepository) ListRecipes(_ context.Context, userID objectid.ObjectID) ([]saved.Recipe, error) {
	items := []saved.Recipe{}
	for _, item := range f.recipes {
		if item.UserID == userID {
			items = append(items, item)
		}
	}
	return items, nil
}
func (f *fakeSavedRepository) RemoveRecipe(_ context.Context, userID, recipeID objectid.ObjectID) error {
	delete(f.recipes, userID.Hex()+":"+recipeID.Hex())
	return nil
}

func TestSavedRestaurantsAreIdempotentAndIsolatedByUser(t *testing.T) {
	ownerID, otherID, restaurantID := objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID()
	repo := &fakeSavedRepository{}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "issuer", Audience: "audience"})
	ownerToken, _ := service.Issue(ownerID.Hex(), "owner@example.com", "user")
	otherToken, _ := service.Issue(otherID.Hex(), "other@example.com", "user")
	users := &fakeUserRepository{users: map[string]user.User{
		ownerID.Hex(): {ID: ownerID, IsActive: true},
		otherID.Hex(): {ID: otherID, IsActive: true},
	}}
	h := WithSavedRestaurants(http.NotFoundHandler(), repo, fakeRepository{item: restaurant.Restaurant{ID: restaurantID}}, users, service)
	post := func(token string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, savedRestaurantsPath, strings.NewReader(`{"restaurantId":"`+restaurantID.Hex()+`"}`))
		request.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		h.ServeHTTP(response, request)
		return response
	}
	if response := post(ownerToken); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"created":true`) {
		t.Fatalf("first save: %d %s", response.Code, response.Body.String())
	}
	if response := post(ownerToken); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"created":false`) {
		t.Fatalf("repeat save: %d %s", response.Code, response.Body.String())
	}
	request := httptest.NewRequest(http.MethodGet, savedRestaurantsPath, nil)
	request.Header.Set("Authorization", "Bearer "+otherToken)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), restaurantID.Hex()) {
		t.Fatalf("other user list: %d %s", response.Code, response.Body.String())
	}
}
