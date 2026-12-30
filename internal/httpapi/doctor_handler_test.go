package httpapi

import (
	"context"
	"encoding/json"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/doctor"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
)

type fakeDoctorRepository struct {
	item  doctor.Doctor
	items []doctor.Doctor
}

func (f fakeDoctorRepository) FindByID(context.Context, string) (doctor.Doctor, error) {
	if f.item.ID.IsZero() {
		return doctor.Doctor{}, doctor.ErrNotFound
	}
	return f.item, nil
}

func (fakeDoctorRepository) Ready(context.Context) error                     { return nil }
func (f fakeDoctorRepository) List(context.Context) ([]doctor.Doctor, error) { return f.items, nil }

func TestDoctorList(t *testing.T) {
	h := NewHandlerWithCatalog(fakeRepository{}, nil, fakeDoctorRepository{items: []doctor.Doctor{{DoctorName: "Dra. Verde"}}})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/doctors/", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	var body struct {
		Success bool            `json:"success"`
		Message string          `json:"message"`
		Data    []doctor.Doctor `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || body.Message != "Doctors fetched successfully" || len(body.Data) != 1 {
		t.Fatalf("unexpected response: %+v", body)
	}
}

func TestDoctorByID(t *testing.T) {
	id := objectid.NewObjectID()
	h := NewHandlerWithCatalog(fakeRepository{}, nil, fakeDoctorRepository{item: doctor.Doctor{ID: id, DoctorName: "Dra. Verde"}})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/doctors/"+id.Hex(), nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d", res.Code)
	}
}

func TestDoctorByIDValidationAndNotFound(t *testing.T) {
	h := NewHandlerWithCatalog(fakeRepository{}, nil, fakeDoctorRepository{})
	for _, test := range []struct {
		path   string
		status int
	}{
		{"/api/v1/doctors/not-an-object-id", http.StatusBadRequest},
		{"/api/v1/doctors/" + objectid.NewObjectID().Hex(), http.StatusNotFound},
	} {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
		if res.Code != test.status {
			t.Errorf("%s status = %d, want %d", test.path, res.Code, test.status)
		}
	}
}

var _ business.Repository = fakeBusinessRepository{}
var _ doctor.Repository = fakeDoctorRepository{}
var _ restaurant.Repository = fakeRepository{}
