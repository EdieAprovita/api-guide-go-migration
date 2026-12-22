package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("MONGODB_TIMEOUT", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.MongoDatabase != "vegan_guide" {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	t.Setenv("PORT", "0")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid port error")
	}
}

func TestLoadRejectsInvalidDuration(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("MONGODB_TIMEOUT", "not-a-duration")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid duration error")
	}
}

func TestLoadRejectsInvalidSecurityBoolean(t *testing.T) {
	t.Setenv("REQUIRE_HTTPS", "treu")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid REQUIRE_HTTPS error")
	}
}

func TestLoadRejectsHTTPSWithoutSecureCookies(t *testing.T) {
	t.Setenv("REQUIRE_HTTPS", "true")
	t.Setenv("SECURE_COOKIES", "false")
	if _, err := Load(); err == nil {
		t.Fatal("expected secure cookie requirement error")
	}
}

func TestLoadParsesSecuritySettings(t *testing.T) {
	t.Setenv("REQUIRE_HTTPS", "true")
	t.Setenv("TRUST_PROXY_HEADERS", "true")
	t.Setenv("SECURE_COOKIES", "true")
	t.Setenv("RATE_LIMIT_WINDOW", "30s")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.RequireHTTPS || !c.TrustProxyHeaders || c.RateLimitWindow.String() != "30s" {
		t.Fatalf("unexpected security config: %+v", c)
	}
}

func TestLoadReadCacheFlagDefaultsOffAndParses(t *testing.T) {
	t.Setenv("READ_CACHE_ENABLED", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.ReadCacheEnabled {
		t.Fatal("read cache must default off during coexistence")
	}
	t.Setenv("READ_CACHE_ENABLED", "true")
	c, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if !c.ReadCacheEnabled {
		t.Fatal("read cache flag was not enabled")
	}
}

func TestLoadRejectsInvalidReadCacheFlag(t *testing.T) {
	t.Setenv("READ_CACHE_ENABLED", "enabled")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid READ_CACHE_ENABLED error")
	}
}
