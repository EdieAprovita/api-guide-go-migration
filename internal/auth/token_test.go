package auth

import (
	"strings"
	"testing"
	"time"
)

func TestIssueAndVerify(t *testing.T) {
	service := NewService(Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client", AccessTTL: time.Minute})
	token, err := service.Issue("507f1f77bcf86cd799439011", "user@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := service.Verify(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != "507f1f77bcf86cd799439011" || claims.Role != "user" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestVerifyRejectsTamperedToken(t *testing.T) {
	service := NewService(Config{Secret: "test-secret", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute})
	token, err := service.Issue("id", "user@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(token, ".")
	parts[1] += "x"
	if _, err := service.Verify(strings.Join(parts, ".")); err == nil {
		t.Fatal("expected tampered token to be rejected")
	}
}

func TestIssueRequiresSecret(t *testing.T) {
	if _, err := NewService(Config{}).Issue("id", "user@example.com", "user"); err != ErrNotConfigured {
		t.Fatalf("error = %v, want %v", err, ErrNotConfigured)
	}
}
