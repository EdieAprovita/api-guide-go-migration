package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
)

type fakeBusinessRepository struct{ item business.Business }

func (f fakeBusinessRepository) FindByID(context.Context, string) (business.Business, error) {
	if f.item.ID.IsZero() {
		return business.Business{}, business.ErrNotFound
	}
	return f.item, nil
}

func (fakeBusinessRepository) Ready(context.Context) error { return nil }

func TestBusinessByID(t *testing.T) {
	id := objectid.NewObjectID()
	h := NewHandler(fakeRepository{}, fakeBusinessRepository{item: business.Business{ID: id, NamePlace: "Mercado Verde"}})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/businesses/"+id.Hex(), nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d", res.Code)
	}
	if res.Header().Get("ETag") == "" {
		t.Fatal("missing ETag")
	}
}

func TestBusinessByIDValidationAndNotFound(t *testing.T) {
	h := NewHandler(fakeRepository{}, fakeBusinessRepository{})
	for _, test := range []struct {
		path   string
		status int
	}{
		{"/api/v1/businesses/not-an-object-id", http.StatusNotFound},
		{"/api/v1/businesses/" + objectid.NewObjectID().Hex(), http.StatusNotFound},
	} {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
		if res.Code != test.status {
			t.Errorf("%s status = %d, want %d", test.path, res.Code, test.status)
		}
	}
}

var _ business.Repository = fakeBusinessRepository{}
var _ restaurant.Repository = fakeRepository{}
