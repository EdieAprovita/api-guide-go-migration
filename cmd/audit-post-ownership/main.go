package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/mongodb"
	"github.com/eacm/api-guide-go-migration/internal/post"
)

func main() {
	uri := flag.String("uri", getenv("MONGODB_URI", "mongodb://localhost:27017"), "MongoDB URI (or MONGODB_URI)")
	database := flag.String("database", getenv("MONGODB_DATABASE", "vegan_guide"), "MongoDB database (or MONGODB_DATABASE)")
	timeout := flag.Duration("timeout", envDuration("AUDIT_TIMEOUT", 30*time.Second), "operation timeout")
	sample := flag.Int("sample", 20, "maximum missing-owner IDs to include")
	flag.Parse()
	if *timeout <= 0 {
		log.Fatal("-timeout must be positive")
	}
	if *sample < 0 {
		log.Fatal("-sample must be non-negative")
	}
	client, err := mongodb.NewClient(*uri, *timeout)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Disconnect(ctx); err != nil {
			log.Printf("mongo disconnect: %v", err)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	report, err := post.NewMongoRepositoryWithClient(client, *database).AuditOwnership(ctx, *sample)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"dryRun":       true,
		"scanned":      report.Scanned,
		"owned":        report.Owned,
		"missingOwner": report.MissingOwner,
		"sampleIDs":    report.SampleIDs,
	}); err != nil {
		log.Fatal(err)
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		log.Fatalf("%s must be a valid duration: %v", key, err)
	}
	return duration
}
