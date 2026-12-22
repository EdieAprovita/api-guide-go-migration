package review

import (
	"context"
	"errors"
	"testing"
)

type patternDeleteCall struct {
	pattern string
	batch   int
}

type fakePatternDeleter struct {
	calls []patternDeleteCall
	err   error
}

func (f *fakePatternDeleter) DeleteByPattern(_ context.Context, pattern string, batch int) (int, error) {
	f.calls = append(f.calls, patternDeleteCall{pattern: pattern, batch: batch})
	return 1, f.err
}

func TestRedisCacheInvalidatorUsesExpressPatterns(t *testing.T) {
	deleter := &fakePatternDeleter{}
	invalidator := NewRedisCacheInvalidator(deleter)
	if err := invalidator.InvalidateReviewEntity(context.Background(), "Restaurant", "entity-1", "review-1"); err != nil {
		t.Fatal(err)
	}
	want := []string{"reviews:Restaurant:entity-1:*", "reviews:stats:Restaurant:entity-1", "review:review-1", "reviews-for-entity:entity-1", "top-rated-reviews:Restaurant"}
	if len(deleter.calls) != len(want) {
		t.Fatalf("calls = %d, want %d", len(deleter.calls), len(want))
	}
	for index, pattern := range want {
		if deleter.calls[index].pattern != pattern || deleter.calls[index].batch != 100 {
			t.Fatalf("call %d = %+v, want pattern %q batch 100", index, deleter.calls[index], pattern)
		}
	}
}

func TestRedisCacheInvalidatorJoinsCacheErrors(t *testing.T) {
	deleter := &fakePatternDeleter{err: errors.New("redis unavailable")}
	if err := NewRedisCacheInvalidator(deleter).InvalidateReviewEntity(context.Background(), "Restaurant", "entity-1", "review-1"); err == nil {
		t.Fatal("expected invalidation error")
	}
}
