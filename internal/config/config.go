package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	PostgresURL       string
	PostgresTimeout   time.Duration
	Port              string
	ShutdownTimeout   time.Duration
	JWTSecret         string
	JWTRefreshSecret  string
	JWTIssuer         string
	JWTAudience       string
	JWTAccessTTL      time.Duration
	JWTRefreshTTL     time.Duration
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	GoogleMapsAPIKey  string
	CORSOrigins       []string
	RequireHTTPS      bool
	TrustProxyHeaders bool
	SecureCookies     bool
	ReadCacheEnabled  bool
	MaxBodyBytes      int64
	RateLimitMax      int
	RateLimitWindow   time.Duration
	ResetSMTPAddr     string
	ResetSMTPFrom     string
}

func Load() (Config, error) {
	c := Config{
		PostgresURL:      os.Getenv("POSTGRES_URL"),
		PostgresTimeout:  5 * time.Second,
		Port:             getenv("PORT", "8080"),
		ShutdownTimeout:  10 * time.Second,
		JWTSecret:        os.Getenv("JWT_SECRET"),
		JWTRefreshSecret: os.Getenv("JWT_REFRESH_SECRET"),
		JWTIssuer:        getenv("JWT_ISSUER", "vegan-guide-api"),
		JWTAudience:      getenv("JWT_AUDIENCE", "vegan-guide-client"),
		JWTAccessTTL:     15 * time.Minute,
		JWTRefreshTTL:    7 * 24 * time.Hour,
		RedisAddr:        getenv("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:    os.Getenv("REDIS_PASSWORD"),
		GoogleMapsAPIKey: os.Getenv("GOOGLE_MAPS_API_KEY"),
		CORSOrigins:      splitCSV(getenv("CORS_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000")),
		ReadCacheEnabled: false,
		MaxBodyBytes:     10 * 1024 * 1024,
		RateLimitMax:     100,
		RateLimitWindow:  15 * time.Minute,
		ResetSMTPAddr:    os.Getenv("RESET_SMTP_ADDR"),
		ResetSMTPFrom:    getenv("RESET_SMTP_FROM", "no-reply@localhost"),
	}
	for key, target := range map[string]*bool{
		"REQUIRE_HTTPS":       &c.RequireHTTPS,
		"TRUST_PROXY_HEADERS": &c.TrustProxyHeaders,
		"SECURE_COOKIES":      &c.SecureCookies,
	} {
		if value := os.Getenv(key); value != "" {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return Config{}, fmt.Errorf("%s must be boolean: %q", key, value)
			}
			*target = parsed
		}
	}

	if c.PostgresURL == "" {
		return Config{}, fmt.Errorf("POSTGRES_URL is required")
	}
	if c.JWTSecret != "" && c.JWTSecret == c.JWTRefreshSecret {
		return Config{}, fmt.Errorf("JWT_REFRESH_SECRET must differ from JWT_SECRET")
	}
	parsedPostgresURL, err := url.Parse(c.PostgresURL)
	if err != nil || (parsedPostgresURL.Scheme != "postgres" && parsedPostgresURL.Scheme != "postgresql") || parsedPostgresURL.Hostname() == "" {
		return Config{}, fmt.Errorf("POSTGRES_URL must be a valid PostgreSQL URL")
	}

	for key, target := range map[string]*time.Duration{
		"POSTGRES_TIMEOUT":  &c.PostgresTimeout,
		"SHUTDOWN_TIMEOUT":  &c.ShutdownTimeout,
		"JWT_ACCESS_TTL":    &c.JWTAccessTTL,
		"JWT_REFRESH_TTL":   &c.JWTRefreshTTL,
		"RATE_LIMIT_WINDOW": &c.RateLimitWindow,
	} {
		if value := os.Getenv(key); value != "" {
			duration, err := time.ParseDuration(value)
			if err != nil || duration <= 0 {
				return Config{}, fmt.Errorf("%s must be a positive duration: %q", key, value)
			}
			*target = duration
		}
	}
	if value := os.Getenv("PORT"); value != "" {
		port, err := strconv.Atoi(value)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("PORT must be between 1 and 65535: %q", value)
		}
	}
	if value := os.Getenv("MAX_BODY_BYTES"); value != "" {
		bytes, err := strconv.ParseInt(value, 10, 64)
		if err != nil || bytes <= 0 {
			return Config{}, fmt.Errorf("MAX_BODY_BYTES must be positive: %q", value)
		}
		c.MaxBodyBytes = bytes
	}
	if value := os.Getenv("RATE_LIMIT_MAX"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit <= 0 {
			return Config{}, fmt.Errorf("RATE_LIMIT_MAX must be positive: %q", value)
		}
		c.RateLimitMax = limit
	}
	if value := os.Getenv("REDIS_DB"); value != "" {
		database, err := strconv.Atoi(value)
		if err != nil || database < 0 {
			return Config{}, fmt.Errorf("REDIS_DB must be a non-negative integer: %q", value)
		}
		c.RedisDB = database
	}
	if value := os.Getenv("READ_CACHE_ENABLED"); value != "" {
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			return Config{}, fmt.Errorf("READ_CACHE_ENABLED must be boolean: %q", value)
		}
		c.ReadCacheEnabled = enabled
	}
	if c.RequireHTTPS && !c.SecureCookies {
		return Config{}, fmt.Errorf("SECURE_COOKIES must be true when REQUIRE_HTTPS is true")
	}
	return c, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
