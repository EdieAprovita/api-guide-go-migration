package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type sanctuaryWriteRepository struct{ item sanctuary.Sanctuary }

func (r *sanctuaryWriteRepository) FindByID(context.Context, string) (sanctuary.Sanctuary, error) {
	if r.item.ID.IsZero() {
		return sanctuary.Sanctuary{}, sanctuary.ErrNotFound
	}
	return r.item, nil
}
func (r *sanctuaryWriteRepository) List(context.Context) ([]sanctuary.Sanctuary, error) {
	return []sanctuary.Sanctuary{r.item}, nil
}
func (r *sanctuaryWriteRepository) Ready(context.Context) error { return nil }
func (r *sanctuaryWriteRepository) Create(_ context.Context, item sanctuary.Sanctuary) (sanctuary.Sanctuary, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	r.item = item
	return item, nil
}
func (r *sanctuaryWriteRepository) Update(_ context.Context, id string, patch sanctuary.UpdatePatch) (sanctuary.Sanctuary, error) {
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return sanctuary.Sanctuary{}, sanctuary.ErrNotFound
	}
	if patch.TypeofSanctuary != nil {
		r.item.TypeofSanctuary = *patch.TypeofSanctuary
	}
	return r.item, nil
}
func (r *sanctuaryWriteRepository) Delete(_ context.Context, id string) (sanctuary.Sanctuary, error) {
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return sanctuary.Sanctuary{}, sanctuary.ErrNotFound
	}
	item := r.item
	r.item = sanctuary.Sanctuary{}
	return item, nil
}

func sanctuaryWriteHandler(t *testing.T, repo *sanctuaryWriteRepository, current user.User) (*auth.Service, http.Handler) {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	users := &fakeUserRepository{users: map[string]user.User{current.ID.Hex(): current}}
	return service, NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, repo, nil, nil, nil, users, service)
}

func TestSanctuaryCRUDUsesJWTAndAdmin(t *testing.T) {
	userID := objectid.NewObjectID()
	repo := &sanctuaryWriteRepository{}
	service, h := sanctuaryWriteHandler(t, repo, user.User{ID: userID, IsActive: true})
	token, _ := service.Issue(userID.Hex(), "sanctuary@example.com", "user")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sanctuaries", strings.NewReader(`{"sanctuaryName":"Refugio temporal","image":"sanctuary.png","typeofSanctuary":"Fauna","animals":[],"capacity":10,"caretakers":[]}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated || repo.item.Author != userID {
		t.Fatalf("create status=%d item=%+v", res.Code, repo.item)
	}

	adminID := objectid.NewObjectID()
	service, h = sanctuaryWriteHandler(t, repo, user.User{ID: adminID, IsActive: true, IsAdmin: true})
	token, _ = service.Issue(adminID.Hex(), "admin@example.com", "admin")
	req = httptest.NewRequest(http.MethodPut, "/api/v1/sanctuaries/"+repo.item.ID.Hex(), strings.NewReader(`{"typeofSanctuary":"Rescate"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK || repo.item.TypeofSanctuary != "Rescate" {
		t.Fatalf("update status=%d item=%+v", res.Code, repo.item)
	}
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/sanctuaries/"+repo.item.ID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestSanctuaryWriteRejectsInvalidAndNonAdmin(t *testing.T) {
	userID := objectid.NewObjectID()
	service, h := sanctuaryWriteHandler(t, &sanctuaryWriteRepository{}, user.User{ID: userID, IsActive: true})
	token, _ := service.Issue(userID.Hex(), "sanctuary@example.com", "user")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sanctuaries", strings.NewReader(`{"sanctuaryName":"x"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("invalid create status=%d", res.Code)
	}
	id := objectid.NewObjectID()
	service, h = sanctuaryWriteHandler(t, &sanctuaryWriteRepository{item: sanctuary.Sanctuary{ID: id}}, user.User{ID: userID, IsActive: true})
	token, _ = service.Issue(userID.Hex(), "sanctuary@example.com", "user")
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/sanctuaries/"+id.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("non-admin status=%d", res.Code)
	}
}
