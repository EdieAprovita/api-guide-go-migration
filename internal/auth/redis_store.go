package auth

import (
	"context"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
	hits   atomic.Uint64
	misses atomic.Uint64
}

type CacheStats struct {
	HitRatio      float64 `json:"hitRatio"`
	TotalRequests int     `json:"totalRequests"`
	CacheSize     int64   `json:"cacheSize"`
	MemoryUsage   string  `json:"memoryUsage"`
	Uptime        int64   `json:"uptime"`
}

func NewRedisStore(address, password string, database int) *RedisStore {
	return &RedisStore{client: redis.NewClient(&redis.Options{Addr: address, Password: password, DB: database})}
}

func (s *RedisStore) RecordCacheHit()  { s.hits.Add(1) }
func (s *RedisStore) RecordCacheMiss() { s.misses.Add(1) }

func (s *RedisStore) Ping(ctx context.Context) error { return s.client.Ping(ctx).Err() }

func (s *RedisStore) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return s.client.Set(ctx, key, value, ttl).Err()
}

func (s *RedisStore) Get(ctx context.Context, key string) (string, error) {
	value, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", ErrStoreNotFound
	}
	return value, err
}

func (s *RedisStore) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, key).Err()
}

func (s *RedisStore) RotateRefresh(ctx context.Context, key, versionKey, current, next string, version int64, ttl time.Duration) (bool, error) {
	result, err := s.client.Eval(ctx, `local v=redis.call('GET', KEYS[2]) or '0'; if v == 'revoked' then v='1'; redis.call('SET', KEYS[2], v) end; if v ~= ARGV[4] or redis.call('GET', KEYS[1]) ~= ARGV[1] then return 0 end; redis.call('SET', KEYS[1], ARGV[2], 'PX', ARGV[3]); return 1`, []string{key, versionKey}, current, next, ttl.Milliseconds(), version).Int()
	return result == 1, err
}

func (s *RedisStore) IssueRefresh(ctx context.Context, refreshKey, versionKey, token string, version int64, ttl time.Duration) error {
	return s.client.Eval(ctx, `local v=redis.call('GET', KEYS[2]) or '0'; if v == 'revoked' then v='1'; redis.call('SET', KEYS[2], v) end; if v ~= ARGV[3] then return redis.error_reply('session revoked during login') end; redis.call('SET', KEYS[1], ARGV[1], 'PX', ARGV[2]); return 1`, []string{refreshKey, versionKey}, token, ttl.Milliseconds(), version).Err()
}

func (s *RedisStore) RevokeRefresh(ctx context.Context, refreshKey, versionKey string) error {
	return s.client.Eval(ctx, `redis.call('DEL', KEYS[1]); if redis.call('GET', KEYS[2]) == 'revoked' then redis.call('SET', KEYS[2], '1') end; redis.call('INCR', KEYS[2]); return 1`, []string{refreshKey, versionKey}).Err()
}

func (s *RedisStore) Flush(ctx context.Context) error {
	for _, pattern := range []string{"cache:tags:*", "go:read:*"} {
		if _, err := s.DeleteByPattern(ctx, pattern, 100); err != nil {
			return err
		}
	}
	s.hits.Store(0)
	s.misses.Store(0)
	return nil
}

func (s *RedisStore) Stats(ctx context.Context) (CacheStats, error) {
	info, err := s.client.Info(ctx, "memory", "server").Result()
	if err != nil {
		return CacheStats{}, err
	}
	size, err := s.client.DBSize(ctx).Result()
	if err != nil {
		return CacheStats{}, err
	}
	hits := s.hits.Load()
	misses := s.misses.Load()
	total := hits + misses
	ratio := 0.0
	if total > 0 {
		ratio = float64(hits) / float64(total) * 100
	}
	return CacheStats{HitRatio: ratio, TotalRequests: int(total), MemoryUsage: infoValue(info, "used_memory_human"), Uptime: infoInt64(info, "uptime_in_seconds"), CacheSize: size}, nil
}

func (s *RedisStore) DeleteByTag(ctx context.Context, tag string, _ int) (int, error) {
	indexKey := "cache:tags:" + tag
	keys, err := s.client.SMembers(ctx, indexKey).Result()
	if err != nil {
		return 0, err
	}
	deleted := 0
	if len(keys) > 0 {
		count, err := s.client.Del(ctx, keys...).Result()
		if err != nil {
			return 0, err
		}
		deleted = int(count)
	}
	if err := s.client.Del(ctx, indexKey).Err(); err != nil {
		return deleted, err
	}
	return deleted, nil
}

func (s *RedisStore) TrackTags(ctx context.Context, key string, tags []string) error {
	pipe := s.client.TxPipeline()
	for _, tag := range tags {
		if strings.TrimSpace(tag) != "" {
			pipe.SAdd(ctx, "cache:tags:"+tag, key)
		}
	}
	_, err := pipe.Exec(ctx)
	return err
}

func infoValue(info, key string) string {
	for _, line := range strings.Split(info, "\n") {
		if strings.HasPrefix(line, key+":") {
			return strings.TrimSpace(strings.TrimPrefix(line, key+":"))
		}
	}
	return "Unknown"
}

func infoInt64(info, key string) int64 {
	value, err := strconv.ParseInt(infoValue(info, key), 10, 64)
	if err != nil {
		return 0
	}
	return value
}

func (s *RedisStore) DeleteByPattern(ctx context.Context, pattern string, batchSize int) (int, error) {
	if batchSize <= 0 {
		batchSize = 100
	}
	iterator := s.client.Scan(ctx, 0, pattern, 0).Iterator()
	keys := make([]string, 0, batchSize)
	deleted := 0
	flush := func() error {
		if len(keys) == 0 {
			return nil
		}
		count, err := s.client.Del(ctx, keys...).Result()
		if err != nil {
			return err
		}
		deleted += int(count)
		keys = keys[:0]
		return nil
	}
	for iterator.Next(ctx) {
		keys = append(keys, iterator.Val())
		if len(keys) == batchSize {
			if err := flush(); err != nil {
				return deleted, err
			}
		}
	}
	if err := iterator.Err(); err != nil {
		return deleted, err
	}
	if err := flush(); err != nil {
		return deleted, err
	}
	return deleted, nil
}

func (s *RedisStore) Close() error { return s.client.Close() }
