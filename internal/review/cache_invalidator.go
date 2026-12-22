package review

import (
	"context"
	"errors"
	"fmt"
)

type CacheInvalidator interface {
	InvalidateReviewEntity(context.Context, string, string, string) error
}

type patternDeleter interface {
	DeleteByPattern(context.Context, string, int) (int, error)
}

type RedisCacheInvalidator struct {
	deleter   patternDeleter
	batchSize int
}

func NewRedisCacheInvalidator(deleter patternDeleter) *RedisCacheInvalidator {
	return &RedisCacheInvalidator{deleter: deleter, batchSize: 100}
}

func (i *RedisCacheInvalidator) InvalidateReviewEntity(ctx context.Context, entityType, entityID, reviewID string) error {
	if i == nil || i.deleter == nil {
		return nil
	}
	patterns := []string{
		fmt.Sprintf("reviews:%s:%s:*", entityType, entityID),
		fmt.Sprintf("reviews:stats:%s:%s", entityType, entityID),
		fmt.Sprintf("review:%s", reviewID),
		fmt.Sprintf("reviews-for-entity:%s", entityID),
		fmt.Sprintf("top-rated-reviews:%s", entityType),
	}
	var joined error
	for _, pattern := range patterns {
		if _, err := i.deleter.DeleteByPattern(ctx, pattern, i.batchSize); err != nil {
			joined = errors.Join(joined, fmt.Errorf("invalidate %s: %w", pattern, err))
		}
	}
	return joined
}
