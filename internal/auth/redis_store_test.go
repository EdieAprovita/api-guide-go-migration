package auth

import (
	"context"
	"os"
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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := store.Set(ctx, "cache:flush-test", "1", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := store.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, "cache:flush-test"); err != ErrStoreNotFound {
		t.Fatalf("get after flush err=%v, want %v", err, ErrStoreNotFound)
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
