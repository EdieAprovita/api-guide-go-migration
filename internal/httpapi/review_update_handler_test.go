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
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type reviewUpdater struct {
	item      review.Review
	patch     review.UpdatePatch
	updatedBy string
	err       error
}

func (f *reviewUpdater) FindByID(context.Context, string) (review.Review, error) {
	if f.item.ID.IsZero() {
		return review.Review{}, review.ErrNotFound
	}
	return f.item, nil
}

func (f *reviewUpdater) Ready(context.Context) error { return nil }

func (f *reviewUpdater) Update(_ context.Context, id, userID string, patch review.UpdatePatch) (review.Review, error) {
	if f.err != nil {
		return review.Review{}, f.err
	}
	if f.item.ID.IsZero() {
		return review.Review{}, review.ErrNotFound
	}
	f.patch = patch
	f.updatedBy = userID
	f.item.ID, _ = objectid.ObjectIDFromHex(id)
	if patch.Rating != nil {
		f.item.Rating = *patch.Rating
	}
	if patch.Title != nil {
		f.item.Title = *patch.Title
	}
	if patch.Content != nil {
		f.item.Content = *patch.Content
	}
	return f.item, nil
}

func updateReviewHandler(t *testing.T, reviews review.Repository, users user.Repository, invalidators ...review.CacheInvalidator) http.Handler {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(nil, nil, nil, nil, nil, nil, nil, nil, nil, reviews, users, service, invalidators...)
}

func updateReviewToken(t *testing.T, userID string) string {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(userID, "reviewer@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestUpdateReviewUsesJWTAndAppliesPartialPatch(t *testing.T) {
	reviewID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	updater := &reviewUpdater{item: review.Review{ID: reviewID, Author: userID, EntityType: "Restaurant", Entity: objectid.NewObjectID(), Rating: 3}}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := updateReviewHandler(t, updater, users)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/reviews/"+reviewID.Hex(), strings.NewReader(`{"rating":5,"title":"Excelente lugar"}`))
	req.Header.Set("Authorization", "Bearer "+updateReviewToken(t, userID.Hex()))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	if updater.updatedBy != userID.Hex() || updater.patch.Rating == nil || *updater.patch.Rating != 5 || updater.patch.Title == nil || *updater.patch.Title != "Excelente lugar" {
		t.Fatalf("unexpected update: %+v, user=%s", updater.patch, updater.updatedBy)
	}
}

func TestUpdateReviewAcceptsCookieAndIgnoresCacheFailure(t *testing.T) {
	reviewID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	updater := &reviewUpdater{item: review.Review{ID: reviewID, Author: userID, EntityType: "Restaurant", Entity: objectid.NewObjectID()}}
	invalidator := &reviewCreateInvalidator{err: errors.New("redis unavailable")}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := updateReviewHandler(t, updater, users, invalidator)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/reviews/"+reviewID.Hex(), strings.NewReader(`{"content":"Contenido actualizado correctamente"}`))
	req.AddCookie(&http.Cookie{Name: "jwt", Value: updateReviewToken(t, userID.Hex())})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK || !invalidator.called {
		t.Fatalf("status = %d, invalidator called = %v, body = %s", res.Code, invalidator.called, res.Body.String())
	}
}

func TestUpdateReviewMapsAuthorizationAndDependencyErrors(t *testing.T) {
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
			updater := &reviewUpdater{item: review.Review{ID: reviewID, Author: userID}, err: tc.err}
			users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
			h := updateReviewHandler(t, updater, users)
			req := httptest.NewRequest(http.MethodPut, "/api/v1/reviews/"+reviewID.Hex(), strings.NewReader(`{"rating":4}`))
			req.Header.Set("Authorization", "Bearer "+updateReviewToken(t, userID.Hex()))
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d; body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestUpdateReviewRejectsInvalidAuthIDAndPayload(t *testing.T) {
	reviewID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := updateReviewHandler(t, &reviewUpdater{item: review.Review{ID: reviewID, Author: userID}}, users)
	cases := []struct {
		name string
		path string
		body string
		want int
	}{
		{name: "missing auth", path: "/api/v1/reviews/" + reviewID.Hex(), body: `{"rating":4}`, want: http.StatusUnauthorized},
		{name: "invalid id", path: "/api/v1/reviews/not-an-id", body: `{"rating":4}`, want: http.StatusBadRequest},
		{name: "unknown field", path: "/api/v1/reviews/" + reviewID.Hex(), body: `{"author":"spoofed"}`, want: http.StatusBadRequest},
		{name: "invalid rating", path: "/api/v1/reviews/" + reviewID.Hex(), body: `{"rating":6}`, want: http.StatusBadRequest},
		{name: "future visit", path: "/api/v1/reviews/" + reviewID.Hex(), body: `{"visitDate":"2999-01-01T00:00:00Z"}`, want: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, tc.path, strings.NewReader(tc.body))
			if tc.name != "missing auth" {
				req.Header.Set("Authorization", "Bearer "+updateReviewToken(t, userID.Hex()))
			}
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d; body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestUpdateReviewRejectsInactiveUserAndNullFields(t *testing.T) {
	reviewID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	for _, tc := range []struct {
		name  string
		users map[string]user.User
		body  string
		want  int
	}{
		{name: "inactive", users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: false}}, body: `{"rating":4}`, want: http.StatusUnauthorized},
		{name: "null rating", users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}, body: `{"rating":null}`, want: http.StatusBadRequest},
		{name: "null tags", users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}, body: `{"tags":null}`, want: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := updateReviewHandler(t, &reviewUpdater{item: review.Review{ID: reviewID, Author: userID}}, &fakeUserRepository{users: tc.users})
			req := httptest.NewRequest(http.MethodPut, "/api/v1/reviews/"+reviewID.Hex(), strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+updateReviewToken(t, userID.Hex()))
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d; body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestUpdateReviewAllowsEmptyPatchAndRejectsTrailingJSON(t *testing.T) {
	reviewID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := updateReviewHandler(t, &reviewUpdater{item: review.Review{ID: reviewID, Author: userID}}, users)
	for _, body := range []string{"{}", `{"rating":4} {}`} {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/reviews/"+reviewID.Hex(), strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+updateReviewToken(t, userID.Hex()))
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		want := http.StatusOK
		if body != "{}" {
			want = http.StatusBadRequest
		}
		if res.Code != want {
			t.Fatalf("body %s returned %d, want %d", body, res.Code, want)
		}
	}
}

var _ review.Repository = (*reviewUpdater)(nil)
var _ review.Updater = (*reviewUpdater)(nil)
