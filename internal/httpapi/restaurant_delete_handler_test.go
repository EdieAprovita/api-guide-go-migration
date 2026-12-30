package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type restaurantDeleter struct {
	item    restaurant.Restaurant
	deleted bool
	err     error
}

func (f *restaurantDeleter) FindByID(context.Context, string) (restaurant.Restaurant, error) {
	if f.item.ID.IsZero() {
		return restaurant.Restaurant{}, restaurant.ErrNotFound
	}
	return f.item, nil
}

func (f *restaurantDeleter) Ready(context.Context) error { return nil }

func (f *restaurantDeleter) Delete(context.Context, string) (restaurant.Restaurant, error) {
	if f.err != nil {
		return restaurant.Restaurant{}, f.err
	}
	if f.item.ID.IsZero() {
		return restaurant.Restaurant{}, restaurant.ErrNotFound
	}
	f.deleted = true
	return f.item, nil
}

func TestDeleteRestaurantUsesAdminRole(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	adminID := objectid.NewObjectID()
	deleter := &restaurantDeleter{item: restaurant.Restaurant{ID: restaurantID}}
	users := &fakeUserRepository{users: map[string]user.User{adminID.Hex(): {ID: adminID, IsActive: true}}}
	h := restaurantUpdateHandler(t, deleter, users)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/restaurants/"+restaurantID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+adminRestaurantToken(t, adminID.Hex()))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK || !deleter.deleted {
		t.Fatalf("status=%d deleted=%v body=%s", res.Code, deleter.deleted, res.Body.String())
	}
}

func TestDeleteRestaurantMapsErrors(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	adminID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{adminID.Hex(): {ID: adminID, IsActive: true}}}
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "missing", err: restaurant.ErrNotFound, want: http.StatusNotFound},
		{name: "dependency", err: errors.New("postgres unavailable"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := restaurantUpdateHandler(t, &restaurantDeleter{item: restaurant.Restaurant{ID: restaurantID}, err: tc.err}, users)
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/restaurants/"+restaurantID.Hex(), nil)
			req.Header.Set("Authorization", "Bearer "+adminRestaurantToken(t, adminID.Hex()))
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestDeleteRestaurantRejectsAuthAndID(t *testing.T) {
	adminID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{adminID.Hex(): {ID: adminID, IsActive: true}}}
	h := restaurantUpdateHandler(t, &restaurantDeleter{}, users)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodDelete, "/api/v1/restaurants/not-an-id", nil))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth status=%d want=%d", res.Code, http.StatusUnauthorized)
	}
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/restaurants/not-an-id", nil)
	req.Header.Set("Authorization", "Bearer "+adminRestaurantToken(t, adminID.Hex()))
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status=%d want=%d", res.Code, http.StatusBadRequest)
	}
}

func TestDeleteRestaurantRejectsNonAdminAndInactiveUser(t *testing.T) {
	restaurantID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	for _, tc := range []struct {
		name string
		user user.User
		want int
	}{
		{name: "non-admin", user: user.User{ID: userID, IsActive: true}, want: http.StatusForbidden},
		{name: "inactive", user: user.User{ID: userID, IsActive: false}, want: http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := restaurantUpdateHandler(t, &restaurantDeleter{item: restaurant.Restaurant{ID: restaurantID}}, &fakeUserRepository{users: map[string]user.User{userID.Hex(): tc.user}})
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/restaurants/"+restaurantID.Hex(), nil)
			token := adminRestaurantToken(t, userID.Hex())
			if tc.name == "non-admin" {
				token = reviewCreateToken(t, userID.Hex())
			}
			req.Header.Set("Authorization", "Bearer "+token)
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

var _ restaurant.Repository = (*restaurantDeleter)(nil)
var _ restaurant.Deleter = (*restaurantDeleter)(nil)
