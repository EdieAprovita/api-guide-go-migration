package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"
)

// CacheReader is intentionally smaller than CacheAdmin so existing fakes and
// callers remain valid while Redis-backed deployments can opt into read-through
// caching.
type CacheReader interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string, time.Duration) error
}

type CacheMetrics interface {
	RecordCacheHit()
	RecordCacheMiss()
}

type cachedHTTPResponse struct {
	Status  int                 `json:"status"`
	Headers map[string][]string `json:"headers"`
	Body    []byte              `json:"body"`
}

func (h *Handler) withReadCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		domain := readCacheDomain(r.URL.Path)
		if r.Method != http.MethodGet {
			if domain == "" {
				next.ServeHTTP(w, r)
				return
			}
			recorder := httptest.NewRecorder()
			next.ServeHTTP(recorder, r)
			copyResponse(w, recorder)
			if recorder.Code >= http.StatusOK && recorder.Code < http.StatusMultipleChoices {
				ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
				defer cancel()
				invalidateReadCache(ctx, h.cacheAdmin, r.URL.Path)
			}
			return
		}
		if !cacheableRead(r) {
			next.ServeHTTP(w, r)
			return
		}

		key, ttl, domain := readCacheKey(r)
		ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
		defer cancel()
		if raw, err := h.cacheReader.Get(ctx, key); err == nil {
			var cached cachedHTTPResponse
			if json.Unmarshal([]byte(raw), &cached) == nil && cached.Status > 0 {
				recordCacheHit(h.cacheReader)
				writeCachedResponse(w, r, cached)
				return
			}
		}
		recordCacheMiss(h.cacheReader)

		recorder := httptest.NewRecorder()
		next.ServeHTTP(recorder, r)
		if recorder.Code >= http.StatusOK && recorder.Code < http.StatusMultipleChoices {
			if encoded, err := marshalResponse(recorder); err == nil {
				_ = h.cacheReader.Set(ctx, key, encoded, ttl)
			}
		}
		copyResponse(w, recorder)
	})
}

func recordCacheHit(reader CacheReader) {
	if metrics, ok := reader.(CacheMetrics); ok {
		metrics.RecordCacheHit()
	}
}

func recordCacheMiss(reader CacheReader) {
	if metrics, ok := reader.(CacheMetrics); ok {
		metrics.RecordCacheMiss()
	}
}

func cacheableRead(r *http.Request) bool {
	if r.Method != http.MethodGet || r.Header.Get("Authorization") != "" {
		return false
	}
	if _, err := r.Cookie("jwt"); err == nil {
		return false
	}
	return readCacheDomain(r.URL.Path) != ""
}

func readCacheKey(r *http.Request) (string, time.Duration, string) {
	domain := readCacheDomain(r.URL.Path)
	query := url.Values(r.URL.Query()).Encode()
	path := r.URL.Path
	if query != "" {
		path += "?" + query
	}
	return "go:read:" + domain + ":" + path, readCacheTTL(domain), domain
}

func readCacheDomain(path string) string {
	switch {
	case strings.HasPrefix(path, "/api/v1/reviews"), strings.Contains(path, "/reviews"), strings.Contains(path, "/add-review/"):
		return "reviews"
	case strings.HasPrefix(path, "/api/v1/restaurants"):
		return "restaurants"
	case strings.HasPrefix(path, "/api/v1/businesses"):
		return "businesses"
	case strings.HasPrefix(path, "/api/v1/recipes"):
		return "recipes"
	default:
		return ""
	}
}

func readCacheTTL(domain string) time.Duration {
	switch domain {
	case "businesses", "restaurants":
		return 5 * time.Minute
	case "recipes":
		return 10 * time.Minute
	case "reviews":
		return 3 * time.Minute
	default:
		return 5 * time.Minute
	}
}

func marshalResponse(recorder *httptest.ResponseRecorder) (string, error) {
	response := cachedHTTPResponse{Status: recorder.Code, Headers: recorder.Header(), Body: recorder.Body.Bytes()}
	b, err := json.Marshal(response)
	return string(b), err
}

func writeCachedResponse(w http.ResponseWriter, r *http.Request, cached cachedHTTPResponse) {
	for key, values := range cached.Headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	if etag := w.Header().Get("ETag"); etag != "" && r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.WriteHeader(cached.Status)
	_, _ = w.Write(cached.Body)
}

func copyResponse(w http.ResponseWriter, recorder *httptest.ResponseRecorder) {
	for key, values := range recorder.Header() {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(recorder.Code)
	_, _ = io.Copy(w, recorder.Body)
}

func invalidateReadCache(ctx context.Context, admin CacheAdmin, path string) {
	if admin == nil {
		return
	}
	// Cache failures are best effort, matching Express write semantics.
	seen := make(map[string]struct{})
	for _, domain := range readCacheInvalidationDomains(path) {
		if _, ok := seen[domain]; ok {
			continue
		}
		seen[domain] = struct{}{}
		_, _ = admin.DeleteByPattern(ctx, "go:read:"+domain+":*", 100)
	}
}

func readCacheInvalidationDomains(path string) []string {
	domain := readCacheDomain(path)
	if domain != "reviews" {
		return []string{domain, "reviews"}
	}
	for _, parent := range []string{"restaurants", "businesses", "recipes"} {
		if strings.Contains(path, "/api/v1/"+parent+"/") {
			return []string{"reviews", parent}
		}
	}
	return []string{"reviews"}
}
