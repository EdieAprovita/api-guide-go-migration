package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/professionalprofile"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type profileWriteRepository struct {
	item professionalprofile.ProfessionalProfile
}

func (r *profileWriteRepository) FindByID(context.Context, string) (professionalprofile.ProfessionalProfile, error) {
	if r.item.ID.IsZero() {
		return professionalprofile.ProfessionalProfile{}, professionalprofile.ErrNotFound
	}
	return r.item, nil
}
func (r *profileWriteRepository) List(context.Context) ([]professionalprofile.ProfessionalProfile, error) {
	return []professionalprofile.ProfessionalProfile{r.item}, nil
}
func (r *profileWriteRepository) Ready(context.Context) error { return nil }
func (r *profileWriteRepository) Create(_ context.Context, item professionalprofile.ProfessionalProfile) (professionalprofile.ProfessionalProfile, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	r.item = item
	return item, nil
}
func (r *profileWriteRepository) Update(_ context.Context, id, ownerID string, patch professionalprofile.UpdatePatch) (professionalprofile.ProfessionalProfile, error) {
	if r.item.ID.IsZero() || r.item.ID.Hex() != id || r.item.User.Hex() != ownerID {
		return professionalprofile.ProfessionalProfile{}, professionalprofile.ErrNotFound
	}
	if patch.Social != nil {
		r.item.Social = *patch.Social
	}
	return r.item, nil
}
func (r *profileWriteRepository) Delete(_ context.Context, id string) (professionalprofile.ProfessionalProfile, error) {
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return professionalprofile.ProfessionalProfile{}, professionalprofile.ErrNotFound
	}
	item := r.item
	r.item = professionalprofile.ProfessionalProfile{}
	return item, nil
}

func profileWriteHandler(t *testing.T, repo *profileWriteRepository, current user.User) (*auth.Service, http.Handler) {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	users := &fakeUserRepository{users: map[string]user.User{current.ID.Hex(): current}}
	return service, NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, repo, nil, nil, users, service)
}

func TestProfessionalProfileCRUDUsesProfessionalRole(t *testing.T) {
	userID := objectid.NewObjectID()
	repo := &profileWriteRepository{}
	service, h := profileWriteHandler(t, repo, user.User{ID: userID, IsActive: true, Role: "professional"})
	token, _ := service.Issue(userID.Hex(), "professional@example.com", "professional")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/professionalProfile", strings.NewReader(`{"skills":[],"experience":[],"education":[],"social":[]}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated || repo.item.User != userID {
		t.Fatalf("create status=%d item=%+v", res.Code, repo.item)
	}
	req = httptest.NewRequest(http.MethodPut, "/api/v1/professionalProfile/"+repo.item.ID.Hex(), strings.NewReader(`{"social":[{"linkedin":"example"}]}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK || len(repo.item.Social) != 1 {
		t.Fatalf("update status=%d item=%+v", res.Code, repo.item)
	}

	adminID := objectid.NewObjectID()
	service, h = profileWriteHandler(t, repo, user.User{ID: adminID, IsActive: true, Role: "professional", IsAdmin: true})
	token, _ = service.Issue(adminID.Hex(), "admin@example.com", "professional")
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/professionalProfile/"+repo.item.ID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestProfessionalProfileRequiresProfessionalRole(t *testing.T) {
	userID := objectid.NewObjectID()
	service, h := profileWriteHandler(t, &profileWriteRepository{}, user.User{ID: userID, IsActive: true, Role: "user"})
	token, _ := service.Issue(userID.Hex(), "user@example.com", "user")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/professionalProfile", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("role status=%d", res.Code)
	}
}

func TestProfessionalProfileUpdateRejectsAnotherOwner(t *testing.T) {
	ownerID, otherID := objectid.NewObjectID(), objectid.NewObjectID()
	profileID := objectid.NewObjectID()
	repo := &profileWriteRepository{item: professionalprofile.ProfessionalProfile{ID: profileID, User: ownerID}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	other := user.User{ID: otherID, IsActive: true, Role: "professional"}
	token, err := service.Issue(otherID.Hex(), "other@example.com", other.Role)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, repo, nil, nil, &fakeUserRepository{users: map[string]user.User{otherID.Hex(): other}}, service)
	request := httptest.NewRequest(http.MethodPut, "/api/v1/professionalProfile/"+profileID.Hex(), strings.NewReader(`{"social":[{"linkedin":"other"}]}`))
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound || len(repo.item.Social) != 0 {
		t.Fatalf("status=%d body=%s profile=%+v", response.Code, response.Body.String(), repo.item)
	}
}
