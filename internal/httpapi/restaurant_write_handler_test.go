package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/geocode"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type restaurantCreator struct {
	fakeRepository
	created   restaurant.Restaurant
	createErr error
}

type fakeGeocoder struct {
	point geocode.Point
	err   error
}

func (f fakeGeocoder) Geocode(context.Context, string) (geocode.Point, error) {
	return f.point, f.err
}

func (f *restaurantCreator) Create(_ context.Context, item restaurant.Restaurant) (restaurant.Restaurant, error) {
	if f.createErr != nil {
		return restaurant.Restaurant{}, f.createErr
	}
	item.ID = objectid.NewObjectID()
	item.CreatedAt = time.Now().UTC()
	item.UpdatedAt = item.CreatedAt
	f.created = item
	return item, nil
}

func newRestaurantCreateHandler(repo *restaurantCreator, users user.Repository) http.Handler {
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, users, service)
}

func restaurantToken(t *testing.T, userID string) string {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(userID, "owner@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestCreateRestaurantUsesJWTAuthor(t *testing.T) {
	ownerID := objectid.NewObjectID()
	repo := &restaurantCreator{}
	users := &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true}}}
	h := newRestaurantCreateHandler(repo, users)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants", strings.NewReader(`{"restaurantName":"Verde","address":"Av. Central 1","cuisine":["vegan"],"author":"000000000000000000000000"}`))
	request.Header.Set("Authorization", "Bearer "+restaurantToken(t, ownerID.Hex()))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if repo.created.Author != ownerID || repo.created.Rating != 0 || len(repo.created.Reviews) != 0 {
		t.Fatalf("unexpected created restaurant: %+v", repo.created)
	}
}

func TestCreateRestaurantGeocodesAddressWhenLocationIsMissing(t *testing.T) {
	ownerID := objectid.NewObjectID()
	repo := &restaurantCreator{}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	users := &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true}}}
	h := NewHandlerWithCatalogAndReviewAndAuthAndCacheAndGeocoder(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, users, service, nil, nil, fakeGeocoder{point: geocode.Point{Type: "Point", Coordinates: [2]float64{-99.1, 19.4}}})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants", strings.NewReader(`{"restaurantName":"Geo Verde","address":"Centro","cuisine":["vegan"]}`))
	request.Header.Set("Authorization", "Bearer "+restaurantToken(t, ownerID.Hex()))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	if repo.created.Location == nil || repo.created.Location.Coordinates != [2]float64{-99.1, 19.4} {
		t.Fatalf("location=%+v, want geocoded coordinates", repo.created.Location)
	}
}

func TestCreateRestaurantAcceptsJWTCookie(t *testing.T) {
	ownerID := objectid.NewObjectID()
	repo := &restaurantCreator{}
	h := newRestaurantCreateHandler(repo, &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true}}})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants", strings.NewReader(`{"restaurantName":"Cookie Verde","address":"Av. Central 2","cuisine":["vegan"]}`))
	request.AddCookie(&http.Cookie{Name: "jwt", Value: restaurantToken(t, ownerID.Hex())})
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestCreateRestaurantRejectsInvalidBodyAndMissingAuth(t *testing.T) {
	repo := &restaurantCreator{}
	ownerID := objectid.NewObjectID()
	h := newRestaurantCreateHandler(repo, &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true}}})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants", strings.NewReader(`{"restaurantName":"x","address":"A","cuisine":[]}`))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
	request = httptest.NewRequest(http.MethodPost, "/api/v1/restaurants", strings.NewReader(`{"restaurantName":"x","address":"A","cuisine":["vegan"],"unknown":true}`))
	request.Header.Set("Authorization", "Bearer "+restaurantToken(t, ownerID.Hex()))
	response = httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid body status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestCreateRestaurantMapsConflict(t *testing.T) {
	repo := &restaurantCreator{createErr: restaurant.ErrConflict}
	ownerID := objectid.NewObjectID()
	h := newRestaurantCreateHandler(repo, &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true}}})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants", strings.NewReader(`{"restaurantName":"Verde","address":"Av. Central 1","cuisine":["vegan"]}`))
	request.Header.Set("Authorization", "Bearer "+restaurantToken(t, ownerID.Hex()))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("conflict status = %d, want %d", response.Code, http.StatusConflict)
	}
}

func TestCreateRestaurantRejectsMissingAndInactiveUsers(t *testing.T) {
	ownerID := objectid.NewObjectID()
	repo := &restaurantCreator{}
	token := restaurantToken(t, ownerID.Hex())
	for _, test := range []struct {
		name   string
		users  user.Repository
		status int
	}{
		{"missing", &fakeUserRepository{users: map[string]user.User{}}, http.StatusNotFound},
		{"inactive", &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: false}}}, http.StatusUnauthorized},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newRestaurantCreateHandler(repo, test.users)
			request := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants", strings.NewReader(`{"restaurantName":"Verde","address":"Av. 1","cuisine":["vegan"]}`))
			request.Header.Set("Authorization", "Bearer "+token)
			response := httptest.NewRecorder()
			h.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
		})
	}
}

func TestCreateRestaurantRejectsEmptyAddress(t *testing.T) {
	ownerID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true}}}
	h := newRestaurantCreateHandler(&restaurantCreator{}, users)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants", strings.NewReader(`{"restaurantName":"Verde","address":"  ","cuisine":["vegan"]}`))
	request.Header.Set("Authorization", "Bearer "+restaurantToken(t, ownerID.Hex()))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}
