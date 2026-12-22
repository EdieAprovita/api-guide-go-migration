package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
)

type readCacheAdmin struct {
	*fakeCacheAdmin
	values map[string]string
	gets   int
	sets   int
	hits   int
	misses int
}

func (c *readCacheAdmin) Get(_ context.Context, key string) (string, error) {
	c.gets++
	value, ok := c.values[key]
	if !ok {
		return "", errors.New("cache miss")
	}
	return value, nil
}

func (c *readCacheAdmin) Set(_ context.Context, key, value string, _ time.Duration) error {
	c.sets++
	c.values[key] = value
	return nil
}

func (c *readCacheAdmin) RecordCacheHit()  { c.hits++ }
func (c *readCacheAdmin) RecordCacheMiss() { c.misses++ }

type countingRestaurantRepository struct {
	item  restaurant.Restaurant
	finds int
}

func (r *countingRestaurantRepository) FindByID(context.Context, string) (restaurant.Restaurant, error) {
	r.finds++
	return r.item, nil
}

func (*countingRestaurantRepository) Ready(context.Context) error { return nil }

func TestReadCacheServesPublicRestaurantReadsAndHonorsETag(t *testing.T) {
	repo := &countingRestaurantRepository{item: restaurant.Restaurant{RestaurantName: "Verde"}}
	cache := &readCacheAdmin{fakeCacheAdmin: &fakeCacheAdmin{}, values: map[string]string{}}
	h := NewHandlerWithCatalogAndReviewAndAuthAndCacheAndGeocoderAndReadCache(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, cache, nil, true)
	path := "/api/v1/restaurants/000000000000000000000001"

	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, path, nil))
	if first.Code != http.StatusOK || cache.sets != 1 || repo.finds != 1 {
		t.Fatalf("first response status=%d sets=%d finds=%d", first.Code, cache.sets, repo.finds)
	}
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("first response missing ETag")
	}

	second := httptest.NewRecorder()
	h.ServeHTTP(second, httptest.NewRequest(http.MethodGet, path, nil))
	if second.Code != http.StatusOK || cache.gets != 2 || cache.sets != 1 || cache.hits != 1 || cache.misses != 1 || repo.finds != 1 {
		t.Fatalf("cached response status=%d gets=%d sets=%d hits=%d misses=%d finds=%d", second.Code, cache.gets, cache.sets, cache.hits, cache.misses, repo.finds)
	}

	conditional := httptest.NewRequest(http.MethodGet, path, nil)
	conditional.Header.Set("If-None-Match", etag)
	third := httptest.NewRecorder()
	h.ServeHTTP(third, conditional)
	if third.Code != http.StatusNotModified {
		t.Fatalf("conditional response status=%d, want %d", third.Code, http.StatusNotModified)
	}
}

func TestReadCacheInvalidationCoversReviewParentDomain(t *testing.T) {
	for _, tc := range []struct {
		path  string
		wants []string
	}{
		{path: "/api/v1/restaurants/000000000000000000000001/reviews", wants: []string{"reviews", "restaurants"}},
		{path: "/api/v1/businesses/add-review/000000000000000000000001", wants: []string{"reviews", "businesses"}},
		{path: "/api/v1/recipes/000000000000000000000001", wants: []string{"recipes", "reviews"}},
	} {
		got := readCacheInvalidationDomains(tc.path)
		if len(got) != len(tc.wants) {
			t.Fatalf("path=%s domains=%v, want %v", tc.path, got, tc.wants)
		}
		for i := range got {
			if got[i] != tc.wants[i] {
				t.Fatalf("path=%s domains=%v, want %v", tc.path, got, tc.wants)
			}
		}
	}
}

func TestReadCacheRemainsDisabledWithoutExplicitFlag(t *testing.T) {
	repo := &countingRestaurantRepository{item: restaurant.Restaurant{RestaurantName: "Verde"}}
	cache := &readCacheAdmin{fakeCacheAdmin: &fakeCacheAdmin{}, values: map[string]string{}}
	h := NewHandlerWithCatalogAndReviewAndAuthAndCache(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, cache)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/000000000000000000000001", nil))
	if res.Code != http.StatusOK || cache.gets != 0 || cache.sets != 0 {
		t.Fatalf("read cache unexpectedly enabled: status=%d gets=%d sets=%d", res.Code, cache.gets, cache.sets)
	}
}

func TestReadCacheUsesRedisWhenConfigured(t *testing.T) {
	address := os.Getenv("REDIS_TEST_ADDR")
	if address == "" {
		t.Skip("REDIS_TEST_ADDR not set")
	}
	store := auth.NewRedisStore(address, "", 0)
	defer store.Close()
	ctx := context.Background()
	if err := store.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	repo := &countingRestaurantRepository{item: restaurant.Restaurant{RestaurantName: "Verde"}}
	h := NewHandlerWithCatalogAndReviewAndAuthAndCacheAndGeocoderAndReadCache(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, store, nil, true)
	path := "/api/v1/restaurants/000000000000000000000002"
	for i := 0; i < 2; i++ {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
		}
	}
	stats, err := store.Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalRequests != 2 || stats.HitRatio != 50 {
		t.Fatalf("stats=%+v, want two requests and 50%% hit ratio", stats)
	}
}

var _ CacheReader = (*readCacheAdmin)(nil)
var _ CacheAdmin = (*readCacheAdmin)(nil)
