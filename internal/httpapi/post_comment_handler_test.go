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

type postCommentRepository struct {
	item        post.Post
	comments    []post.Comment
	commentErr  error
	commentedBy objectid.ObjectID
}

func (f *postCommentRepository) FindByID(context.Context, string) (post.Post, error) {
	if f.item.ID.IsZero() {
		return post.Post{}, post.ErrNotFound
	}
	return f.item, nil
}

func (f *postCommentRepository) Ready(context.Context) error { return nil }

func (f *postCommentRepository) Comment(_ context.Context, _ string, userID string, comment post.Comment) ([]post.Comment, error) {
	if f.commentErr != nil {
		return nil, f.commentErr
	}
	f.commentedBy, _ = objectid.ObjectIDFromHex(userID)
	f.comments = append(f.comments, comment)
	return f.comments, nil
}

func postCommentHandler(t *testing.T, repo *postCommentRepository, userID objectid.ObjectID, users user.Repository) http.Handler {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(nil, nil, nil, nil, nil, nil, nil, nil, repo, nil, users, service)
}

func TestCommentPostUsesJWTUserAndStrictFields(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	repo := &postCommentRepository{item: post.Post{ID: postID}}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := postCommentHandler(t, repo, userID, users)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/posts/comment/"+postID.Hex(), strings.NewReader(`{"text":" Comentario válido ","name":"Tester","avatar":"avatar.png"}`))
	req.Header.Set("Authorization", "Bearer "+postLikeToken(t, userID))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("status=%d want=%d body=%s", res.Code, http.StatusCreated, res.Body.String())
	}
	if repo.commentedBy != userID || len(repo.comments) != 1 || repo.comments[0].Username != userID || repo.comments[0].Text != "Comentario válido" {
		t.Fatalf("unexpected comment: %+v", repo.comments)
	}
}

func TestCommentPostAcceptsCookieAndMapsErrors(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "missing post", err: post.ErrNotFound, want: http.StatusNotFound},
		{name: "dependency", err: errors.New("postgres unavailable"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := postCommentHandler(t, &postCommentRepository{item: post.Post{ID: postID}, commentErr: tc.err}, userID, users)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/posts/comment/"+postID.Hex(), strings.NewReader(`{"text":"Comentario"}`))
			req.AddCookie(&http.Cookie{Name: "jwt", Value: postLikeToken(t, userID)})
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestCommentPostRejectsAuthMethodAndPayloadErrors(t *testing.T) {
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
		{name: "invalid id", method: http.MethodPost, path: "/api/v1/posts/comment/nope", body: `{"text":"Comentario"}`, token: true, users: users, want: http.StatusBadRequest},
		{name: "missing auth", method: http.MethodPost, path: "/api/v1/posts/comment/" + postID.Hex(), body: `{"text":"Comentario"}`, users: users, want: http.StatusUnauthorized},
		{name: "inactive user", method: http.MethodPost, path: "/api/v1/posts/comment/" + postID.Hex(), body: `{"text":"Comentario"}`, token: true, users: &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: false}}}, want: http.StatusUnauthorized},
		{name: "wrong method", method: http.MethodPut, path: "/api/v1/posts/comment/" + postID.Hex(), body: `{"text":"Comentario"}`, token: true, users: users, want: http.StatusMethodNotAllowed},
		{name: "empty text", method: http.MethodPost, path: "/api/v1/posts/comment/" + postID.Hex(), body: `{"text":" "}`, token: true, users: users, want: http.StatusBadRequest},
		{name: "unknown field", method: http.MethodPost, path: "/api/v1/posts/comment/" + postID.Hex(), body: `{"text":"Comentario","role":"admin"}`, token: true, users: users, want: http.StatusBadRequest},
		{name: "null text", method: http.MethodPost, path: "/api/v1/posts/comment/" + postID.Hex(), body: `{"text":null}`, token: true, users: users, want: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := postCommentHandler(t, &postCommentRepository{item: post.Post{ID: postID}}, userID, tc.users)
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

var _ post.Repository = (*postCommentRepository)(nil)
var _ post.Commenter = (*postCommentRepository)(nil)
