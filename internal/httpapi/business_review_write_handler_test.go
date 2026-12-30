package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type businessReviewRepository struct {
	item business.Business
}

func (r businessReviewRepository) FindByID(context.Context, string) (business.Business, error) {
	if r.item.ID.IsZero() {
		return business.Business{}, business.ErrNotFound
	}
	return r.item, nil
}

func (businessReviewRepository) Ready(context.Context) error { return nil }

func TestCreateBusinessReviewUsesJWTAndSupportsLegacyAlias(t *testing.T) {
	businessID := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	reviews := &restaurantReviewCreator{}
	users := &fakeUserRepository{users: map[string]user.User{
		userID.Hex(): {ID: userID, IsActive: true},
	}}
	service := testReviewAuthService(t)
	h := NewHandlerWithCatalogAndReviewAndAuth(
		fakeRepository{}, businessReviewRepository{item: business.Business{ID: businessID}},
		nil, nil, nil, nil, nil, nil, nil,
		reviews, users, service,
	)

	for _, path := range []string{
		"/api/v1/businesses/" + businessID.Hex() + "/reviews",
		"/api/v1/businesses/add-review/" + businessID.Hex(),
	} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"rating":5,"title":"Buen negocio","content":"Regresaría sin dudarlo"}`))
		req.Header.Set("Authorization", "Bearer "+reviewCreateToken(t, userID.Hex()))
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("path %s: status=%d body=%s", path, res.Code, res.Body.String())
		}
		if reviews.created.Author != userID || reviews.created.Entity != businessID || reviews.created.EntityType != "Business" {
			t.Fatalf("path %s: unexpected review=%+v", path, reviews.created)
		}
	}
}

func TestCreateBusinessReviewRejectsInvalidID(t *testing.T) {
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{
		userID.Hex(): {ID: userID, IsActive: true},
	}}
	h := NewHandlerWithCatalogAndReviewAndAuth(
		fakeRepository{}, businessReviewRepository{item: business.Business{ID: objectid.NewObjectID()}},
		nil, nil, nil, nil, nil, nil, nil,
		&restaurantReviewCreator{}, users, testReviewAuthService(t),
	)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/businesses/not-an-id/reviews", strings.NewReader(`{"rating":5,"title":"x","content":"y"}`))
	req.Header.Set("Authorization", "Bearer "+reviewCreateToken(t, userID.Hex()))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s, want %d", res.Code, res.Body.String(), http.StatusBadRequest)
	}
}
