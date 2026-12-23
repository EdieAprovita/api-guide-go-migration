package auth

import (
	"context"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestRedisStoreDeleteByPattern(t *testing.T) {
	address := os.Getenv("REDIS_TEST_ADDR")
	if address == "" {
		t.Skip("REDIS_TEST_ADDR not set")
	}
	store := NewRedisStore(address, "", 0)
	defer store.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, key := range []string{"reviews:a", "reviews:b", "reviews:c", "other:a"} {
		if err := store.Set(ctx, key, "1", time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	deleted, err := store.DeleteByPattern(ctx, "reviews:*", 2)
	if err != nil || deleted != 3 {
		t.Fatalf("deleted=%d err=%v, want 3 nil", deleted, err)
	}
	if _, err := store.Get(ctx, "other:a"); err != nil {
		t.Fatalf("non-matching key missing: %v", err)
	}
}

func TestRedisStoreFlush(t *testing.T) {
	address := os.Getenv("REDIS_TEST_ADDR")
	if address == "" {
		t.Skip("REDIS_TEST_ADDR not set")
	}
	store := NewRedisStore(address, "", 0)
	defer store.Close()
	prefix := strconv.FormatInt(time.Now().UnixNano(), 10)
	keys := []string{"cache:tags:flush-test:" + prefix, "go:read:flush-test:" + prefix, "refresh_token:flush-test:" + prefix, "cache:other-service:" + prefix}
	defer store.client.Del(context.Background(), keys...)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	values := map[string]string{keys[0]: "1", keys[1]: "1", keys[2]: "keep", keys[3]: "keep"}
	for key, value := range values {
		if err := store.Set(ctx, key, value, time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	for _, key := range keys[:2] {
		if _, err := store.Get(ctx, key); err != ErrStoreNotFound {
			t.Errorf("get after flush for %s err=%v, want %v", key, err, ErrStoreNotFound)
		}
	}
	if value, err := store.Get(ctx, keys[2]); err != nil || value != "keep" {
		t.Fatalf("session value=%q err=%v, want keep", value, err)
	}
	if value, err := store.Get(ctx, keys[3]); err != nil || value != "keep" {
		t.Fatalf("unrelated cache value=%q err=%v, want keep", value, err)
	}
}

func TestRedisStoreSessionTransitions(t *testing.T) {
	address := os.Getenv("REDIS_TEST_ADDR")
	if address == "" {
		t.Skip("REDIS_TEST_ADDR not set")
	}
	store := NewRedisStore(address, "", 0)
	defer store.Close()
	service := NewService(Config{Secret: "access", RefreshSecret: "refresh", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute, RefreshTTL: time.Minute}, store)
	userID := "redis-test-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	pair, err := service.IssuePair(context.Background(), userID, "redis@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	successes := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := service.RefreshTokens(context.Background(), pair.RefreshToken)
			successes <- err == nil
		}()
	}
	wg.Wait()
	close(successes)
	count := 0
	for success := range successes {
		if success {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("refresh successes=%d, want 1", count)
	}
	if err := service.RevokeAllUserTokens(context.Background(), userID); err != nil {
		t.Fatal(err)
	}
	newPair, err := service.IssuePair(context.Background(), userID, "redis@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.VerifyAccess(context.Background(), newPair.AccessToken); err != nil {
		t.Fatalf("new login after revoke: %v", err)
	}
	if _, err := service.VerifyAccess(context.Background(), pair.AccessToken); err != ErrInvalidToken {
		t.Fatalf("old access after new login error=%v, want invalid token", err)
	}
	legacyID := userID + "-legacy"
	oldToken, err := service.Issue(legacyID, "legacy@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Set(context.Background(), userRevocationKey(legacyID), "revoked", time.Hour); err != nil {
		t.Fatal(err)
	}
	legacyPair, err := service.IssuePair(context.Background(), legacyID, "legacy@example.com", "user")
	if err != nil {
		t.Fatalf("login with legacy revocation marker: %v", err)
	}
	if _, err := service.VerifyAccess(context.Background(), legacyPair.AccessToken); err != nil {
		t.Fatalf("new token with migrated version: %v", err)
	}
	if _, err := service.VerifyAccess(context.Background(), oldToken); err != ErrInvalidToken {
		t.Fatalf("legacy token after migration error=%v, want invalid token", err)
	}
	if ttl := store.client.PTTL(context.Background(), userRevocationKey(legacyID)).Val(); ttl != -1 {
		t.Fatalf("migrated version TTL=%s, want persistent", ttl)
	}
}

func TestRedisStoreTagsAndStats(t *testing.T) {
	address := os.Getenv("REDIS_TEST_ADDR")
	if address == "" {
		t.Skip("REDIS_TEST_ADDR not set")
	}
	store := NewRedisStore(address, "", 0)
	defer store.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := store.Set(ctx, "reviews:tagged", "1", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := store.TrackTags(ctx, "reviews:tagged", []string{"reviews"}); err != nil {
		t.Fatal(err)
	}
	deleted, err := store.DeleteByTag(ctx, "reviews", 100)
	if err != nil || deleted != 1 {
		t.Fatalf("deleted=%d err=%v, want 1 nil", deleted, err)
	}
	stats, err := store.Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stats.MemoryUsage == "" || stats.Uptime < 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}
