package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/profession"
	"github.com/eacm/api-guide-go-migration/internal/professionalprofile"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
)

type listBusinessRepo struct{ business.Business }

func (listBusinessRepo) FindByID(context.Context, string) (business.Business, error) {
	return business.Business{}, business.ErrNotFound
}
func (listBusinessRepo) Ready(context.Context) error { return nil }
func (f listBusinessRepo) List(context.Context) ([]business.Business, error) {
	return []business.Business{f.Business}, nil
}

type listRecipeRepo struct{ recipe.Recipe }

func (listRecipeRepo) FindByID(context.Context, string) (recipe.Recipe, error) {
	return recipe.Recipe{}, recipe.ErrNotFound
}
func (listRecipeRepo) Ready(context.Context) error { return nil }
func (f listRecipeRepo) List(context.Context) ([]recipe.Recipe, error) {
	return []recipe.Recipe{f.Recipe}, nil
}

type listProfessionRepo struct{ profession.Profession }

func (listProfessionRepo) FindByID(context.Context, string) (profession.Profession, error) {
	return profession.Profession{}, profession.ErrNotFound
}
func (listProfessionRepo) Ready(context.Context) error { return nil }
func (f listProfessionRepo) List(context.Context) ([]profession.Profession, error) {
	return []profession.Profession{f.Profession}, nil
}

type listSanctuaryRepo struct{ sanctuary.Sanctuary }

func (listSanctuaryRepo) FindByID(context.Context, string) (sanctuary.Sanctuary, error) {
	return sanctuary.Sanctuary{}, sanctuary.ErrNotFound
}
func (listSanctuaryRepo) Ready(context.Context) error { return nil }
func (f listSanctuaryRepo) List(context.Context) ([]sanctuary.Sanctuary, error) {
	return []sanctuary.Sanctuary{f.Sanctuary}, nil
}

type listProfileRepo struct {
	professionalprofile.ProfessionalProfile
}

func (listProfileRepo) FindByID(context.Context, string) (professionalprofile.ProfessionalProfile, error) {
	return professionalprofile.ProfessionalProfile{}, professionalprofile.ErrNotFound
}
func (listProfileRepo) Ready(context.Context) error { return nil }
func (f listProfileRepo) List(context.Context) ([]professionalprofile.ProfessionalProfile, error) {
	return []professionalprofile.ProfessionalProfile{f.ProfessionalProfile}, nil
}

func TestCatalogCollectionContracts(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		message     string
		handler     http.Handler
		wantMessage bool
	}{
		{"business", "/api/v1/businesses/", "Businesses fetched successfully", NewHandlerWithCatalog(fakeRepository{}, listBusinessRepo{Business: business.Business{NamePlace: "Cafe"}}, nil), true},
		{"recipe", "/api/v1/recipes/", "", NewHandlerWithCatalogAndRecipe(fakeRepository{}, nil, nil, nil, listRecipeRepo{Recipe: recipe.Recipe{Title: "Sopa"}}), false},
		{"profession", "/api/v1/professions/", "Professions fetched successfully", NewHandlerWithCatalogAndProfession(fakeRepository{}, nil, nil, nil, nil, listProfessionRepo{Profession: profession.Profession{ProfessionName: "Chef"}}), true},
		{"sanctuary", "/api/v1/sanctuaries/", "Sanctuaries fetched successfully", NewHandlerWithCatalogAndSanctuary(fakeRepository{}, nil, nil, nil, nil, nil, listSanctuaryRepo{Sanctuary: sanctuary.Sanctuary{SanctuaryName: "Refugio"}}), true},
		{"professional_profile", "/api/v1/professionalProfile/", "Professions fetched successfully", NewHandlerWithCatalogAndProfessionalProfile(fakeRepository{}, nil, nil, nil, nil, nil, nil, listProfileRepo{ProfessionalProfile: professionalprofile.ProfessionalProfile{Rating: 5}}), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			tc.handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if res.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
			}
			var body map[string]any
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["success"] != true {
				t.Fatalf("success = %v", body["success"])
			}
			if tc.wantMessage && body["message"] != tc.message {
				t.Fatalf("message = %v, want %s", body["message"], tc.message)
			}
			if !tc.wantMessage {
				if _, ok := body["message"]; ok {
					t.Fatal("recipe list must preserve Express response without message")
				}
			}
		})
	}
}
