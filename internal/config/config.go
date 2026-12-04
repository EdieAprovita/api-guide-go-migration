package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config contains only settings needed by the Phase 1 pilot.
type Config struct {
	Port            string
	MongoURI        string
	MongoDatabase   string
	MongoTimeout    time.Duration
	ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	c := Config{
		Port:            getenv("PORT", "8080"),
		MongoURI:        getenv("MONGODB_URI", "mongodb://localhost:27017"),
		MongoDatabase:   getenv("MONGODB_DATABASE", "vegan_guide"),
		MongoTimeout:    5 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}
	for key, target := range map[string]*time.Duration{
		"MONGODB_TIMEOUT":  &c.MongoTimeout,
		"SHUTDOWN_TIMEOUT": &c.ShutdownTimeout,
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
	return c, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
