package httpapi

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type profileUpdatingRepository struct{ *fakeUserRepository }

func (r *profileUpdatingRepository) UpdateProfile(_ context.Context, id string, patch user.ProfileUpdate) (user.User, error) {
	item, ok := r.users[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	if patch.Username != nil {
		item.Username = *patch.Username
	}
	if patch.FirstName != nil {
		item.FirstName = *patch.FirstName
	}
	if patch.LastName != nil {
		item.LastName = *patch.LastName
	}
	r.users[id] = item
	return item, nil
}

func (r *profileUpdatingRepository) List(_ context.Context) ([]user.User, error) {
	items := make([]user.User, 0, len(r.users))
	for _, item := range r.users {
		items = append(items, item)
	}
	return items, nil
}

func (r *profileUpdatingRepository) Delete(_ context.Context, id string) error {
	if _, ok := r.users[id]; !ok {
		return user.ErrNotFound
	}
	delete(r.users, id)
	return nil
}

func TestUpdateUserProfileRequiresOwnershipAndUpdatesFields(t *testing.T) {
	id := objectid.NewObjectID()
	repo := &profileUpdatingRepository{fakeUserRepository: &fakeUserRepository{users: map[string]user.User{
		id.Hex(): {ID: id, Username: "Old Name", Email: "user@example.com", IsActive: true},
	}}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(id.Hex(), "user@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service)
	request := httptest.NewRequest(http.MethodPut, "/api/v1/users/profile", strings.NewReader(`{"username":"New Name","firstName":"Ada","lastName":"Lovelace"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if got := repo.users[id.Hex()]; got.Username != "New Name" || got.FirstName != "Ada" || got.LastName != "Lovelace" {
		t.Fatalf("unexpected persisted profile: %+v", got)
	}
}

func TestUpdateUserProfileRejectsInvalidFields(t *testing.T) {
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, &profileUpdatingRepository{fakeUserRepository: &fakeUserRepository{users: map[string]user.User{}}}, auth.NewService(auth.Config{Secret: "test-secret"}))
	request := httptest.NewRequest(http.MethodPut, "/api/v1/users/profile", strings.NewReader(`{"username":"x"}`))
	request.Header.Set("Authorization", "Bearer malformed")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestUpdateUserProfileRejectsNullAndInactiveUsers(t *testing.T) {
	id := objectid.NewObjectID()
	repo := &profileUpdatingRepository{fakeUserRepository: &fakeUserRepository{users: map[string]user.User{
		id.Hex(): {ID: id, Username: "Inactive User", Email: "inactive@example.com", IsActive: false},
	}}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(id.Hex(), "inactive@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service)
	request := httptest.NewRequest(http.MethodPut, "/api/v1/users/profile", strings.NewReader(`{"username":null}`))
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("null status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	request = httptest.NewRequest(http.MethodPut, "/api/v1/users/profile", strings.NewReader(`{"username":"Valid Name"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("inactive status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestUpdateUserProfileRejectsNullBodyAndTrailingJSON(t *testing.T) {
	id := objectid.NewObjectID()
	repo := &profileUpdatingRepository{fakeUserRepository: &fakeUserRepository{users: map[string]user.User{
		id.Hex(): {ID: id, Username: "Valid User", Email: "valid@example.com", IsActive: true},
	}}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(id.Hex(), "valid@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service)
	for _, body := range []string{"null", `{"username":"Valid Name"} {}`} {
		request := httptest.NewRequest(http.MethodPut, "/api/v1/users/profile", strings.NewReader(body))
		request.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		h.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("body %q status = %d, want %d", body, response.Code, http.StatusBadRequest)
		}
	}
}

func TestUpdateUserProfileByIDEnforcesOwnershipAndAllowsAdmin(t *testing.T) {
	ownerID := objectid.NewObjectID()
	targetID := objectid.NewObjectID()
	repo := &profileUpdatingRepository{fakeUserRepository: &fakeUserRepository{users: map[string]user.User{
		ownerID.Hex():  {ID: ownerID, Username: "Owner", Email: "owner@example.com", IsActive: true},
		targetID.Hex(): {ID: targetID, Username: "Target", Email: "target@example.com", IsActive: true},
	}}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	ownerToken, err := service.Issue(ownerID.Hex(), "owner@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service)
	request := httptest.NewRequest(http.MethodPut, "/api/v1/users/profile/"+targetID.Hex(), strings.NewReader(`{"username":"Changed"}`))
	request.Header.Set("Authorization", "Bearer "+ownerToken)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("non-owner status = %d, want %d", response.Code, http.StatusForbidden)
	}

	repo.users[ownerID.Hex()] = user.User{ID: ownerID, Username: "Admin", Email: "owner@example.com", IsActive: true}
	adminToken, err := service.Issue(ownerID.Hex(), "owner@example.com", "admin")
	if err != nil {
		t.Fatal(err)
	}
	request = httptest.NewRequest(http.MethodPut, "/api/v1/users/profile/"+targetID.Hex(), strings.NewReader(`{"username":"Changed"}`))
	request.Header.Set("Authorization", "Bearer "+adminToken)
	response = httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("admin status = %d, body=%s", response.Code, response.Body.String())
	}
	if repo.users[targetID.Hex()].Username != "Changed" {
		t.Fatalf("target username = %q, want Changed", repo.users[targetID.Hex()].Username)
	}
}

func TestUpdateUserProfileByIDRejectsMalformedIDBeforeAuthorization(t *testing.T) {
	id := objectid.NewObjectID()
	repo := &profileUpdatingRepository{fakeUserRepository: &fakeUserRepository{users: map[string]user.User{
		id.Hex(): {ID: id, Username: "Owner", Email: "owner-invalid-id@example.com", IsActive: true},
	}}}
	service := auth.NewService(auth.Config{Secret: "test-secret"})
	token, err := service.Issue(id.Hex(), "owner-invalid-id@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service)
	request := httptest.NewRequest(http.MethodPut, "/api/v1/users/profile/not-an-object-id", strings.NewReader(`{"username":"Nope"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("malformed ID status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}
