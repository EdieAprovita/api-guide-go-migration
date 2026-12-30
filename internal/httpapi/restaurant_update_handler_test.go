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
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type restaurantUpdater struct {
	item  restaurant.Restaurant
	patch restaurant.UpdatePatch
	err   error
}

func (f *restaurantUpdater) FindByID(context.Context, string) (restaurant.Restaurant, error) {
	if f.item.ID.IsZero() {
		return restaurant.Restaurant{}, restaurant.ErrNotFound
	}
	return f.item, nil
}

func (f *restaurantUpdater) Ready(context.Context) error { return nil }

func (f *restaurantUpdater) Update(_ context.Context, id string, patch restaurant.UpdatePatch) (restaurant.Restaurant, error) {
	if f.err != nil {
		return restaurant.Restaurant{}, f.err
	}
	f.patch = patch
	f.item.ID, _ = objectid.ObjectIDFromHex(id)
	if patch.RestaurantName != nil {
		f.item.RestaurantName = *patch.RestaurantName
	}
	return f.item, nil
}

func adminRestaurantToken(t *testing.T, userID string) string {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(userID, "admin@example.com", "admin")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func restaurantUpdateHandler(t *testing.T, restaurants restaurant.Repository, users user.Repository) http.Handler {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(restaurants, nil, nil, nil, nil, nil, nil, nil, nil, nil, users, service)
}

func TestUpdateRestaurantUsesAdminJWTAndPartialPatch(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	adminID := objectid.NewObjectID()
	updater := &restaurantUpdater{item: restaurant.Restaurant{ID: restaurantID, RestaurantName: "Viejo"}}
	users := &fakeUserRepository{users: map[string]user.User{adminID.Hex(): {ID: adminID, IsActive: true, IsAdmin: true}}}
	h := restaurantUpdateHandler(t, updater, users)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/restaurants/"+restaurantID.Hex(), strings.NewReader(`{"restaurantName":"Nuevo","rating":4}`))
	req.Header.Set("Authorization", "Bearer "+adminRestaurantToken(t, adminID.Hex()))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK || updater.patch.RestaurantName == nil || *updater.patch.RestaurantName != "Nuevo" || updater.patch.Rating == nil || *updater.patch.Rating != 4 {
		t.Fatalf("status=%d patch=%+v body=%s", res.Code, updater.patch, res.Body.String())
	}
}

func TestUpdateRestaurantMapsErrors(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	adminID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{adminID.Hex(): {ID: adminID, IsActive: true}}}
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "conflict", err: restaurant.ErrConflict, want: http.StatusConflict},
		{name: "missing", err: restaurant.ErrNotFound, want: http.StatusNotFound},
		{name: "dependency", err: errors.New("postgres unavailable"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := restaurantUpdateHandler(t, &restaurantUpdater{item: restaurant.Restaurant{ID: restaurantID}, err: tc.err}, users)
			req := httptest.NewRequest(http.MethodPut, "/api/v1/restaurants/"+restaurantID.Hex(), strings.NewReader(`{"rating":4}`))
			req.Header.Set("Authorization", "Bearer "+adminRestaurantToken(t, adminID.Hex()))
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestUpdateRestaurantRejectsNonAdminAndInvalidPayload(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := restaurantUpdateHandler(t, &restaurantUpdater{item: restaurant.Restaurant{ID: restaurantID}}, users)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/restaurants/"+restaurantID.Hex(), strings.NewReader(`{"rating":4}`))
	req.Header.Set("Authorization", "Bearer "+reviewCreateToken(t, userID.Hex()))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("non-admin status=%d want=%d", res.Code, http.StatusForbidden)
	}
	adminID := objectid.NewObjectID()
	users.users[adminID.Hex()] = user.User{ID: adminID, IsActive: true, IsAdmin: true}
	for _, body := range []string{`{"rating":6}`, `{"author":"spoofed"}`, `{"rating":null}`} {
		req = httptest.NewRequest(http.MethodPut, "/api/v1/restaurants/"+restaurantID.Hex(), strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+adminRestaurantToken(t, adminID.Hex()))
		res = httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("body=%s status=%d want=%d", body, res.Code, http.StatusBadRequest)
		}
	}
}

func TestUpdateRestaurantRejectsMissingAuthAndInvalidID(t *testing.T) {
	adminID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{adminID.Hex(): {ID: adminID, IsActive: true, IsAdmin: true}}}
	h := restaurantUpdateHandler(t, &restaurantUpdater{}, users)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPut, "/api/v1/restaurants/not-an-id", strings.NewReader(`{"rating":4}`)))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth status=%d want=%d", res.Code, http.StatusUnauthorized)
	}
	req := httptest.NewRequest(http.MethodPut, "/api/v1/restaurants/not-an-id", strings.NewReader(`{"rating":4}`))
	req.Header.Set("Authorization", "Bearer "+adminRestaurantToken(t, adminID.Hex()))
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status=%d want=%d", res.Code, http.StatusBadRequest)
	}
}

var _ restaurant.Repository = (*restaurantUpdater)(nil)
var _ restaurant.Updater = (*restaurantUpdater)(nil)
