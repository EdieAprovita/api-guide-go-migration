package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config contains only settings needed by the Phase 1 pilot.
type Config struct {
	Port              string
	MongoURI          string
	MongoDatabase     string
	MongoTimeout      time.Duration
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
		Port:              getenv("PORT", "8080"),
		MongoURI:          getenv("MONGODB_URI", "mongodb://localhost:27017"),
		MongoDatabase:     getenv("MONGODB_DATABASE", "vegan_guide"),
		MongoTimeout:      5 * time.Second,
		ShutdownTimeout:   10 * time.Second,
		JWTSecret:         getenv("JWT_SECRET", ""),
		JWTRefreshSecret:  getenv("JWT_REFRESH_SECRET", ""),
		JWTIssuer:         getenv("JWT_ISSUER", "vegan-guide-api"),
		JWTAudience:       getenv("JWT_AUDIENCE", "vegan-guide-client"),
		JWTAccessTTL:      15 * time.Minute,
		JWTRefreshTTL:     7 * 24 * time.Hour,
		RedisAddr:         getenv("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:     os.Getenv("REDIS_PASSWORD"),
		GoogleMapsAPIKey:  os.Getenv("GOOGLE_MAPS_API_KEY"),
		CORSOrigins:       splitCSV(getenv("CORS_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000")),
		RequireHTTPS:      parseBool(getenv("REQUIRE_HTTPS", "false")),
		TrustProxyHeaders: parseBool(getenv("TRUST_PROXY_HEADERS", "false")),
		SecureCookies:     parseBool(getenv("SECURE_COOKIES", "false")),
		ReadCacheEnabled:  parseBool(getenv("READ_CACHE_ENABLED", "false")),
		MaxBodyBytes:      10 * 1024 * 1024,
		RateLimitMax:      100,
		RateLimitWindow:   15 * time.Minute,
		ResetSMTPAddr:     os.Getenv("RESET_SMTP_ADDR"),
		ResetSMTPFrom:     getenv("RESET_SMTP_FROM", "no-reply@localhost"),
	}
	requireHTTPS, err := parseBoolEnv("REQUIRE_HTTPS", false)
	if err != nil {
		return Config{}, err
	}
	trustProxyHeaders, err := parseBoolEnv("TRUST_PROXY_HEADERS", false)
	if err != nil {
		return Config{}, err
	}
	c.RequireHTTPS = requireHTTPS
	c.TrustProxyHeaders = trustProxyHeaders
	secureCookies, err := parseBoolEnv("SECURE_COOKIES", false)
	if err != nil {
		return Config{}, err
	}
	c.SecureCookies = secureCookies
	readCacheEnabled, err := parseBoolEnv("READ_CACHE_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	c.ReadCacheEnabled = readCacheEnabled
	if c.RequireHTTPS && !c.SecureCookies {
		return Config{}, fmt.Errorf("SECURE_COOKIES must be true when REQUIRE_HTTPS is true")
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
	if value := os.Getenv("RATE_LIMIT_WINDOW"); value != "" {
		duration, err := time.ParseDuration(value)
		if err != nil || duration <= 0 {
			return Config{}, fmt.Errorf("RATE_LIMIT_WINDOW must be positive: %q", value)
		}
		c.RateLimitWindow = duration
	}
	for key, target := range map[string]*time.Duration{
		"MONGODB_TIMEOUT":  &c.MongoTimeout,
		"SHUTDOWN_TIMEOUT": &c.ShutdownTimeout,
		"JWT_ACCESS_TTL":   &c.JWTAccessTTL,
		"JWT_REFRESH_TTL":  &c.JWTRefreshTTL,
	} {
		if value := os.Getenv(key); value != "" {
			d, err := time.ParseDuration(value)
			if err != nil || d <= 0 {
				return Config{}, fmt.Errorf("%s must be a positive duration: %q", key, value)
			}
			*target = d
		}
	}
	if value := os.Getenv("PORT"); value != "" {
		port, err := strconv.Atoi(value)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("PORT must be between 1 and 65535: %q", value)
		}
	}
	if value := os.Getenv("REDIS_DB"); value != "" {
		database, err := strconv.Atoi(value)
		if err != nil || database < 0 {
			return Config{}, fmt.Errorf("REDIS_DB must be a non-negative integer: %q", value)
		}
		c.RedisDB = database
	}
	return c, nil
}

func parseBoolEnv(key string, fallback bool) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean: %q", key, value)
	}
	return parsed, nil
}

func parseBool(value string) bool {
	parsed, err := strconv.ParseBool(value)
	return err == nil && parsed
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

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
