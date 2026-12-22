package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/mongodb"
	"github.com/eacm/api-guide-go-migration/internal/review"
)

func main() {
	uri := flag.String("uri", getenv("MONGODB_URI", "mongodb://localhost:27017"), "MongoDB URI (or MONGODB_URI)")
	database := flag.String("database", getenv("MONGODB_DATABASE", "vegan_guide"), "MongoDB database (or MONGODB_DATABASE)")
	timeout := flag.Duration("timeout", envDuration("RECONCILE_TIMEOUT", 30*time.Second), "operation timeout")
	apply := flag.Bool("apply", false, "persist corrections; omitted means dry-run")
	flag.Parse()
	if *timeout <= 0 {
		log.Fatal("-timeout must be positive")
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
	report, err := review.NewMongoRepositoryWithClient(client, *database).ReconcileHelpful(ctx, *apply)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"dryRun":    !*apply,
		"apply":     *apply,
		"scanned":   report.Scanned,
		"divergent": report.Divergent,
		"updated":   report.Updated,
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
		log.Fatalf("%s must be a duration: %v", key, err)
	}
	return duration
}
