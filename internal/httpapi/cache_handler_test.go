package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type fakeCacheAdmin struct {
	pingErr   error
	flushErr  error
	deleteErr error
	flushed   bool
	pattern   string
}

func (f *fakeCacheAdmin) Ping(context.Context) error { return f.pingErr }

func (f *fakeCacheAdmin) Flush(context.Context) error {
	f.flushed = true
	return f.flushErr
}

func (f *fakeCacheAdmin) DeleteByPattern(_ context.Context, pattern string, _ int) (int, error) {
	f.pattern = pattern
	return 1, f.deleteErr
}

func (f *fakeCacheAdmin) DeleteByTag(context.Context, string, int) (int, error) {
	return 1, f.deleteErr
}

func (f *fakeCacheAdmin) Stats(context.Context) (auth.CacheStats, error) {
	if f.pingErr != nil {
		return auth.CacheStats{}, f.pingErr
	}
	return auth.CacheStats{HitRatio: 50, TotalRequests: 2, CacheSize: 1, MemoryUsage: "1M", Uptime: 10}, nil
}

func TestCacheHealthReportsRedisAvailability(t *testing.T) {
	service := auth.NewService(auth.Config{Secret: "test-secret"})
	h := NewHandlerWithCatalogAndReviewAndAuthAndCache(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, &fakeUserRepository{users: map[string]user.User{}}, service, nil, &fakeCacheAdmin{})
	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/cache/health", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("healthy status = %d, want %d", response.Code, http.StatusOK)
	}

	admin := &fakeCacheAdmin{pingErr: errors.New("redis down")}
	h = NewHandlerWithCatalogAndReviewAndAuthAndCache(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, &fakeUserRepository{users: map[string]user.User{}}, service, nil, admin)
	response = httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/cache/health", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("unhealthy status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestCacheAdminRequiresAdminAndExecutesFlushAndPattern(t *testing.T) {
	id := objectid.NewObjectID()
	repo := &fakeUserRepository{users: map[string]user.User{id.Hex(): {ID: id, IsActive: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret"})
	token, err := service.Issue(id.Hex(), "admin@example.com", "admin")
	if err != nil {
		t.Fatal(err)
	}
	cache := &fakeCacheAdmin{}
	h := NewHandlerWithCatalogAndReviewAndAuthAndCache(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service, nil, cache)

	response := httptest.NewRecorder()
	h.ServeHTTP(response, httptest.NewRequest(http.MethodDelete, "/api/v1/cache/flush", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated flush status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request := httptest.NewRequest(http.MethodDelete, "/api/v1/cache/flush", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !cache.flushed {
		t.Fatalf("flush status=%d flushed=%v, want 200 and true", response.Code, cache.flushed)
	}

	request = httptest.NewRequest(http.MethodDelete, "/api/v1/cache/invalidate/reviews:*", strings.NewReader(""))
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK || cache.pattern != "reviews:*" {
		t.Fatalf("pattern status=%d pattern=%q", response.Code, cache.pattern)
	}
}

func TestCacheAdminStatsTagAndMonitor(t *testing.T) {
	id := objectid.NewObjectID()
	repo := &fakeUserRepository{users: map[string]user.User{id.Hex(): {ID: id, IsActive: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret"})
	token, err := service.Issue(id.Hex(), "admin@example.com", "admin")
	if err != nil {
		t.Fatal(err)
	}
	cache := &fakeCacheAdmin{}
	h := NewHandlerWithCatalogAndReviewAndAuthAndCache(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service, nil, cache)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/cache/stats", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "performance") {
		t.Fatalf("stats status=%d body=%s", response.Code, response.Body.String())
	}
	request = httptest.NewRequest(http.MethodDelete, "/api/v1/cache/invalidate-tag/reviews", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("tag status=%d body=%s", response.Code, response.Body.String())
	}
	request = httptest.NewRequest(http.MethodPost, "/api/v1/cache/monitor/start", strings.NewReader(`{"interval":0.01}`))
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("monitor start status=%d body=%s", response.Code, response.Body.String())
	}
	request = httptest.NewRequest(http.MethodPost, "/api/v1/cache/monitor/stop", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("monitor stop status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestCacheAdminMapsDependencyErrorsAndInvalidPattern(t *testing.T) {
	id := objectid.NewObjectID()
	repo := &fakeUserRepository{users: map[string]user.User{id.Hex(): {ID: id, IsActive: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret"})
	token, err := service.Issue(id.Hex(), "admin@example.com", "admin")
	if err != nil {
		t.Fatal(err)
	}
	cache := &fakeCacheAdmin{flushErr: errors.New("redis unavailable"), deleteErr: errors.New("redis unavailable")}
	h := NewHandlerWithCatalogAndReviewAndAuthAndCache(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, repo, service, nil, cache)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/cache/flush", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("flush status=%d, want %d", res.Code, http.StatusInternalServerError)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/v1/cache/invalidate/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("empty pattern status=%d, want %d", res.Code, http.StatusBadRequest)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/v1/cache/invalidate/reviews:*", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("pattern failure status=%d, want %d", res.Code, http.StatusInternalServerError)
	}
}
