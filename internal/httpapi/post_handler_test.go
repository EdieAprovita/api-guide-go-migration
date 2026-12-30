package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/post"
)

type fakePostRepository struct {
	item     post.Post
	findErr  error
	readyErr error
	items    []post.Post
}

func (f fakePostRepository) FindByID(_ context.Context, _ string) (post.Post, error) {
	if f.findErr != nil {
		return post.Post{}, f.findErr
	}
	if f.item.ID.IsZero() {
		return post.Post{}, post.ErrNotFound
	}
	return f.item, nil
}

func (f fakePostRepository) Ready(context.Context) error               { return f.readyErr }
func (f fakePostRepository) List(context.Context) ([]post.Post, error) { return f.items, nil }

func TestPostList(t *testing.T) {
	h := postHandler(fakePostRepository{items: []post.Post{{Text: "Hola", Likes: []post.Like{}, Comments: []post.Comment{}}}})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/posts/", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	var body struct {
		Success bool        `json:"success"`
		Message string      `json:"message"`
		Data    []post.Post `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || body.Message != "Posts fetched successfully" || len(body.Data) != 1 {
		t.Fatalf("unexpected response: %+v", body)
	}
}

func postHandler(repo post.Repository) http.Handler {
	return NewHandlerWithCatalogAndPost(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, repo)
}

func TestPostByID(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	postHandler(fakePostRepository{item: post.Post{ID: id, Text: "Hola", Likes: []post.Like{}, Comments: []post.Comment{}}}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/posts/"+id.Hex(), nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}

func TestPostByIDValidationAndNotFound(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		want int
	}{
		{name: "invalid id", path: "/api/v1/posts/nope", want: http.StatusNotFound},
		{name: "missing document", path: "/api/v1/posts/" + objectid.NewObjectID().Hex(), want: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			postHandler(fakePostRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
			if res.Code != test.want {
				t.Fatalf("status = %d, want %d", res.Code, test.want)
			}
		})
	}
}

func TestPostByIDDependencyFailure(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	postHandler(fakePostRepository{findErr: errors.New("postgres unavailable")}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/posts/"+id.Hex(), nil))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusInternalServerError)
	}
}

func TestPostByIDNotModified(t *testing.T) {
	id := objectid.NewObjectID()
	h := postHandler(fakePostRepository{item: post.Post{ID: id, Text: "Hola", Likes: []post.Like{}, Comments: []post.Comment{}}})
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/v1/posts/"+id.Hex(), nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/posts/"+id.Hex(), nil)
	req.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	h.ServeHTTP(second, req)
	if second.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", second.Code, http.StatusOK)
	}
}

var _ post.Repository = fakePostRepository{}
