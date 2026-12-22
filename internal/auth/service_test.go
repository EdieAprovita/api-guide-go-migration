package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

type memoryStore struct {
	values map[string]string
}

func newMemoryStore() *memoryStore { return &memoryStore{values: map[string]string{}} }
func (m *memoryStore) Set(_ context.Context, key, value string, _ time.Duration) error {
	m.values[key] = value
	return nil
}
func (m *memoryStore) Get(_ context.Context, key string) (string, error) {
	value, ok := m.values[key]
	if !ok {
		return "", ErrStoreNotFound
	}
	return value, nil
}
func (m *memoryStore) Delete(_ context.Context, key string) error { delete(m.values, key); return nil }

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
}
