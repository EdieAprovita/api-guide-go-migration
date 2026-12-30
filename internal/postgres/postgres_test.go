package postgres

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestNewPoolRejectsInvalidURL(t *testing.T) {
	if _, err := NewPool(context.Background(), "mysql://user:secret@localhost/db"); err == nil {
		t.Fatal("expected invalid PostgreSQL URL error")
	} else if got := err.Error(); got == "" || strings.Contains(got, "secret") {
		t.Fatalf("error must be useful without disclosing credentials: %q", got)
	}
}

func TestPostgresMigrationIntegration(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("second migration run: %v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 13 {
		t.Fatalf("applied migration count = %d, want 13", count)
	}
	var nullable string
	if err := pool.QueryRow(ctx, `SELECT is_nullable FROM information_schema.columns WHERE table_name = 'review_helpful_votes' AND column_name = 'created_at'`).Scan(&nullable); err != nil {
		t.Fatal(err)
	}
	if nullable != "YES" {
		t.Fatalf("review vote created_at is_nullable = %q, want YES", nullable)
	}
	var requiredImages int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns WHERE column_name = 'image' AND table_name IN ('doctors', 'markets') AND is_nullable = 'NO'`).Scan(&requiredImages); err != nil {
		t.Fatal(err)
	}
	if requiredImages != 2 {
		t.Fatalf("required Doctor/Market image columns = %d, want 2", requiredImages)
	}
	var marketTypeCheck bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'markets'::regclass AND conname = 'markets_type_market_check')`).Scan(&marketTypeCheck); err != nil {
		t.Fatal(err)
	}
	if marketTypeCheck {
		t.Fatal("market type enum constraint must be removed for legacy text values")
	}
	var postgisReady bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'postgis')").Scan(&postgisReady); err != nil {
		t.Fatal(err)
	}
	if !postgisReady {
		t.Fatal("PostGIS extension was not installed by migration")
	}
}
