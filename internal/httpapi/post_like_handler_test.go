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

type postLikeRepository struct {
	item      post.Post
	likes     []post.Like
	likeErr   error
	unlikeErr error
	likedBy   objectid.ObjectID
	unlikedBy objectid.ObjectID
}

func (f *postLikeRepository) FindByID(context.Context, string) (post.Post, error) {
	if f.item.ID.IsZero() {
		return post.Post{}, post.ErrNotFound
	}
	return f.item, nil
}

func (f *postLikeRepository) Ready(context.Context) error { return nil }

func (f *postLikeRepository) Like(_ context.Context, _ string, userID string) ([]post.Like, error) {
	if f.likeErr != nil {
		return nil, f.likeErr
	}
	f.likedBy, _ = objectid.ObjectIDFromHex(userID)
	f.likes = append(f.likes, post.Like{Username: f.likedBy})
	return f.likes, nil
}

func (f *postLikeRepository) Unlike(_ context.Context, _ string, userID string) ([]post.Like, error) {
	if f.unlikeErr != nil {
		return nil, f.unlikeErr
	}
	f.unlikedBy, _ = objectid.ObjectIDFromHex(userID)
	for i, like := range f.likes {
		if like.Username == f.unlikedBy {
			f.likes = append(f.likes[:i], f.likes[i+1:]...)
			break
		}
	}
	return f.likes, nil
}

func postLikeHandler(t *testing.T, repo *postLikeRepository, userID objectid.ObjectID, users user.Repository) http.Handler {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(nil, nil, nil, nil, nil, nil, nil, nil, repo, nil, users, service)
}

func postLikeToken(t *testing.T, userID objectid.ObjectID) string {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(userID.Hex(), "liker@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestLikePostUsesJWTUser(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	repo := &postLikeRepository{item: post.Post{ID: postID}}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := postLikeHandler(t, repo, userID, users)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/posts/like/"+postID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+postLikeToken(t, userID))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", res.Code, http.StatusOK, res.Body.String())
	}
	if repo.likedBy != userID || len(repo.likes) != 1 || repo.likes[0].Username != userID {
		t.Fatalf("unexpected likes: %+v", repo.likes)
	}
}

func TestLikePostAcceptsCookieAndMapsErrors(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "duplicate", err: post.ErrAlreadyLiked, want: http.StatusConflict},
		{name: "missing post", err: post.ErrNotFound, want: http.StatusNotFound},
		{name: "dependency", err: errors.New("postgres unavailable"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := postLikeHandler(t, &postLikeRepository{item: post.Post{ID: postID}, likeErr: tc.err}, userID, users)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/posts/like/"+postID.Hex(), nil)
			req.AddCookie(&http.Cookie{Name: "jwt", Value: postLikeToken(t, userID)})
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestLikePostRejectsInvalidIDAuthAndMethod(t *testing.T) {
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
		{name: "invalid id", method: http.MethodPost, path: "/api/v1/posts/like/nope", token: true, users: users, want: http.StatusBadRequest},
		{name: "missing auth", method: http.MethodPost, path: "/api/v1/posts/like/" + postID.Hex(), users: users, want: http.StatusUnauthorized},
		{name: "inactive user", method: http.MethodPost, path: "/api/v1/posts/like/" + postID.Hex(), token: true, users: &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: false}}}, want: http.StatusUnauthorized},
		{name: "wrong method", method: http.MethodPut, path: "/api/v1/posts/like/" + postID.Hex(), token: true, users: users, want: http.StatusMethodNotAllowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := postLikeHandler(t, &postLikeRepository{item: post.Post{ID: postID}}, userID, tc.users)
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

var _ post.Repository = (*postLikeRepository)(nil)
var _ post.Liker = (*postLikeRepository)(nil)
var _ post.Unliker = (*postLikeRepository)(nil)

func TestUnlikePostUsesJWTUser(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	repo := &postLikeRepository{item: post.Post{ID: postID}, likes: []post.Like{{Username: userID}}}
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	h := postLikeHandler(t, repo, userID, users)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/posts/unlike/"+postID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+postLikeToken(t, userID))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", res.Code, http.StatusOK, res.Body.String())
	}
	if repo.unlikedBy != userID || len(repo.likes) != 0 {
		t.Fatalf("unexpected likes after unlike: %+v", repo.likes)
	}
}

func TestUnlikePostAcceptsCookieAndMapsErrors(t *testing.T) {
	postID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "missing vote", err: post.ErrNotLiked, want: http.StatusNotFound},
		{name: "missing post", err: post.ErrNotFound, want: http.StatusNotFound},
		{name: "dependency", err: errors.New("postgres unavailable"), want: http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := postLikeHandler(t, &postLikeRepository{item: post.Post{ID: postID}, unlikeErr: tc.err}, userID, users)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/posts/unlike/"+postID.Hex(), nil)
			req.AddCookie(&http.Cookie{Name: "jwt", Value: postLikeToken(t, userID)})
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}

func TestUnlikePostRejectsInvalidIDAuthAndMethod(t *testing.T) {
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
		{name: "invalid id", method: http.MethodPost, path: "/api/v1/posts/unlike/nope", token: true, users: users, want: http.StatusBadRequest},
		{name: "missing auth", method: http.MethodPost, path: "/api/v1/posts/unlike/" + postID.Hex(), users: users, want: http.StatusUnauthorized},
		{name: "inactive user", method: http.MethodPost, path: "/api/v1/posts/unlike/" + postID.Hex(), token: true, users: &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: false}}}, want: http.StatusUnauthorized},
		{name: "wrong method", method: http.MethodPut, path: "/api/v1/posts/unlike/" + postID.Hex(), token: true, users: users, want: http.StatusMethodNotAllowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := postLikeHandler(t, &postLikeRepository{item: post.Post{ID: postID}}, userID, tc.users)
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
