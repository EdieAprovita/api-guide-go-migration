package auth

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"
)

type memoryStore struct {
	mu     sync.Mutex
	values map[string]string
}

func newMemoryStore() *memoryStore { return &memoryStore{values: map[string]string{}} }
func (m *memoryStore) Set(_ context.Context, key, value string, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.values[key] = value
	return nil
}
func (m *memoryStore) Get(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.values[key]
	if !ok {
		return "", ErrStoreNotFound
	}
	return value, nil
}
func (m *memoryStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.values, key)
	return nil
}

func (m *memoryStore) RotateRefresh(_ context.Context, key, versionKey, current, next string, version int64, _ time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.values[key] != current || m.version(versionKey) != version {
		return false, nil
	}
	m.values[key] = next
	return true, nil
}

func (m *memoryStore) IssueRefresh(_ context.Context, refreshKey, versionKey, token string, version int64, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.version(versionKey) != version {
		return ErrInvalidToken
	}
	m.values[refreshKey] = token
	return nil
}

func (m *memoryStore) RevokeRefresh(_ context.Context, refreshKey, versionKey string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.values, refreshKey)
	m.values[versionKey] = strconv.FormatInt(m.version(versionKey)+1, 10)
	return nil
}

func (m *memoryStore) version(key string) int64 {
	value, _ := strconv.ParseInt(m.values[key], 10, 64)
	return value
}

func TestRefreshTokensRotateAndRejectReplay(t *testing.T) {
	store := newMemoryStore()
	service := NewService(Config{Secret: "access", RefreshSecret: "refresh", Issuer: "vegan-guide-api", Audience: "vegan-guide-client", AccessTTL: time.Minute, RefreshTTL: 7 * 24 * time.Hour}, store)
	pair, err := service.IssuePair(context.Background(), "user-1", "u@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" || pair.AccessToken == pair.RefreshToken {
		t.Fatalf("unexpected token pair: %+v", pair)
	}
	next, err := service.RefreshTokens(context.Background(), pair.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if next.RefreshToken == pair.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}
	if _, err := service.RefreshTokens(context.Background(), pair.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("replayed refresh token error = %v, want ErrInvalidToken", err)
	}
}

func TestConcurrentRefreshRotationSucceedsOnce(t *testing.T) {
	service := NewService(Config{Secret: "access", RefreshSecret: "refresh", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute}, newMemoryStore())
	pair, err := service.IssuePair(context.Background(), "user-1", "u@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := service.RefreshTokens(context.Background(), pair.RefreshToken); err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if successes != 1 {
		t.Fatalf("concurrent refresh successes=%d, want 1", successes)
	}
}

func TestBlacklistedAndRevokedAccessTokensAreRejected(t *testing.T) {
	store := newMemoryStore()
	service := NewService(Config{Secret: "access", RefreshSecret: "refresh", Issuer: "vegan-guide-api", Audience: "vegan-guide-client", AccessTTL: time.Minute, RefreshTTL: time.Hour}, store)
	pair, err := service.IssuePair(context.Background(), "user-1", "u@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.VerifyAccess(context.Background(), pair.AccessToken); err != nil {
		t.Fatal(err)
	}
	if err := service.Blacklist(context.Background(), pair.AccessToken); err != nil {
		t.Fatal(err)
	}
	if _, err := service.VerifyAccess(context.Background(), pair.AccessToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("blacklisted token error = %v, want ErrInvalidToken", err)
	}
	pair, err = service.IssuePair(context.Background(), "user-1", "u@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RevokeAllUserTokens(context.Background(), "user-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.VerifyAccess(context.Background(), pair.AccessToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("revoked user token error = %v, want ErrInvalidToken", err)
	}
	newPair, err := service.IssuePair(context.Background(), "user-1", "u@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.VerifyAccess(context.Background(), newPair.AccessToken); err != nil {
		t.Fatalf("new login after revoke should work: %v", err)
	}
	if _, err := service.VerifyAccess(context.Background(), pair.AccessToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("pre-revoke access token after new login error=%v, want ErrInvalidToken", err)
	}
}

func TestVerifyAccessRejectsRefreshTokenWhenSecretsMatch(t *testing.T) {
	store := newMemoryStore()
	service := NewService(Config{
		Secret:        "same-secret",
		RefreshSecret: "same-secret",
		Issuer:        "vegan-guide-api",
		Audience:      "vegan-guide-client",
		AccessTTL:     time.Minute,
		RefreshTTL:    time.Hour,
	}, store)
	pair, err := service.IssuePair(context.Background(), "user-1", "u@example.com", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.VerifyAccess(context.Background(), pair.AccessToken); err != nil {
		t.Fatalf("VerifyAccess(access token) error = %v", err)
	}

	if _, err := service.VerifyAccess(context.Background(), pair.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("VerifyAccess(refresh token) error = %v, want ErrInvalidToken", err)
	}
}
