package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/user"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type recoveryAdminRepository struct {
	users       map[string]user.User
	resetHash   string
	resetExpiry time.Time
}

func (r *recoveryAdminRepository) FindByEmail(_ context.Context, email string) (user.User, error) {
	for _, item := range r.users {
		if item.Email == email {
			return item, nil
		}
	}
	return user.User{}, user.ErrNotFound
}
func (r *recoveryAdminRepository) FindByID(_ context.Context, id string) (user.User, error) {
	item, ok := r.users[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return item, nil
}
func (r *recoveryAdminRepository) Create(_ context.Context, item user.User) (user.User, error) {
	if item.ID.IsZero() {
		item.ID = bson.NewObjectID()
	}
	r.users[item.ID.Hex()] = item
	return item, nil
}
func (r *recoveryAdminRepository) SetPasswordReset(_ context.Context, email, hash string, expiry time.Time) (bool, error) {
	for _, item := range r.users {
		if item.Email == email {
			r.resetHash, r.resetExpiry = hash, expiry
			return true, nil
		}
	}
	return false, nil
}
func (r *recoveryAdminRepository) FindByResetToken(_ context.Context, hash string) (user.User, error) {
	if hash != r.resetHash || time.Now().After(r.resetExpiry) {
		return user.User{}, user.ErrNotFound
	}
	for _, item := range r.users {
		return item, nil
	}
	return user.User{}, user.ErrNotFound
}
func (r *recoveryAdminRepository) UpdatePassword(_ context.Context, id, password string) error {
	item, ok := r.users[id]
	if !ok {
		return user.ErrNotFound
	}
	item.Password = password
	r.users[id] = item
	r.resetHash = ""
	return nil
}
func (r *recoveryAdminRepository) List(_ context.Context) ([]user.User, error) {
	result := make([]user.User, 0, len(r.users))
	for _, item := range r.users {
		result = append(result, item)
	}
	return result, nil
}
func (r *recoveryAdminRepository) Delete(_ context.Context, id string) error {
	if _, ok := r.users[id]; !ok {
		return user.ErrNotFound
	}
	delete(r.users, id)
	return nil
}

func recoveryHandler(t *testing.T, repo *recoveryAdminRepository, service *auth.Service) http.Handler {
	t.Helper()
	return NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service)
}

func TestForgotAndResetPassword(t *testing.T) {
	id := bson.NewObjectID()
	repo := &recoveryAdminRepository{users: map[string]user.User{id.Hex(): {ID: id, Email: "recover@example.com", IsActive: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret"})
	h := recoveryHandler(t, repo, service)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/users/forgot-password", strings.NewReader(`{"email":"recover@example.com"}`)))
	if res.Code != http.StatusOK || repo.resetHash == "" {
		t.Fatalf("forgot status=%d hash=%q", res.Code, repo.resetHash)
	}
	raw := "KnownResetToken-1234567890"
	hash := sha256.Sum256([]byte(raw))
	repo.resetHash = hex.EncodeToString(hash[:])
	repo.resetExpiry = time.Now().Add(time.Minute)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPut, "/api/v1/users/reset-password", strings.NewReader(`{"token":"KnownResetToken-1234567890","password":"NewStrong1!"}`)))
	if res.Code != http.StatusOK || repo.users[id.Hex()].Password == "" || repo.resetHash != "" {
		t.Fatalf("reset status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestAdminUserListAndDeleteRequireAdmin(t *testing.T) {
	adminID := bson.NewObjectID()
	victimID := bson.NewObjectID()
	repo := &recoveryAdminRepository{users: map[string]user.User{adminID.Hex(): {ID: adminID, IsAdmin: true, IsActive: true}, victimID.Hex(): {ID: victimID, Email: "victim@example.com", IsActive: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret"})
	token, _ := service.Issue(adminID.Hex(), "admin@example.com", "admin")
	h := recoveryHandler(t, repo, service)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("list status=%d", res.Code)
	}
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/users/"+victimID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("delete status=%d", res.Code)
	}
}

func TestUserAdminRoutesDistinguishMissingAuthAndNonAdmin(t *testing.T) {
	userID := bson.NewObjectID()
	repo := &recoveryAdminRepository{users: map[string]user.User{
		userID.Hex(): {ID: userID, Email: "normal@example.com", IsActive: true},
	}}
	service := auth.NewService(auth.Config{Secret: "test-secret"})
	h := recoveryHandler(t, repo, service)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/users", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth status=%d, want %d", response.Code, http.StatusUnauthorized)
	}
	token, err := service.Issue(userID.Hex(), "normal@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("non-admin status=%d, want %d", response.Code, http.StatusForbidden)
	}
}
