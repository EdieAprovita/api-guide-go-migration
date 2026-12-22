package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestSecurityMiddlewareAddsHeadersAndAllowsConfiguredOrigin(t *testing.T) {
	h := NewSecurityMiddleware(SecurityConfig{
		AllowedOrigins:    []string{"https://client.example"},
		TrustProxyHeaders: true,
		RateLimitMax:      10,
		RateLimitWindow:   time.Minute,
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Origin"); got != "https://client.example" {
			t.Errorf("origin = %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants", nil)
	req.Header.Set("Origin", "https://client.example")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)

	if res.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	for header, want := range map[string]string{
		"Access-Control-Allow-Origin": "https://client.example",
		"X-Content-Type-Options":      "nosniff",
		"X-Frame-Options":             "DENY",
		"Referrer-Policy":             "strict-origin-when-cross-origin",
	} {
		if got := res.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
	if res.Header().Get("X-Correlation-ID") == "" {
		t.Fatal("missing correlation id")
	}
}

func TestSecurityMiddlewareRejectsUnknownOriginAndEnforcesHTTPS(t *testing.T) {
	h := NewSecurityMiddleware(SecurityConfig{
		AllowedOrigins:    []string{"https://client.example"},
		RequireHTTPS:      true,
		TrustProxyHeaders: true,
		RateLimitMax:      10,
		RateLimitWindow:   time.Minute,
	})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not run")
	}))

	unknown := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants", nil)
	unknown.Header.Set("Origin", "https://evil.example")
	unknownResponse := httptest.NewRecorder()
	h.ServeHTTP(unknownResponse, unknown)
	if unknownResponse.Code != http.StatusForbidden {
		t.Fatalf("unknown origin status = %d", unknownResponse.Code)
	}

	insecure := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants", nil)
	insecureResponse := httptest.NewRecorder()
	h.ServeHTTP(insecureResponse, insecure)
	if insecureResponse.Code != http.StatusUpgradeRequired {
		t.Fatalf("insecure status = %d", insecureResponse.Code)
	}
}

func TestSecurityMiddlewareLimitsBodyAndRequests(t *testing.T) {
	h := NewSecurityMiddleware(SecurityConfig{
		MaxBodyBytes:      4,
		RateLimitMax:      1,
		RateLimitWindow:   time.Minute,
		TrustProxyHeaders: false,
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	tooLarge := httptest.NewRequest(http.MethodPost, "/api/v1/restaurants", strings.NewReader("12345"))
	tooLarge.Header.Set("Content-Length", "5")
	tooLargeResponse := httptest.NewRecorder()
	h.ServeHTTP(tooLargeResponse, tooLarge)
	if tooLargeResponse.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("body limit status = %d", tooLargeResponse.Code)
	}

	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodPost, "/api/v1/businesses", nil))
	if first.Code != http.StatusNoContent {
		t.Fatalf("first request status = %d", first.Code)
	}
	second := httptest.NewRecorder()
	h.ServeHTTP(second, httptest.NewRequest(http.MethodPost, "/api/v1/businesses", nil))
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second request status = %d", second.Code)
	}
}

func TestSelectRatePolicyMatchesExpressCategories(t *testing.T) {
	cfg := DefaultSecurityConfig()
	cases := []struct {
		method string
		path   string
		name   string
		max    int
		window time.Duration
	}{
		{http.MethodPost, "/api/v1/users/register", "register", 3, time.Hour},
		{http.MethodPost, "/api/v1/users/login", "auth", 5, 15 * time.Minute},
		{http.MethodGet, "/api/v1/restaurants", "search", 30, time.Minute},
		{http.MethodPost, "/api/v1/restaurants", "api", cfg.RateLimitMax, cfg.RateLimitWindow},
	}
	for _, tc := range cases {
		policy := selectRatePolicy(tc.method, tc.path, cfg)
		if policy.name != tc.name || policy.max != tc.max || policy.window != tc.window {
			t.Fatalf("%s %s = %+v, want %s/%d/%s", tc.method, tc.path, policy, tc.name, tc.max, tc.window)
		}
	}
}

func TestRateLimiterBoundsDistinctClientState(t *testing.T) {
	limiter := newRateLimiter(1, time.Hour)
	now := time.Now()
	for i := 0; i < 9000; i++ {
		limiter.allow("client-"+strconv.Itoa(i), now)
	}
	if len(limiter.entries) > 8192 {
		t.Fatalf("rate limiter entries = %d, want <= 8192", len(limiter.entries))
	}
}
