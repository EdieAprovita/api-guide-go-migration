package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/profession"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type professionWriteRepository struct{ item profession.Profession }

func (r *professionWriteRepository) FindByID(context.Context, string) (profession.Profession, error) {
	if r.item.ID.IsZero() {
		return profession.Profession{}, profession.ErrNotFound
	}
	return r.item, nil
}
func (r *professionWriteRepository) List(context.Context) ([]profession.Profession, error) {
	return []profession.Profession{r.item}, nil
}
func (r *professionWriteRepository) Ready(context.Context) error { return nil }
func (r *professionWriteRepository) Create(_ context.Context, item profession.Profession) (profession.Profession, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	r.item = item
	return item, nil
}
func (r *professionWriteRepository) Update(_ context.Context, id string, patch profession.UpdatePatch) (profession.Profession, error) {
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return profession.Profession{}, profession.ErrNotFound
	}
	if patch.ProfessionName != nil {
		r.item.ProfessionName = *patch.ProfessionName
	}
	if patch.Specialty != nil {
		r.item.Specialty = *patch.Specialty
	}
	return r.item, nil
}
func (r *professionWriteRepository) Delete(_ context.Context, id string) (profession.Profession, error) {
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return profession.Profession{}, profession.ErrNotFound
	}
	item := r.item
	r.item = profession.Profession{}
	return item, nil
}

func professionWriteHandler(t *testing.T, repo *professionWriteRepository, current user.User) (*auth.Service, http.Handler) {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	users := &fakeUserRepository{users: map[string]user.User{current.ID.Hex(): current}}
	return service, NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, repo, nil, nil, nil, nil, users, service)
}

func TestProfessionCRUDUsesJWTAndAdmin(t *testing.T) {
	userID := objectid.NewObjectID()
	repo := &professionWriteRepository{}
	service, h := professionWriteHandler(t, repo, user.User{ID: userID, IsActive: true})
	token, _ := service.Issue(userID.Hex(), "profession@example.com", "user")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/professions", strings.NewReader(`{"professionName":"Chef","address":"Centro","specialty":"Cocina","author":"spoofed"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("unknown author status = %d", res.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/professions", strings.NewReader(`{"professionName":"Chef","address":"Centro","specialty":"Cocina"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated || repo.item.Author != userID {
		t.Fatalf("create status=%d item=%+v", res.Code, repo.item)
	}

	adminID := objectid.NewObjectID()
	repo.item.ID = objectid.NewObjectID()
	service, h = professionWriteHandler(t, repo, user.User{ID: adminID, IsActive: true, IsAdmin: true})
	token, _ = service.Issue(adminID.Hex(), "admin@example.com", "admin")
	req = httptest.NewRequest(http.MethodPut, "/api/v1/professions/"+repo.item.ID.Hex(), strings.NewReader(`{"specialty":"Panadería"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK || repo.item.Specialty != "Panadería" {
		t.Fatalf("update status=%d item=%+v", res.Code, repo.item)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/v1/professions/"+repo.item.ID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestProfessionUpdateRejectsNonAdminAndInvalidID(t *testing.T) {
	id := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	service, h := professionWriteHandler(t, &professionWriteRepository{item: profession.Profession{ID: id}}, user.User{ID: userID, IsActive: true})
	token, _ := service.Issue(userID.Hex(), "user@example.com", "user")
	req := httptest.NewRequest(http.MethodPut, "/api/v1/professions/"+id.Hex(), strings.NewReader(`{"specialty":"x"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("non-admin status=%d", res.Code)
	}

	adminID := objectid.NewObjectID()
	service, h = professionWriteHandler(t, &professionWriteRepository{}, user.User{ID: adminID, IsActive: true, IsAdmin: true})
	token, _ = service.Issue(adminID.Hex(), "admin@example.com", "admin")
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/professions/not-an-id", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status=%d", res.Code)
	}
}
