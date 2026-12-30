package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type reviewDeleter struct {
	item      review.Review
	deleted   bool
	deletedBy string
	err       error
}

func (f *reviewDeleter) FindByID(context.Context, string) (review.Review, error) {
	if f.item.ID.IsZero() {
		return review.Review{}, review.ErrNotFound
	}
	return f.item, nil
}

func (f *reviewDeleter) Ready(context.Context) error { return nil }

func (f *reviewDeleter) Delete(_ context.Context, id, userID string) (review.Review, error) {
	if f.err != nil {
		return review.Review{}, f.err
	}
	if f.item.ID.IsZero() {
		return review.Review{}, review.ErrNotFound
	}
	f.deleted = true
	f.deletedBy = userID
	if parsed, err := objectid.ObjectIDFromHex(id); err == nil {
		f.item.ID = parsed
	}
	return f.item, nil
}

func deleteReviewHandler(t *testing.T, reviews review.Repository, users user.Repository, invalidators ...review.CacheInvalidator) http.Handler {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(nil, nil, nil, nil, nil, nil, nil, nil, nil, reviews, users, service, invalidators...)
}

func deleteReviewToken(t *testing.T, userID string) string {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(userID, "reviewer@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestDeleteReviewUsesJWTAndInvalidatesCache(t *testing.T) {
	reviewID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	updater := &reviewDeleter{item: review.Review{ID: reviewID, Author: userID, EntityType: "Restaurant", Entity: objectid.NewObjectID()}}
	invalidator := &reviewCreateInvalidator{}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := deleteReviewHandler(t, updater, users, invalidator)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/reviews/"+reviewID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+deleteReviewToken(t, userID.Hex()))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	if !updater.deleted || updater.deletedBy != userID.Hex() || !invalidator.called {
		t.Fatalf("unexpected delete state: deleted=%v by=%s invalidated=%v", updater.deleted, updater.deletedBy, invalidator.called)
	}
}

func TestDeleteReviewAcceptsCookieAndIgnoresCacheFailure(t *testing.T) {
	reviewID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	deleter := &reviewDeleter{item: review.Review{ID: reviewID, Author: userID, EntityType: "Restaurant", Entity: objectid.NewObjectID()}}
	invalidator := &reviewCreateInvalidator{err: errors.New("redis unavailable")}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := deleteReviewHandler(t, deleter, users, invalidator)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/reviews/"+reviewID.Hex(), nil)
	req.AddCookie(&http.Cookie{Name: "jwt", Value: deleteReviewToken(t, userID.Hex())})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK || !deleter.deleted {
		t.Fatalf("status = %d, deleted = %v, body = %s", res.Code, deleter.deleted, res.Body.String())
	}
}

func TestDeleteReviewMapsOwnershipNotFoundAndDependencyErrors(t *testing.T) {
	reviewID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "forbidden", err: review.ErrForbidden, want: http.StatusForbidden},
		{name: "missing", err: review.ErrNotFound, want: http.StatusNotFound},
		{name: "dependency", err: errors.New("postgres unavailable"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deleter := &reviewDeleter{item: review.Review{ID: reviewID, Author: userID}, err: tc.err}
			users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
			h := deleteReviewHandler(t, deleter, users)
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/reviews/"+reviewID.Hex(), nil)
			req.Header.Set("Authorization", "Bearer "+deleteReviewToken(t, userID.Hex()))
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d; body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestDeleteReviewRejectsMissingAuthInvalidIDInactiveUser(t *testing.T) {
	reviewID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	for _, tc := range []struct {
		name  string
		path  string
		users map[string]user.User
		want  int
	}{
		{name: "missing auth", path: "/api/v1/reviews/" + reviewID.Hex(), users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}, want: http.StatusUnauthorized},
		{name: "invalid id", path: "/api/v1/reviews/not-an-id", users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}, want: http.StatusBadRequest},
		{name: "inactive user", path: "/api/v1/reviews/" + reviewID.Hex(), users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: false}}, want: http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deleter := &reviewDeleter{item: review.Review{ID: reviewID, Author: userID}}
			h := deleteReviewHandler(t, deleter, &fakeUserRepository{users: tc.users})
			req := httptest.NewRequest(http.MethodDelete, tc.path, nil)
			if tc.name != "missing auth" {
				req.Header.Set("Authorization", "Bearer "+deleteReviewToken(t, userID.Hex()))
			}
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d; body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestDeleteReviewDoesNotAcceptOtherMethods(t *testing.T) {
	reviewID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := deleteReviewHandler(t, &reviewDeleter{item: review.Review{ID: reviewID, Author: userID}}, users)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/reviews/"+reviewID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+deleteReviewToken(t, userID.Hex()))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusMethodNotAllowed)
	}
}

var _ review.Repository = (*reviewDeleter)(nil)
var _ review.Deleter = (*reviewDeleter)(nil)
