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
	"github.com/eacm/api-guide-go-migration/internal/post"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type postUpdater struct {
	item  post.Post
	patch post.UpdatePatch
	err   error
}

func (f *postUpdater) FindByID(context.Context, string) (post.Post, error) {
	if f.item.ID.IsZero() {
		return post.Post{}, post.ErrNotFound
	}
	return f.item, nil
}

func (f *postUpdater) Ready(context.Context) error { return nil }

func (f *postUpdater) Update(_ context.Context, _ string, _ string, patch post.UpdatePatch) (post.Post, error) {
	if f.err != nil {
		return post.Post{}, f.err
	}
	f.patch = patch
	if patch.Text != nil {
		f.item.Text = *patch.Text
	}
	if patch.Name != nil {
		f.item.Name = *patch.Name
	}
	if patch.Avatar != nil {
		f.item.Avatar = *patch.Avatar
	}
	return f.item, nil
}

func postUpdateHandler(t *testing.T, repo *postUpdater, userID objectid.ObjectID, users user.Repository) http.Handler {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(nil, nil, nil, nil, nil, nil, nil, nil, repo, nil, users, service)
}

func TestUpdatePostUsesJWTOwnershipAndPreservesOmittedFields(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	repo := &postUpdater{item: post.Post{ID: postID, Username: &userID, Text: "Original", Name: "Name", Avatar: "old.png"}}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := postUpdateHandler(t, repo, userID, users)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/posts/"+postID.Hex(), strings.NewReader(`{"text":" Actualizado ","avatar":"new.png"}`))
	req.Header.Set("Authorization", "Bearer "+postLikeToken(t, userID))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", res.Code, http.StatusOK, res.Body.String())
	}
	if repo.patch.Text == nil || *repo.patch.Text != "Actualizado" || repo.patch.Avatar == nil || *repo.patch.Avatar != "new.png" || repo.patch.Name != nil {
		t.Fatalf("unexpected patch: %+v", repo.patch)
	}
	if repo.item.Name != "Name" {
		t.Fatalf("omitted name changed: %+v", repo.item)
	}
}

func TestUpdatePostAcceptsCookieAndMapsErrors(t *testing.T) {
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
			h := postUpdateHandler(t, &postUpdater{item: post.Post{ID: postID}, err: tc.err}, userID, users)
			req := httptest.NewRequest(http.MethodPut, "/api/v1/posts/"+postID.Hex(), strings.NewReader(`{"text":"Actualizado"}`))
			req.AddCookie(&http.Cookie{Name: "jwt", Value: postLikeToken(t, userID)})
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestUpdatePostRejectsInvalidIDAuthMethodAndPayload(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	for _, tc := range []struct {
		name   string
		method string
		path   string
		body   string
		token  bool
		users  user.Repository
		want   int
	}{
		{name: "invalid id", method: http.MethodPut, path: "/api/v1/posts/nope", body: `{"text":"Actualizado"}`, token: true, users: users, want: http.StatusBadRequest},
		{name: "missing auth", method: http.MethodPut, path: "/api/v1/posts/" + postID.Hex(), body: `{"text":"Actualizado"}`, users: users, want: http.StatusUnauthorized},
		{name: "inactive user", method: http.MethodPut, path: "/api/v1/posts/" + postID.Hex(), body: `{"text":"Actualizado"}`, token: true, users: &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: false}}}, want: http.StatusUnauthorized},
		{name: "wrong method", method: http.MethodPost, path: "/api/v1/posts/" + postID.Hex(), body: `{"text":"Actualizado"}`, token: true, users: users, want: http.StatusMethodNotAllowed},
		{name: "empty body", method: http.MethodPut, path: "/api/v1/posts/" + postID.Hex(), body: `{}`, token: true, users: users, want: http.StatusBadRequest},
		{name: "empty text", method: http.MethodPut, path: "/api/v1/posts/" + postID.Hex(), body: `{"text":" "}`, token: true, users: users, want: http.StatusBadRequest},
		{name: "unknown field", method: http.MethodPut, path: "/api/v1/posts/" + postID.Hex(), body: `{"text":"Actualizado","role":"admin"}`, token: true, users: users, want: http.StatusBadRequest},
		{name: "null field", method: http.MethodPut, path: "/api/v1/posts/" + postID.Hex(), body: `{"text":null}`, token: true, users: users, want: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := postUpdateHandler(t, &postUpdater{item: post.Post{ID: postID}}, userID, tc.users)
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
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

var _ post.Repository = (*postUpdater)(nil)
var _ post.Updater = (*postUpdater)(nil)
