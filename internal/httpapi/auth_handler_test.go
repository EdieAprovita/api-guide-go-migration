package httpapi

import (
	"context"
	"encoding/json"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserRepository struct {
	users map[string]user.User
}

func (f *fakeUserRepository) FindByEmail(_ context.Context, email string) (user.User, error) {
	for _, item := range f.users {
		if item.Email == email {
			return item, nil
		}
	}
	return user.User{}, user.ErrNotFound
}
func (f *fakeUserRepository) FindByID(_ context.Context, id string) (user.User, error) {
	item, ok := f.users[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return item, nil
}

func (f *fakeUserRepository) Create(_ context.Context, item user.User) (user.User, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	if _, err := f.FindByEmail(context.Background(), item.Email); err == nil {
		return user.User{}, user.ErrConflict
	}
	f.users[item.ID.Hex()] = item
	return item, nil
}

func newAuthTestHandler(repo *fakeUserRepository) http.Handler {
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client", AccessTTL: time.Minute})
	return NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service)
}

func TestRegisterLoginAndProfile(t *testing.T) {
	repo := &fakeUserRepository{users: map[string]user.User{}}
	h := newAuthTestHandler(repo)
	register := httptest.NewRecorder()
	h.ServeHTTP(register, httptest.NewRequest(http.MethodPost, "/api/v1/users/register", strings.NewReader(`{"username":"Green User","email":"green@example.com","password":"Strong1!"}`)))
	if register.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body=%s", register.Code, register.Body.String())
	}
	var registered map[string]any
	if err := json.NewDecoder(register.Body).Decode(&registered); err != nil {
		t.Fatal(err)
	}
	if registered["token"] == nil || registered["password"] != nil {
		t.Fatalf("unexpected registration response: %+v", registered)
	}

	login := httptest.NewRecorder()
	h.ServeHTTP(login, httptest.NewRequest(http.MethodPost, "/api/v1/users/login", strings.NewReader(`{"email":"green@example.com","password":"Strong1!"}`)))
	if login.Code != http.StatusOK || login.Header().Get("Set-Cookie") == "" {
		t.Fatalf("login status/cookie = %d/%q", login.Code, login.Header().Get("Set-Cookie"))
	}
	var loggedIn map[string]any
	if err := json.NewDecoder(login.Body).Decode(&loggedIn); err != nil {
		t.Fatal(err)
	}
	token, ok := loggedIn["token"].(string)
	if !ok || token == "" {
		t.Fatal("login did not return access token")
	}

	profile := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	h.ServeHTTP(profile, req)
	if profile.Code != http.StatusOK {
		t.Fatalf("profile status = %d, body=%s", profile.Code, profile.Body.String())
	}
}

func TestProfileRequiresValidToken(t *testing.T) {
	h := newAuthTestHandler(&fakeUserRepository{users: map[string]user.User{}})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/users/profile", nil))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("Strong1!"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	id := objectid.NewObjectID()
	repo := &fakeUserRepository{users: map[string]user.User{id.Hex(): {ID: id, Email: "green@example.com", Password: string(hash), IsActive: true}}}
	h := newAuthTestHandler(repo)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/users/login", strings.NewReader(`{"email":"green@example.com","password":"wrong"}`)))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
}

func TestLoginCanRequireSecureCookie(t *testing.T) {
	repo := &fakeUserRepository{users: map[string]user.User{}}
	h := newAuthTestHandler(repo)
	h = WithSecureCookies(h, true)
	register := httptest.NewRecorder()
	h.ServeHTTP(register, httptest.NewRequest(http.MethodPost, "/api/v1/users/register", strings.NewReader(`{"username":"Secure User","email":"secure@example.com","password":"Strong1!"}`)))
	if register.Code != http.StatusCreated {
		t.Fatalf("register status = %d", register.Code)
	}
	login := httptest.NewRecorder()
	h.ServeHTTP(login, httptest.NewRequest(http.MethodPost, "/api/v1/users/login", strings.NewReader(`{"email":"secure@example.com","password":"Strong1!"}`)))
	if login.Code != http.StatusOK || !strings.Contains(login.Header().Get("Set-Cookie"), "; Secure") {
		t.Fatalf("login status/cookie = %d/%q", login.Code, login.Header().Get("Set-Cookie"))
	}
}
