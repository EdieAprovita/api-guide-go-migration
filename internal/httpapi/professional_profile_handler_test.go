package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/professionalprofile"
)

type fakeProfessionalProfileRepository struct {
	item     professionalprofile.ProfessionalProfile
	findErr  error
	readyErr error
}

func (f fakeProfessionalProfileRepository) FindByID(_ context.Context, _ string) (professionalprofile.ProfessionalProfile, error) {
	if f.findErr != nil {
		return professionalprofile.ProfessionalProfile{}, f.findErr
	}
	if f.item.ID.IsZero() {
		return professionalprofile.ProfessionalProfile{}, professionalprofile.ErrNotFound
	}
	return f.item, nil
}

func (f fakeProfessionalProfileRepository) Ready(context.Context) error { return f.readyErr }

func professionalProfileHandler(repo professionalprofile.Repository) http.Handler {
	return NewHandlerWithCatalogAndProfessionalProfile(fakeRepository{}, nil, nil, nil, nil, nil, nil, repo)
}

func TestProfessionalProfileByID(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	professionalProfileHandler(fakeProfessionalProfileRepository{item: professionalprofile.ProfessionalProfile{ID: id, User: objectid.NewObjectID()}}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/professionalProfile/"+id.Hex(), nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}

func TestProfessionalProfileByIDValidationAndNotFound(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		want int
	}{
		{name: "invalid id", path: "/api/v1/professionalProfile/nope", want: http.StatusNotFound},
		{name: "missing document", path: "/api/v1/professionalProfile/" + objectid.NewObjectID().Hex(), want: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			professionalProfileHandler(fakeProfessionalProfileRepository{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
			if res.Code != test.want {
				t.Fatalf("status = %d, want %d", res.Code, test.want)
			}
		})
	}
}

func TestProfessionalProfileByIDDependencyFailure(t *testing.T) {
	id := objectid.NewObjectID()
	res := httptest.NewRecorder()
	professionalProfileHandler(fakeProfessionalProfileRepository{findErr: errors.New("postgres unavailable")}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/professionalProfile/"+id.Hex(), nil))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusInternalServerError)
	}
}

func TestProfessionalProfileByIDNotModified(t *testing.T) {
	id := objectid.NewObjectID()
	h := professionalProfileHandler(fakeProfessionalProfileRepository{item: professionalprofile.ProfessionalProfile{ID: id}})
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/v1/professionalProfile/"+id.Hex(), nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/professionalProfile/"+id.Hex(), nil)
	req.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	h.ServeHTTP(second, req)
	if second.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", second.Code, http.StatusOK)
	}
}

var _ professionalprofile.Repository = fakeProfessionalProfileRepository{}
