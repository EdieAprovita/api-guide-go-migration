package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/doctor"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type doctorWriteRepository struct{ item doctor.Doctor }

func (r *doctorWriteRepository) FindByID(context.Context, string) (doctor.Doctor, error) {
	if r.item.ID.IsZero() {
		return doctor.Doctor{}, doctor.ErrNotFound
	}
	return r.item, nil
}
func (r *doctorWriteRepository) List(context.Context) ([]doctor.Doctor, error) {
	return []doctor.Doctor{r.item}, nil
}
func (r *doctorWriteRepository) Ready(context.Context) error { return nil }
func (r *doctorWriteRepository) Create(_ context.Context, item doctor.Doctor) (doctor.Doctor, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	r.item = item
	return item, nil
}
func (r *doctorWriteRepository) Update(_ context.Context, id string, patch doctor.UpdatePatch) (doctor.Doctor, error) {
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return doctor.Doctor{}, doctor.ErrNotFound
	}
	if patch.Specialty != nil {
		r.item.Specialty = *patch.Specialty
	}
	return r.item, nil
}
func (r *doctorWriteRepository) Delete(_ context.Context, id string) (doctor.Doctor, error) {
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return doctor.Doctor{}, doctor.ErrNotFound
	}
	item := r.item
	r.item = doctor.Doctor{}
	return item, nil
}

func doctorWriteHandler(t *testing.T, repo *doctorWriteRepository, current user.User) (*auth.Service, http.Handler) {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	users := &fakeUserRepository{users: map[string]user.User{current.ID.Hex(): current}}
	return service, NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, repo, nil, nil, nil, nil, nil, nil, nil, users, service)
}

func TestDoctorCRUDUsesJWTAndAdmin(t *testing.T) {
	userID := objectid.NewObjectID()
	repo := &doctorWriteRepository{}
	service, h := doctorWriteHandler(t, repo, user.User{ID: userID, IsActive: true})
	token, _ := service.Issue(userID.Hex(), "doctor@example.com", "user")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/doctors", strings.NewReader(`{"doctorName":"Doctor temporal","address":"Centro","image":"doctor.png","specialty":"General"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated || repo.item.Author != userID {
		t.Fatalf("create status=%d item=%+v", res.Code, repo.item)
	}

	adminID := objectid.NewObjectID()
	service, h = doctorWriteHandler(t, repo, user.User{ID: adminID, IsActive: true, IsAdmin: true})
	token, _ = service.Issue(adminID.Hex(), "admin@example.com", "admin")
	req = httptest.NewRequest(http.MethodPut, "/api/v1/doctors/"+repo.item.ID.Hex(), strings.NewReader(`{"specialty":"Cardiología"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK || repo.item.Specialty != "Cardiología" {
		t.Fatalf("update status=%d item=%+v", res.Code, repo.item)
	}
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/doctors/"+repo.item.ID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestDoctorWriteRejectsInvalidAndNonAdmin(t *testing.T) {
	userID := objectid.NewObjectID()
	service, h := doctorWriteHandler(t, &doctorWriteRepository{}, user.User{ID: userID, IsActive: true})
	token, _ := service.Issue(userID.Hex(), "doctor@example.com", "user")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/doctors", strings.NewReader(`{"doctorName":"x"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("invalid create status=%d", res.Code)
	}
	id := objectid.NewObjectID()
	service, h = doctorWriteHandler(t, &doctorWriteRepository{item: doctor.Doctor{ID: id}}, user.User{ID: userID, IsActive: true})
	token, _ = service.Issue(userID.Hex(), "doctor@example.com", "user")
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/doctors/"+id.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("non-admin status=%d", res.Code)
	}
}
