package market

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"os"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/postgres"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

func TestPostgresRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_URL must target a disposable local database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := postgres.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	ownerID, id, duplicateID := objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID()
	userRepo := user.NewPostgresRepository(pool)
	if _, err := userRepo.Create(ctx, user.User{ID: ownerID, Username: ownerID.Hex(), Email: ownerID.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM catalog_review_entity_types WHERE item_id=ANY($1)`, []string{id.Hex(), duplicateID.Hex()})
		_, _ = pool.Exec(context.Background(), `DELETE FROM markets WHERE item_id=ANY($1)`, []string{id.Hex(), duplicateID.Hex()})
		_, _ = pool.Exec(context.Background(), `DELETE FROM catalog_items WHERE id=ANY($1)`, []string{id.Hex(), duplicateID.Hex()})
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, ownerID.Hex())
	})

	repo := NewPostgresRepository(pool)
	location := &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{-99.1332, 19.4326}}
	created, err := repo.Create(ctx, Market{ID: id, Author: ownerID, MarketName: "Synthetic Market " + id.Hex(), Address: "Centro", Location: location, Image: "market.png", TypeMarket: "Local"})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != id || created.Author != ownerID || created.Location == nil || created.Location.Coordinates != location.Coordinates || created.Image != "market.png" || created.TypeMarket != "Local" {
		t.Fatalf("created market = %+v", created)
	}
	if _, err := repo.Create(ctx, Market{ID: duplicateID, Author: ownerID, MarketName: created.MarketName, Address: "Otra", Image: "market-duplicate.png", TypeMarket: "Local"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate market error = %v, want ErrConflict", err)
	}

	name := "Updated Market " + id.Hex()
	updated, err := repo.Update(ctx, id.Hex(), UpdatePatch{MarketName: &name})
	if err != nil || updated.MarketName != name {
		t.Fatalf("updated market = %+v, err=%v", updated, err)
	}
	listed, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range listed {
		if item.ID == id {
			found = true
		}
	}
	if !found {
		t.Fatalf("created market %s missing from list", id.Hex())
	}
	deleted, err := repo.Delete(ctx, id.Hex())
	if err != nil || deleted.ID != id {
		t.Fatalf("deleted market = %+v, err=%v", deleted, err)
	}
	if _, err := repo.FindByID(ctx, id.Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted lookup error = %v, want ErrNotFound", err)
	}
}
