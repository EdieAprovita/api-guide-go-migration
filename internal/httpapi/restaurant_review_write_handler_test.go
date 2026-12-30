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
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type restaurantReviewCreator struct {
	item      review.Review
	createErr error
	created   review.Review
}

type reviewCreateInvalidator struct {
	called bool
	err    error
}

func (f *reviewCreateInvalidator) InvalidateReviewEntity(context.Context, string, string, string) error {
	f.called = true
	return f.err
}

func (f *restaurantReviewCreator) FindByID(context.Context, string) (review.Review, error) {
	if f.item.ID.IsZero() {
		return review.Review{}, review.ErrNotFound
	}
	return f.item, nil
}

func (f *restaurantReviewCreator) Ready(context.Context) error { return nil }

func (f *restaurantReviewCreator) Create(_ context.Context, item review.Review) (review.Review, error) {
	if f.createErr != nil {
		return review.Review{}, f.createErr
	}
	f.created = item
	if f.created.ID.IsZero() {
		f.created.ID = objectid.NewObjectID()
	}
	return f.created, nil
}

func reviewCreateHandler(t *testing.T, reviews review.Repository, restaurants restaurant.Repository, users user.Repository, invalidators ...review.CacheInvalidator) http.Handler {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(restaurants, nil, nil, nil, nil, nil, nil, nil, nil, reviews, users, service, invalidators...)
}

func reviewCreateToken(t *testing.T, userID string) string {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(userID, "reviewer@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestCreateRestaurantReviewUsesJWTAndSetsCanonicalFields(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	reviews := &restaurantReviewCreator{}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := reviewCreateHandler(t, reviews, fakeRepository{item: restaurant.Restaurant{ID: restaurantID}}, users)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/"+restaurantID.Hex()+"/reviews", strings.NewReader(`{"rating":5,"title":"Excelente lugar","content":"Regresaría sin dudarlo","recommendedDishes":["tacos"],"tags":["vegano"]}`))
	req.Header.Set("Authorization", "Bearer "+reviewCreateToken(t, userID.Hex()))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	if reviews.created.Author != userID || reviews.created.Entity != restaurantID || reviews.created.EntityType != "Restaurant" {
		t.Fatalf("unexpected ownership fields: %+v", reviews.created)
	}
	if reviews.created.Restaurant == nil || *reviews.created.Restaurant != restaurantID {
		t.Fatalf("legacy restaurant alias not set: %+v", reviews.created.Restaurant)
	}
}

func TestCreateRestaurantReviewAcceptsCookieAndDoesNotFailWhenCacheInvalidationFails(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	reviews := &restaurantReviewCreator{}
	invalidator := &reviewCreateInvalidator{err: errors.New("redis unavailable")}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := reviewCreateHandler(t, reviews, fakeRepository{item: restaurant.Restaurant{ID: restaurantID}}, users, invalidator)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/"+restaurantID.Hex()+"/reviews", strings.NewReader(`{"rating":4,"title":"Buen restaurante","content":"La comida fue muy buena"}`))
	req.AddCookie(&http.Cookie{Name: "jwt", Value: reviewCreateToken(t, userID.Hex())})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated || !invalidator.called {
		t.Fatalf("status = %d, invalidator called = %v, body = %s", res.Code, invalidator.called, res.Body.String())
	}
}

func TestCreateRestaurantReviewRejectsNonPost(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := reviewCreateHandler(t, &restaurantReviewCreator{}, fakeRepository{item: restaurant.Restaurant{ID: restaurantID}}, users)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPut, "/api/v1/restaurants/"+restaurantID.Hex()+"/reviews", nil))
	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusMethodNotAllowed)
	}
}

func TestCreateRestaurantReviewRejectsUnauthenticatedAndInvalidBody(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{}}
	h := reviewCreateHandler(t, &restaurantReviewCreator{}, fakeRepository{item: restaurant.Restaurant{ID: restaurantID}}, users)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/"+restaurantID.Hex()+"/reviews", strings.NewReader(`{"rating":5,"title":"Excelente lugar","content":"Regresaría sin dudarlo"}`)))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth status = %d, want %d", res.Code, http.StatusUnauthorized)
	}

	userID := objectid.NewObjectID()
	users.users[userID.Hex()] = user.User{ID: userID, IsActive: true}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/"+restaurantID.Hex()+"/reviews", strings.NewReader(`{"rating":5,"title":"x","content":"short","unknown":true}`))
	req.Header.Set("Authorization", "Bearer "+reviewCreateToken(t, userID.Hex()))
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("invalid body status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}

func TestCreateRestaurantReviewRejectsNullOptionalFieldsAndTrailingJSON(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := reviewCreateHandler(t, &restaurantReviewCreator{}, fakeRepository{item: restaurant.Restaurant{ID: restaurantID}}, users)
	for _, body := range []string{
		`{"rating":4,"title":"Buen restaurante","content":"La comida fue muy buena","tags":null}`,
		`{"rating":4,"title":"Buen restaurante","content":"La comida fue muy buena","visitDate":null}`,
		`{"rating":4,"title":"Buen restaurante","content":"La comida fue muy buena"} {}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/"+restaurantID.Hex()+"/reviews", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+reviewCreateToken(t, userID.Hex()))
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("body %s returned %d, want %d", body, res.Code, http.StatusBadRequest)
		}
	}
}

func TestCreateRestaurantReviewMapsEntityAndDuplicateErrors(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	payload := `{"rating":4,"title":"Muy buen sitio","content":"La comida fue muy buena"}`
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "duplicate", err: review.ErrConflict, want: http.StatusConflict},
		{name: "dependency", err: errors.New("postgres unavailable"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := reviewCreateHandler(t, &restaurantReviewCreator{createErr: tc.err}, fakeRepository{item: restaurant.Restaurant{ID: restaurantID}}, users)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/"+restaurantID.Hex()+"/reviews", strings.NewReader(payload))
			req.Header.Set("Authorization", "Bearer "+reviewCreateToken(t, userID.Hex()))
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d; body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestCreateRestaurantReviewRejectsMissingOrInactiveRestaurantUser(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	for _, tc := range []struct {
		name  string
		users map[string]user.User
		want  int
	}{
		{name: "missing user", users: map[string]user.User{}, want: http.StatusNotFound},
		{name: "inactive user", users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: false}}, want: http.StatusUnauthorized},
		{name: "missing restaurant", users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}, want: http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var restaurants restaurant.Repository = fakeRepository{item: restaurant.Restaurant{ID: restaurantID}}
			if tc.name == "missing restaurant" {
				restaurants = fakeRepository{}
			}
			h := reviewCreateHandler(t, &restaurantReviewCreator{}, restaurants, &fakeUserRepository{users: tc.users})
			req := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants/"+restaurantID.Hex()+"/reviews", strings.NewReader(`{"rating":4,"title":"Muy buen sitio","content":"La comida fue muy buena"}`))
			req.Header.Set("Authorization", "Bearer "+reviewCreateToken(t, userID.Hex()))
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d; body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

var _ review.Repository = (*restaurantReviewCreator)(nil)
var _ review.Creator = (*restaurantReviewCreator)(nil)
