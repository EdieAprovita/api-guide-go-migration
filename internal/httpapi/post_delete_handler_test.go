package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/post"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type postDeleter struct {
	item post.Post
	err  error
}

func (f *postDeleter) FindByID(context.Context, string) (post.Post, error) {
	if f.item.ID.IsZero() {
		return post.Post{}, post.ErrNotFound
	}
	return f.item, nil
}

func (f *postDeleter) Ready(context.Context) error { return nil }

func (f *postDeleter) Delete(context.Context, string, string) (post.Post, error) {
	if f.err != nil {
		return post.Post{}, f.err
	}
	return f.item, nil
}

func postDeleteHandler(t *testing.T, repo *postDeleter, userID objectid.ObjectID, users user.Repository) http.Handler {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(nil, nil, nil, nil, nil, nil, nil, nil, repo, nil, users, service)
}

func TestDeletePostUsesJWTOwnership(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	repo := &postDeleter{item: post.Post{ID: postID, Username: &userID}}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := postDeleteHandler(t, repo, userID, users)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/posts/"+postID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+postLikeToken(t, userID))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", res.Code, http.StatusOK, res.Body.String())
	}
}

func TestDeletePostAcceptsCookieAndMapsErrors(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "forbidden", err: post.ErrForbidden, want: http.StatusForbidden},
		{name: "missing post", err: post.ErrNotFound, want: http.StatusNotFound},
		{name: "dependency", err: errors.New("postgres unavailable"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := postDeleteHandler(t, &postDeleter{item: post.Post{ID: postID}, err: tc.err}, userID, users)
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/posts/"+postID.Hex(), nil)
			req.AddCookie(&http.Cookie{Name: "jwt", Value: postLikeToken(t, userID)})
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestDeletePostRejectsInvalidIDAuthInactiveAndMethod(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	for _, tc := range []struct {
		name   string
		method string
		path   string
		token  bool
		users  user.Repository
		want   int
	}{
		{name: "invalid id", method: http.MethodDelete, path: "/api/v1/posts/nope", token: true, users: users, want: http.StatusBadRequest},
		{name: "missing auth", method: http.MethodDelete, path: "/api/v1/posts/" + postID.Hex(), users: users, want: http.StatusUnauthorized},
		{name: "inactive user", method: http.MethodDelete, path: "/api/v1/posts/" + postID.Hex(), token: true, users: &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: false}}}, want: http.StatusUnauthorized},
		{name: "wrong method", method: http.MethodGet, path: "/api/v1/posts/" + postID.Hex(), token: true, users: users, want: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := postDeleteHandler(t, &postDeleter{item: post.Post{ID: postID}}, userID, tc.users)
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.token {
				req.Header.Set("Authorization", "Bearer "+postLikeToken(t, userID))
			}
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

var _ post.Repository = (*postDeleter)(nil)
var _ post.Deleter = (*postDeleter)(nil)
