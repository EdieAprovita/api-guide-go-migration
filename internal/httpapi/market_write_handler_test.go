package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/market"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type marketWriteRepository struct{ item market.Market }

func (r *marketWriteRepository) FindByID(context.Context, string) (market.Market, error) {
	if r.item.ID.IsZero() {
		return market.Market{}, market.ErrNotFound
	}
	return r.item, nil
}
func (r *marketWriteRepository) List(context.Context) ([]market.Market, error) {
	return []market.Market{r.item}, nil
}
func (r *marketWriteRepository) Ready(context.Context) error { return nil }
func (r *marketWriteRepository) Create(_ context.Context, item market.Market) (market.Market, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	r.item = item
	return item, nil
}
func (r *marketWriteRepository) Update(_ context.Context, id string, patch market.UpdatePatch) (market.Market, error) {
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return market.Market{}, market.ErrNotFound
	}
	if patch.MarketName != nil {
		r.item.MarketName = *patch.MarketName
	}
	return r.item, nil
}
func (r *marketWriteRepository) Delete(_ context.Context, id string) (market.Market, error) {
	if r.item.ID.IsZero() || r.item.ID.Hex() != id {
		return market.Market{}, market.ErrNotFound
	}
	item := r.item
	r.item = market.Market{}
	return item, nil
}

func marketWriteHandler(t *testing.T, repo *marketWriteRepository, current user.User) (*auth.Service, http.Handler) {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	users := &fakeUserRepository{users: map[string]user.User{current.ID.Hex(): current}}
	return service, NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, repo, nil, nil, nil, nil, nil, nil, users, service)
}

func TestMarketCRUDUsesJWTAndAdmin(t *testing.T) {
	userID := objectid.NewObjectID()
	repo := &marketWriteRepository{}
	service, h := marketWriteHandler(t, repo, user.User{ID: userID, IsActive: true})
	token, _ := service.Issue(userID.Hex(), "market@example.com", "user")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/markets", strings.NewReader(`{"marketName":"Mercado temporal","address":"Centro","image":"market.png","typeMarket":"Local"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated || repo.item.Author != userID {
		t.Fatalf("create status=%d item=%+v", res.Code, repo.item)
	}

	adminID := objectid.NewObjectID()
	service, h = marketWriteHandler(t, repo, user.User{ID: adminID, IsActive: true, IsAdmin: true})
	token, _ = service.Issue(adminID.Hex(), "admin@example.com", "admin")
	req = httptest.NewRequest(http.MethodPut, "/api/v1/markets/"+repo.item.ID.Hex(), strings.NewReader(`{"marketName":"Mercado actualizado"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK || repo.item.MarketName != "Mercado actualizado" {
		t.Fatalf("update status=%d item=%+v", res.Code, repo.item)
	}
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/markets/"+repo.item.ID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestMarketWriteRejectsInvalidAndNonAdmin(t *testing.T) {
	userID := objectid.NewObjectID()
	service, h := marketWriteHandler(t, &marketWriteRepository{}, user.User{ID: userID, IsActive: true})
	token, _ := service.Issue(userID.Hex(), "market@example.com", "user")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/markets", strings.NewReader(`{"marketName":"x"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("invalid create status=%d", res.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/v1/markets", strings.NewReader(`{"marketName":"x","location":{"type":"Point","coordinates":[-99.1]}}`))
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("one-coordinate location status=%d, want 400", res.Code)
	}
	id := objectid.NewObjectID()
	service, h = marketWriteHandler(t, &marketWriteRepository{item: market.Market{ID: id}}, user.User{ID: userID, IsActive: true})
	token, _ = service.Issue(userID.Hex(), "market@example.com", "user")
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/markets/"+id.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("non-admin status=%d", res.Code)
	}
}
