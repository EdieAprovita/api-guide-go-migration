package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
)

type fakeSanctuaryRepository struct {
	item     sanctuary.Sanctuary
	findErr  error
	readyErr error
}

func (f fakeSanctuaryRepository) FindByID(_ context.Context, _ string) (sanctuary.Sanctuary, error) {
	if f.findErr != nil {
		return sanctuary.Sanctuary{}, f.findErr
	}
	if f.item.ID.IsZero() {
		return sanctuary.Sanctuary{}, sanctuary.ErrNotFound
	}
	return f.item, nil
}

func (f fakeSanctuaryRepository) Ready(context.Context) error { return f.readyErr }

func sanctuaryHandler(repo sanctuary.Repository) http.Handler {
	return NewHandlerWithCatalogAndSanctuary(fakeRepository{}, nil, nil, nil, nil, nil, repo)
}

func TestSanctuaryByID(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	sanctuaryHandler(fakeSanctuaryRepository{item: sanctuary.Sanctuary{ID: id, SanctuaryName: "Hogar Verde"}}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/sanctuaries/"+id.Hex(), nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}

func TestSanctuaryByIDValidationAndNotFound(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		want int
	}{
		{name: "invalid id", path: "/api/v1/sanctuaries/nope", want: http.StatusNotFound},
		{name: "missing document", path: "/api/v1/sanctuaries/" + objectid.NewObjectID().Hex(), want: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			sanctuaryHandler(fakeSanctuaryRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
			if res.Code != test.want {
				t.Fatalf("status = %d, want %d", res.Code, test.want)
			}
		})
	}
}

func TestSanctuaryByIDDependencyFailure(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	sanctuaryHandler(fakeSanctuaryRepository{findErr: errors.New("postgres unavailable")}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/sanctuaries/"+id.Hex(), nil))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusInternalServerError)
	}
}

func TestSanctuaryByIDNotModified(t *testing.T) {
	id := objectid.NewObjectID()
	h := sanctuaryHandler(fakeSanctuaryRepository{item: sanctuary.Sanctuary{ID: id, SanctuaryName: "Hogar Verde"}})
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/v1/sanctuaries/"+id.Hex(), nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/sanctuaries/"+id.Hex(), nil)
	req.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	h.ServeHTTP(second, req)
	if second.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", second.Code, http.StatusOK)
	}
}

var _ sanctuary.Repository = fakeSanctuaryRepository{}
