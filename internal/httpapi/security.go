package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// SecurityConfig keeps the edge policy explicit instead of hiding it in handlers.
// The defaults mirror the local Express policy; production origins should be set
// explicitly through CORS_ORIGINS.
type SecurityConfig struct {
	AllowedOrigins    []string
	RequireHTTPS      bool
	TrustProxyHeaders bool
	MaxBodyBytes      int64
	RateLimitMax      int
	RateLimitWindow   time.Duration
}

type ratePolicy struct {
	name   string
	max    int
	window time.Duration
}

func DefaultSecurityConfig() SecurityConfig {
	return SecurityConfig{
		AllowedOrigins:    []string{"http://localhost:3000", "http://127.0.0.1:3000"},
		TrustProxyHeaders: false,
		MaxBodyBytes:      10 * 1024 * 1024,
		RateLimitMax:      100,
		RateLimitWindow:   15 * time.Minute,
	}
}

// NewSecurityMiddleware applies the small, dependency-free edge policy used by
// the Go service. It is intentionally outside the domain handlers so every route
// receives the same limits and headers.
func NewSecurityMiddleware(cfg SecurityConfig) func(http.Handler) http.Handler {
	defaults := DefaultSecurityConfig()
	if len(cfg.AllowedOrigins) == 0 {
		cfg.AllowedOrigins = defaults.AllowedOrigins
	}
	if cfg.MaxBodyBytes <= 0 {
		cfg.MaxBodyBytes = defaults.MaxBodyBytes
	}
	if cfg.RateLimitMax <= 0 {
		cfg.RateLimitMax = defaults.RateLimitMax
	}
	if cfg.RateLimitWindow <= 0 {
		cfg.RateLimitWindow = defaults.RateLimitWindow
	}
	limiters := map[string]*rateLimiter{
		"api":      newRateLimiter(cfg.RateLimitMax, cfg.RateLimitWindow),
		"auth":     newRateLimiter(5, 15*time.Minute),
		"register": newRateLimiter(3, time.Hour),
		"search":   newRateLimiter(30, time.Minute),
	}
	allowed := make(map[string]struct{}, len(cfg.AllowedOrigins))
	for _, origin := range cfg.AllowedOrigins {
		if origin = strings.TrimSpace(origin); origin != "" {
			allowed[origin] = struct{}{}
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			setSecurityHeaders(w, r)
			setCorrelationID(w, r)

			origin := strings.TrimSpace(r.Header.Get("Origin"))
			if origin != "" {
				if _, ok := allowed[origin]; !ok {
					writeError(w, http.StatusForbidden, "Origin is not allowed")
					return
				}
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Cookie, X-Correlation-ID")
				w.Header().Add("Vary", "Origin")
			}
			if r.Method == http.MethodOptions {
				if origin == "" {
					writeError(w, http.StatusForbidden, "Origin is required")
					return
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}

			if cfg.RequireHTTPS && !requestIsHTTPS(r, cfg.TrustProxyHeaders) {
				writeError(w, http.StatusUpgradeRequired, "HTTPS is required")
				return
			}
			if cfg.RequireHTTPS || requestIsHTTPS(r, cfg.TrustProxyHeaders) {
				w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}

			if r.ContentLength > cfg.MaxBodyBytes {
				writeError(w, http.StatusRequestEntityTooLarge, "Request entity too large")
				return
			}
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, cfg.MaxBodyBytes)
			}

			if !isProbePath(r.URL.Path) {
				key := clientIP(r, cfg.TrustProxyHeaders)
				policy := selectRatePolicy(r.Method, r.URL.Path, cfg)
				limiter := limiters[policy.name]
				allowedRequest, remaining, reset := limiter.allow(key, time.Now())
				w.Header().Set("RateLimit-Limit", strconv.Itoa(policy.max))
				w.Header().Set("RateLimit-Remaining", strconv.Itoa(remaining))
				w.Header().Set("RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
				if !allowedRequest {
					w.Header().Set("Retry-After", strconv.FormatInt(max(1, int64(time.Until(reset).Seconds())), 10))
					writeError(w, http.StatusTooManyRequests, "Too many requests, please try again later")
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

func selectRatePolicy(method, path string, cfg SecurityConfig) ratePolicy {
	if path == "/api/v1/users/register" && method == http.MethodPost {
		return ratePolicy{name: "register", max: 3, window: time.Hour}
	}
	if method == http.MethodPost && (path == "/api/v1/users/login" || path == "/api/v1/auth/refresh-token" || path == "/api/v1/users/forgot-password") {
		return ratePolicy{name: "auth", max: 5, window: 15 * time.Minute}
	}
	if method == http.MethodGet && (path == "/api/v1/restaurants" || path == "/api/v1/restaurants/") {
		return ratePolicy{name: "search", max: 30, window: time.Minute}
	}
	return ratePolicy{name: "api", max: cfg.RateLimitMax, window: cfg.RateLimitWindow}
}

func setSecurityHeaders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; frame-ancestors 'none'")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	_ = r
}

func setCorrelationID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.Header.Get("X-Correlation-ID"))
	if id == "" || len(id) > 128 || strings.ContainsAny(id, "\r\n") {
		var raw [16]byte
		if _, err := rand.Read(raw[:]); err == nil {
			id = hex.EncodeToString(raw[:])
		} else {
			id = strconv.FormatInt(time.Now().UnixNano(), 10)
		}
	}
	w.Header().Set("X-Correlation-ID", id)
}

func requestIsHTTPS(r *http.Request, trustProxyHeaders bool) bool {
	if r.TLS != nil {
		return true
	}
	if trustProxyHeaders {
		proto := strings.TrimSpace(strings.SplitN(r.Header.Get("X-Forwarded-Proto"), ",", 2)[0])
		return strings.EqualFold(proto, "https")
	}
	return false
}

func secureCookiesForRequest(r *http.Request) bool {
	secure, _ := r.Context().Value(secureCookiesContextKey{}).(bool)
	return secure
}

func clientIP(r *http.Request, trustProxyHeaders bool) string {
	if trustProxyHeaders {
		if forwarded := strings.TrimSpace(strings.SplitN(r.Header.Get("X-Forwarded-For"), ",", 2)[0]); forwarded != "" {
			return forwarded
		}
		if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
			return realIP
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func isProbePath(path string) bool {
	return path == "/health" || path == "/health/ready" || path == "/health/deep"
}

type rateLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	entries map[string]rateEntry
}

type rateEntry struct {
	started time.Time
	count   int
}

func newRateLimiter(max int, window time.Duration) *rateLimiter {
	return &rateLimiter{max: max, window: window, entries: make(map[string]rateEntry)}
}

func (l *rateLimiter) allow(key string, now time.Time) (bool, int, time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for existingKey, entry := range l.entries {
		if now.Sub(entry.started) >= l.window {
			delete(l.entries, existingKey)
		}
	}
	entry, ok := l.entries[key]
	if !ok || now.Sub(entry.started) >= l.window {
		if !ok && len(l.entries) >= 8192 {
			var oldestKey string
			var oldest time.Time
			for candidate, candidateEntry := range l.entries {
				if oldestKey == "" || candidateEntry.started.Before(oldest) {
					oldestKey = candidate
					oldest = candidateEntry.started
				}
			}
			if oldestKey != "" {
				delete(l.entries, oldestKey)
			}
		}
		entry = rateEntry{started: now}
	}
	reset := entry.started.Add(l.window)
	if entry.count >= l.max {
		return false, 0, reset
	}
	entry.count++
	l.entries[key] = entry
	return true, l.max - entry.count, reset
}

func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
