package config

import (
	"testing"
	"time"
)

const testPostgresURL = "postgres://user:password@127.0.0.1:55438/api?sslmode=disable"

func usePostgresURL(t *testing.T) {
	t.Helper()
	t.Setenv("POSTGRES_URL", testPostgresURL)
}

func TestLoadDefaults(t *testing.T) {
	usePostgresURL(t)
	t.Setenv("PORT", "")
	t.Setenv("CORS_ORIGINS", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.PostgresURL != testPostgresURL || c.PostgresTimeout != 5*time.Second {
		t.Fatalf("unexpected PostgreSQL defaults: %+v", c)
	}
	if c.JWTAccessTTL != 15*time.Minute || c.JWTRefreshTTL != 7*24*time.Hour {
		t.Fatalf("unexpected auth defaults: %+v", c)
	}
	if len(c.CORSOrigins) != 2 || c.MaxBodyBytes != 10*1024*1024 || c.RateLimitMax != 100 {
		t.Fatalf("unexpected HTTP defaults: %+v", c)
	}
	if c.ReadCacheEnabled || c.RedisDB != 0 {
		t.Fatalf("unexpected optional service defaults: %+v", c)
	}
}

func TestLoadRequiresPostgresURL(t *testing.T) {
	t.Setenv("POSTGRES_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("POSTGRES_URL is required")
	}
}

func TestLoadRejectsEqualJWTSecrets(t *testing.T) {
	usePostgresURL(t)
	t.Setenv("JWT_SECRET", "same-secret")
	t.Setenv("JWT_REFRESH_SECRET", "same-secret")

	if _, err := Load(); err == nil {
		t.Fatal("Load accepted identical JWT_SECRET and JWT_REFRESH_SECRET")
	}
}

func TestLoadValidatesPostgresURL(t *testing.T) {
	for _, value := range []string{"mysql://localhost/api", "postgres://", "not-a-url"} {
		t.Setenv("POSTGRES_URL", value)
		if _, err := Load(); err == nil {
			t.Errorf("Load accepted invalid PostgreSQL URL %q", value)
		}
	}
}

func TestLoadRejectsInvalidPortAndDuration(t *testing.T) {
	usePostgresURL(t)
	t.Setenv("PORT", "0")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid port error")
	}
	t.Setenv("PORT", "8080")
	t.Setenv("POSTGRES_TIMEOUT", "not-a-duration")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid duration error")
	}
}

func TestLoadRejectsInvalidSecurityBoolean(t *testing.T) {
	usePostgresURL(t)
	t.Setenv("REQUIRE_HTTPS", "true-ish")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid boolean error")
	}
}

func TestLoadRequiresSecureCookiesForHTTPS(t *testing.T) {
	usePostgresURL(t)
	t.Setenv("REQUIRE_HTTPS", "true")
	t.Setenv("SECURE_COOKIES", "false")
	if _, err := Load(); err == nil {
		t.Fatal("expected secure cookie requirement error")
	}
}

func TestLoadParsesSecuritySettings(t *testing.T) {
	usePostgresURL(t)
	t.Setenv("REQUIRE_HTTPS", "true")
	t.Setenv("TRUST_PROXY_HEADERS", "true")
	t.Setenv("SECURE_COOKIES", "true")
	t.Setenv("RATE_LIMIT_WINDOW", "30s")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.RequireHTTPS || !c.TrustProxyHeaders || c.RateLimitWindow != 30*time.Second {
		t.Fatalf("unexpected security config: %+v", c)
	}
}

func TestLoadReadCacheDefaultsOffAndParses(t *testing.T) {
	usePostgresURL(t)
	t.Setenv("READ_CACHE_ENABLED", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.ReadCacheEnabled {
		t.Fatal("read cache must default off")
	}
	t.Setenv("READ_CACHE_ENABLED", "true")
	c, err = Load()
	if err != nil || !c.ReadCacheEnabled {
		t.Fatalf("read cache setting = %t, error = %v", c.ReadCacheEnabled, err)
	}
	t.Setenv("READ_CACHE_ENABLED", "enabled")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid READ_CACHE_ENABLED error")
	}
}

func TestLoadRejectsInvalidNumericLimits(t *testing.T) {
	usePostgresURL(t)
	for key, value := range map[string]string{
		"MAX_BODY_BYTES": "0",
		"RATE_LIMIT_MAX": "-1",
		"REDIS_DB":       "-1",
	} {
		t.Setenv(key, value)
		if _, err := Load(); err == nil {
			t.Errorf("Load accepted %s=%s", key, value)
		}
		t.Setenv(key, "")
	}
}
