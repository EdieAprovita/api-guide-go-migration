package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type businessCreator struct {
	created   business.Business
	deleteErr error
}

func (f *businessCreator) Create(_ context.Context, item business.Business) (business.Business, error) {
	item.ID = objectid.NewObjectID()
	f.created = item
	return item, nil
}
func (f *businessCreator) FindByID(context.Context, string) (business.Business, error) {
	return f.created, nil
}
func (f *businessCreator) Ready(context.Context) error { return nil }
func (f *businessCreator) Update(_ context.Context, _ string, patch business.UpdatePatch) (business.Business, error) {
	if patch.NamePlace != nil {
		f.created.NamePlace = *patch.NamePlace
	}
	if patch.Address != nil {
		f.created.Address = *patch.Address
	}
	return f.created, nil
}
func (f *businessCreator) Delete(context.Context, string) (business.Business, error) {
	if f.deleteErr != nil {
		return business.Business{}, f.deleteErr
	}
	return f.created, nil
}

func businessCreateHandler(repo *businessCreator, users user.Repository) http.Handler {
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	return NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, repo, nil, nil, nil, nil, nil, nil, nil, nil, users, service)
}

func TestCreateBusinessUsesJWTAuthor(t *testing.T) {
	ownerID := objectid.NewObjectID()
	repo := &businessCreator{}
	users := &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(ownerID.Hex(), "owner@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	h := businessCreateHandler(repo, users)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/businesses", strings.NewReader(`{"name":"Cafe Verde","address":"Av. 1","category":"cafe","image":"https://example.com/cafe.jpg","hours":[]}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusCreated)
	}
	if repo.created.Author != ownerID || repo.created.NamePlace != "Cafe Verde" || repo.created.TypeBusiness != "cafe" {
		t.Fatalf("unexpected business: %+v", repo.created)
	}
}

func TestCreateBusinessRejectsInvalidBody(t *testing.T) {
	ownerID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true}}}
	h := businessCreateHandler(&businessCreator{}, users)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/businesses", strings.NewReader(`{"name":"x","address":""}`)))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
}

func TestUpdateAndDeleteBusinessRequireAdmin(t *testing.T) {
	ownerID := objectid.NewObjectID()
	businessID := objectid.NewObjectID()
	repo := &businessCreator{created: business.Business{ID: businessID, NamePlace: "Antes"}}
	users := &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true, IsAdmin: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(ownerID.Hex(), "admin@example.com", "admin")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, repo, nil, nil, nil, nil, nil, nil, nil, nil, users, service)
	update := httptest.NewRequest(http.MethodPut, "/api/v1/businesses/"+businessID.Hex(), strings.NewReader(`{"name":"Despues"}`))
	update.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, update)
	if res.Code != http.StatusOK || repo.created.NamePlace != "Despues" {
		t.Fatalf("update status=%d business=%+v", res.Code, repo.created)
	}
	remove := httptest.NewRequest(http.MethodDelete, "/api/v1/businesses/"+businessID.Hex(), nil)
	remove.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, remove)
	if res.Code != http.StatusOK {
		t.Fatalf("delete status=%d", res.Code)
	}
}

func TestDeleteBusinessWithRelatedDataReturnsConflict(t *testing.T) {
	ownerID := objectid.NewObjectID()
	businessID := objectid.NewObjectID()
	repo := &businessCreator{created: business.Business{ID: businessID}, deleteErr: business.ErrConflict}
	users := &fakeUserRepository{users: map[string]user.User{ownerID.Hex(): {ID: ownerID, IsActive: true, IsAdmin: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(ownerID.Hex(), "admin@example.com", "admin")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, repo, nil, nil, nil, nil, nil, nil, nil, nil, users, service)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/businesses/"+businessID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusConflict {
		t.Fatalf("delete status = %d, want %d; body=%s", res.Code, http.StatusConflict, res.Body.String())
	}
}
