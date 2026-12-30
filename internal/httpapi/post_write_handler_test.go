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

type postCreator struct {
	item    post.Post
	created post.Post
	err     error
}

func (f *postCreator) FindByID(context.Context, string) (post.Post, error) {
	if f.item.ID.IsZero() {
		return post.Post{}, post.ErrNotFound
	}
	return f.item, nil
}

func (f *postCreator) Ready(context.Context) error { return nil }

func (f *postCreator) Create(_ context.Context, item post.Post) (post.Post, error) {
	if f.err != nil {
		return post.Post{}, f.err
	}
	f.created = item
	if f.created.ID.IsZero() {
		f.created.ID = objectid.NewObjectID()
	}
	return f.created, nil
}

func postCreateToken(t *testing.T, userID string) string {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(userID, "poster@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func postCreateHandler(t *testing.T, posts post.Repository, users user.Repository) http.Handler {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(nil, nil, nil, nil, nil, nil, nil, nil, posts, nil, users, service)
}

func TestCreatePostDerivesUsernameFromJWT(t *testing.T) {
	userID := objectid.NewObjectID()
	creator := &postCreator{}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := postCreateHandler(t, creator, users)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", strings.NewReader(`{"text":"Publicación de prueba","username":"spoofed"}`))
	req.Header.Set("Authorization", "Bearer "+postCreateToken(t, userID.Hex()))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	if creator.created.Username == nil || *creator.created.Username != userID || creator.created.Text != "Publicación de prueba" {
		t.Fatalf("unexpected post: %+v", creator.created)
	}
	if creator.created.Likes == nil || creator.created.Comments == nil {
		t.Fatalf("post arrays must be initialized: %+v", creator.created)
	}
}

func TestCreatePostAcceptsCookieAndMapsErrors(t *testing.T) {
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	request := func(t *testing.T, creator *postCreator) *httptest.ResponseRecorder {
		t.Helper()
		h := postCreateHandler(t, creator, users)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", strings.NewReader(`{"text":"Contenido válido"}`))
		req.AddCookie(&http.Cookie{Name: "jwt", Value: postCreateToken(t, userID.Hex())})
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		return res
	}
	if res := request(t, &postCreator{}); res.Code != http.StatusCreated {
		t.Fatalf("cookie status=%d body=%s", res.Code, res.Body.String())
	}
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "dependency", err: errors.New("postgres unavailable"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if res := request(t, &postCreator{err: tc.err}); res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestCreatePostRejectsAuthAndPayloadErrors(t *testing.T) {
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := postCreateHandler(t, &postCreator{}, users)
	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{name: "missing auth", body: `{"text":"Contenido válido"}`, want: http.StatusUnauthorized},
		{name: "missing text", body: `{}`, want: http.StatusBadRequest},
		{name: "empty text", body: `{"text":"  "}`, want: http.StatusBadRequest},
		{name: "unknown field", body: `{"text":"Contenido válido","role":"admin"}`, want: http.StatusBadRequest},
		{name: "null text", body: `{"text":null}`, want: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", strings.NewReader(tc.body))
			if tc.name != "missing auth" {
				req.Header.Set("Authorization", "Bearer "+postCreateToken(t, userID.Hex()))
			}
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestCreatePostRejectsInactiveUserAndNonPost(t *testing.T) {
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: false}}}
	h := postCreateHandler(t, &postCreator{}, users)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", strings.NewReader(`{"text":"Contenido válido"}`))
	req.Header.Set("Authorization", "Bearer "+postCreateToken(t, userID.Hex()))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("inactive status=%d want=%d", res.Code, http.StatusUnauthorized)
	}
	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPut, "/api/v1/posts", nil))
	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method status=%d want=%d", res.Code, http.StatusMethodNotAllowed)
	}
}

var _ post.Repository = (*postCreator)(nil)
var _ post.Creator = (*postCreator)(nil)
