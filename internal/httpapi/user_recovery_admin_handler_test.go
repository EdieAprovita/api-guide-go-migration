package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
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

type recoveryAdminRepository struct {
	users       map[string]user.User
	resetHash   string
	resetExpiry time.Time
	deleteErr   error
}

type captureResetMailer struct {
	to, token string
	err       error
	sent      chan struct{}
}

type blockingRecoveryRepository struct {
	*recoveryAdminRepository
	consumeStarted  chan struct{}
	continueConsume chan struct{}
}

func (r *blockingRecoveryRepository) ConsumePasswordReset(ctx context.Context, hash, password string) (string, bool, error) {
	close(r.consumeStarted)
	<-r.continueConsume
	return r.recoveryAdminRepository.ConsumePasswordReset(ctx, hash, password)
}

func (m *captureResetMailer) SendPasswordReset(_ context.Context, to, token string) error {
	m.to, m.token = to, token
	if m.sent != nil {
		close(m.sent)
	}
	return m.err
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
		item.ID = objectid.NewObjectID()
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
func (r *recoveryAdminRepository) ConsumePasswordReset(_ context.Context, hash, password string) (string, bool, error) {
	if hash != r.resetHash || time.Now().After(r.resetExpiry) {
		return "", false, nil
	}
	for id, item := range r.users {
		item.Password = password
		r.users[id] = item
		r.resetHash = ""
		return id, true, nil
	}
	return "", false, nil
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
	if r.deleteErr != nil {
		return r.deleteErr
	}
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
	id := objectid.NewObjectID()
	repo := &recoveryAdminRepository{users: map[string]user.User{id.Hex(): {ID: id, Email: "recover@example.com", IsActive: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret", RefreshSecret: "refresh-secret", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute}, &handlerTokenStore{values: map[string]string{}})
	pair, err := service.IssuePair(context.Background(), id.Hex(), "recover@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	mailer := &captureResetMailer{sent: make(chan struct{})}
	h := WithPasswordResetMailer(recoveryHandler(t, repo, service), mailer)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/users/forgot-password", strings.NewReader(`{"email":"recover@example.com"}`)))
	if res.Code != http.StatusOK || repo.resetHash == "" {
		t.Fatalf("forgot status=%d hash=%q", res.Code, repo.resetHash)
	}
	select {
	case <-mailer.sent:
	case <-time.After(time.Second):
		t.Fatal("password reset email was not delivered")
	}
	if mailer.to != "recover@example.com" || mailer.token == "" {
		t.Fatalf("reset email not delivered to expected recipient: %+v", mailer)
	}
	raw := mailer.token
	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPut, "/api/v1/users/reset-password", strings.NewReader(`{"token":"`+raw+`","password":"NewStrong1!"}`)))
	if res.Code != http.StatusOK || repo.users[id.Hex()].Password == "" || repo.resetHash != "" {
		t.Fatalf("reset status=%d body=%s", res.Code, res.Body.String())
	}
	if _, err := service.VerifyAccess(context.Background(), pair.AccessToken); !errors.Is(err, auth.ErrInvalidToken) {
		t.Fatalf("pre-reset access token error=%v, want revoked", err)
	}
	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPut, "/api/v1/users/reset-password", strings.NewReader(`{"token":"`+raw+`","password":"NewStrong2!"}`)))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("reused reset token status=%d body=%s, want 400", res.Code, res.Body.String())
	}
}

func TestForgotPasswordRequiresLocalMailer(t *testing.T) {
	id := objectid.NewObjectID()
	repo := &recoveryAdminRepository{users: map[string]user.User{id.Hex(): {ID: id, Email: "recover@example.com", IsActive: true}}}
	h := recoveryHandler(t, repo, nil)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/users/forgot-password", strings.NewReader(`{"email":"recover@example.com"}`)))
	if res.Code != http.StatusServiceUnavailable || repo.resetHash != "" {
		t.Fatalf("forgot status=%d resetHash=%q, want unavailable without storing token", res.Code, repo.resetHash)
	}
}

func TestForgotPasswordDoesNotSendForUnknownEmail(t *testing.T) {
	repo := &recoveryAdminRepository{users: map[string]user.User{}}
	mailer := &captureResetMailer{}
	h := WithPasswordResetMailer(recoveryHandler(t, repo, nil), mailer)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/users/forgot-password", strings.NewReader(`{"email":"unknown@example.com"}`)))
	if res.Code != http.StatusOK || mailer.to != "" || repo.resetHash != "" {
		t.Fatalf("status=%d mailer=%+v hash=%q", res.Code, mailer, repo.resetHash)
	}
}

func TestResetBlocksLoginUntilPasswordAndSessionResetFinish(t *testing.T) {
	id := objectid.NewObjectID()
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("OldStrong1!"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	raw := "ConcurrentResetToken-123456789"
	hash := sha256.Sum256([]byte(raw))
	base := &recoveryAdminRepository{users: map[string]user.User{id.Hex(): {ID: id, Email: "concurrent@example.com", Password: string(passwordHash), IsActive: true}}, resetHash: hex.EncodeToString(hash[:]), resetExpiry: time.Now().Add(time.Minute)}
	repo := &blockingRecoveryRepository{recoveryAdminRepository: base, consumeStarted: make(chan struct{}), continueConsume: make(chan struct{})}
	service := auth.NewService(auth.Config{Secret: "test-secret", RefreshSecret: "refresh-secret", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute}, &handlerTokenStore{values: map[string]string{}})
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service)
	resetResult := make(chan int, 1)
	go func() {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodPut, "/api/v1/users/reset-password", strings.NewReader(`{"token":"`+raw+`","password":"NewStrong2!"}`)))
		resetResult <- res.Code
	}()
	<-repo.consumeStarted
	loginResult := make(chan int, 1)
	go func() {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/users/login", strings.NewReader(`{"email":"concurrent@example.com","password":"OldStrong1!"}`)))
		loginResult <- res.Code
	}()
	select {
	case status := <-loginResult:
		t.Fatalf("login completed during password reset with status %d", status)
	case <-time.After(30 * time.Millisecond):
	}
	close(repo.continueConsume)
	if status := <-resetResult; status != http.StatusOK {
		t.Fatalf("reset status=%d", status)
	}
	if status := <-loginResult; status != http.StatusUnauthorized {
		t.Fatalf("old-password login status=%d, want unauthorized", status)
	}
}

func TestResetDoesNotChangePasswordWhenSessionRevocationFails(t *testing.T) {
	id := objectid.NewObjectID()
	raw := "KnownResetToken-1234567890"
	hash := sha256.Sum256([]byte(raw))
	repo := &recoveryAdminRepository{users: map[string]user.User{id.Hex(): {ID: id, Email: "recover@example.com", IsActive: true}}, resetHash: hex.EncodeToString(hash[:]), resetExpiry: time.Now().Add(time.Minute)}
	store := &handlerTokenStore{revokeErr: errors.New("redis unavailable")}
	service := auth.NewService(auth.Config{Secret: "test-secret", RefreshSecret: "refresh-secret", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute}, store)
	h := recoveryHandler(t, repo, service)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest(http.MethodPut, "/api/v1/users/reset-password", strings.NewReader(`{"token":"`+raw+`","password":"NewStrong1!"}`)))
	if response.Code != http.StatusServiceUnavailable || repo.users[id.Hex()].Password != "" || repo.resetHash == "" {
		t.Fatalf("status=%d body=%s user=%+v token-preserved=%t", response.Code, response.Body.String(), repo.users[id.Hex()], repo.resetHash != "")
	}
}

func TestAdminUserListAndDeleteRequireAdmin(t *testing.T) {
	adminID := objectid.NewObjectID()
	victimID := objectid.NewObjectID()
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

func TestAdminUserDeleteReturnsConflictWhenReferenced(t *testing.T) {
	adminID := objectid.NewObjectID()
	victimID := objectid.NewObjectID()
	repo := &recoveryAdminRepository{
		users:     map[string]user.User{adminID.Hex(): {ID: adminID, IsAdmin: true, IsActive: true}, victimID.Hex(): {ID: victimID, IsActive: true}},
		deleteErr: user.ErrConflict,
	}
	service := auth.NewService(auth.Config{Secret: "test-secret"})
	token, _ := service.Issue(adminID.Hex(), "admin@example.com", "admin")
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/users/"+victimID.Hex(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	recoveryHandler(t, repo, service).ServeHTTP(res, req)
	if res.Code != http.StatusConflict {
		t.Fatalf("delete referenced user status=%d body=%s, want 409", res.Code, res.Body.String())
	}
}

func TestUserAdminRoutesDistinguishMissingAuthAndNonAdmin(t *testing.T) {
	userID := objectid.NewObjectID()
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
