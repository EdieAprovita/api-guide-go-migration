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
	"github.com/eacm/api-guide-go-migration/internal/market"
	"github.com/eacm/api-guide-go-migration/internal/profession"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type catalogDoctorReviewRepo struct {
	item doctor.Doctor
	err  error
}

func (r catalogDoctorReviewRepo) FindByID(context.Context, string) (doctor.Doctor, error) {
	if r.err != nil {
		return doctor.Doctor{}, r.err
	}
	return r.item, nil
}
func (r catalogDoctorReviewRepo) Ready(context.Context) error { return nil }

type catalogMarketReviewRepo struct{ item market.Market }

func (r catalogMarketReviewRepo) FindByID(context.Context, string) (market.Market, error) {
	return r.item, nil
}
func (r catalogMarketReviewRepo) Ready(context.Context) error { return nil }

type catalogRecipeReviewRepo struct{ item recipe.Recipe }

func (r catalogRecipeReviewRepo) FindByID(context.Context, string) (recipe.Recipe, error) {
	return r.item, nil
}
func (r catalogRecipeReviewRepo) Ready(context.Context) error { return nil }

type catalogProfessionReviewRepo struct{ item profession.Profession }

func (r catalogProfessionReviewRepo) FindByID(context.Context, string) (profession.Profession, error) {
	return r.item, nil
}
func (r catalogProfessionReviewRepo) Ready(context.Context) error { return nil }

type catalogSanctuaryReviewRepo struct{ item sanctuary.Sanctuary }

func (r catalogSanctuaryReviewRepo) FindByID(context.Context, string) (sanctuary.Sanctuary, error) {
	return r.item, nil
}
func (r catalogSanctuaryReviewRepo) Ready(context.Context) error { return nil }

func TestCatalogReviewCreationUsesJWTForAllCatalogEntities(t *testing.T) {
	id := objectid.NewObjectID()
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	cases := []struct {
		name       string
		path       string
		entityType string
	}{
		{name: "doctor standard", path: "/api/v1/doctors/" + id.Hex() + "/reviews", entityType: "Doctor"},
		{name: "market legacy", path: "/api/v1/markets/add-review/" + id.Hex(), entityType: "Market"},
		{name: "recipe standard", path: "/api/v1/recipes/" + id.Hex() + "/reviews", entityType: "Recipe"},
		{name: "profession legacy", path: "/api/v1/professions/add-review/" + id.Hex(), entityType: "Business"},
		{name: "sanctuary standard", path: "/api/v1/sanctuaries/" + id.Hex() + "/reviews", entityType: "Sanctuary"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			creator := &restaurantReviewCreator{}
			service := testReviewAuthService(t)
			h := NewHandlerWithCatalogAndReviewAndAuth(
				fakeRepository{}, nil,
				catalogDoctorReviewRepo{item: doctor.Doctor{ID: id}},
				catalogMarketReviewRepo{item: market.Market{ID: id}},
				catalogRecipeReviewRepo{item: recipe.Recipe{ID: id}},
				catalogProfessionReviewRepo{item: profession.Profession{ID: id}},
				catalogSanctuaryReviewRepo{item: sanctuary.Sanctuary{ID: id}},
				nil, nil, creator, users, service,
			)
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(`{"rating":5,"title":"Excelente lugar","content":"Regresaría sin dudarlo"}`))
			req.Header.Set("Authorization", "Bearer "+reviewCreateToken(t, userID.Hex()))
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
			}
			if creator.created.Author != userID || creator.created.Entity != id || creator.created.EntityType != tc.entityType {
				t.Fatalf("unexpected canonical fields: %+v", creator.created)
			}
		})
	}
}

func testReviewAuthService(t *testing.T) *auth.Service {
	t.Helper()
	return auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
}

func TestCatalogReviewCreationRejectsInvalidAndMissingEntity(t *testing.T) {
	userID := objectid.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	service := testReviewAuthService(t)
	h := NewHandlerWithCatalogAndReviewAndAuth(
		fakeRepository{}, nil,
		catalogDoctorReviewRepo{err: doctor.ErrNotFound}, nil, nil, nil, nil,
		nil, nil, &restaurantReviewCreator{}, users, service,
	)

	missing := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/doctors/"+objectid.NewObjectID().Hex()+"/reviews", strings.NewReader(`{"rating":5,"title":"Excelente lugar","content":"Regresaría sin dudarlo"}`))
	req.Header.Set("Authorization", "Bearer "+reviewCreateToken(t, userID.Hex()))
	h.ServeHTTP(missing, req)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing entity status = %d, want %d", missing.Code, http.StatusNotFound)
	}

	invalid := httptest.NewRecorder()
	h.ServeHTTP(invalid, httptest.NewRequest(http.MethodPost, "/api/v1/doctors/not-an-id/reviews", strings.NewReader(`{}`)))
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want %d", invalid.Code, http.StatusBadRequest)
	}
}
