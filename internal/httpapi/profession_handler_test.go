package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/profession"
)

type fakeProfessionRepository struct {
	item     profession.Profession
	findErr  error
	readyErr error
}

func (f fakeProfessionRepository) FindByID(_ context.Context, _ string) (profession.Profession, error) {
	if f.findErr != nil {
		return profession.Profession{}, f.findErr
	}
	if f.item.ID.IsZero() {
		return profession.Profession{}, profession.ErrNotFound
	}
	return f.item, nil
}

func (f fakeProfessionRepository) Ready(context.Context) error { return f.readyErr }

func professionHandler(repo profession.Repository) http.Handler {
	return NewHandlerWithCatalogAndProfession(fakeRepository{}, nil, nil, nil, nil, repo)
}

func TestProfessionByID(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	professionHandler(fakeProfessionRepository{item: profession.Profession{ID: id, ProfessionName: "Chef"}}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/professions/"+id.Hex(), nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}

func TestProfessionByIDValidationAndNotFound(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		want int
	}{
		{name: "invalid id", path: "/api/v1/professions/nope", want: http.StatusNotFound},
		{name: "missing document", path: "/api/v1/professions/" + objectid.NewObjectID().Hex(), want: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			professionHandler(fakeProfessionRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
			if res.Code != test.want {
				t.Fatalf("status = %d, want %d", res.Code, test.want)
			}
		})
	}
}

func TestProfessionByIDDependencyFailure(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	professionHandler(fakeProfessionRepository{findErr: errors.New("postgres unavailable")}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/professions/"+id.Hex(), nil))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusInternalServerError)
	}
}

func TestProfessionByIDNotModified(t *testing.T) {
	id := objectid.NewObjectID()
	h := professionHandler(fakeProfessionRepository{item: profession.Profession{ID: id, ProfessionName: "Chef"}})
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/v1/professions/"+id.Hex(), nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/professions/"+id.Hex(), nil)
	req.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	h.ServeHTTP(second, req)
	if second.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", second.Code, http.StatusOK)
	}
}

var _ profession.Repository = fakeProfessionRepository{}
