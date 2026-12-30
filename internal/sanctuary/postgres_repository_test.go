package sanctuary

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
		_, _ = pool.Exec(context.Background(), `DELETE FROM sanctuaries WHERE item_id=ANY($1)`, []string{id.Hex(), duplicateID.Hex()})
		_, _ = pool.Exec(context.Background(), `DELETE FROM catalog_items WHERE id=ANY($1)`, []string{id.Hex(), duplicateID.Hex()})
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, ownerID.Hex())
	})

	repo := NewPostgresRepository(pool)
	location := &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{-99.1332, 19.4326}}
	lastVaccine := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
	created, err := repo.Create(ctx, Sanctuary{ID: id, Author: ownerID, SanctuaryName: "Synthetic Sanctuary " + id.Hex(), Address: "Sur", Location: location, Image: "sanctuary.png", TypeofSanctuary: "Wildlife", Animals: []Animal{{AnimalName: "Luna", Specie: "Fox", Age: 4, Gender: "female", Habitat: "forest", Diet: []string{"fruit"}, Image: "fox.png", Vaccines: []string{"rabies"}, LastVaccine: &lastVaccine}}, Capacity: 12, Caretakers: []string{"Ana"}, Contact: []Contact{{Phone: 5551234, Email: "contact@example.test", Facebook: "fb"}}})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != id || created.Author != ownerID || created.Location == nil || created.Location.Coordinates != location.Coordinates || created.Capacity != 12 || len(created.Animals) != 1 || created.Animals[0].LastVaccine == nil || !created.Animals[0].LastVaccine.Equal(lastVaccine) || len(created.Caretakers) != 1 || len(created.Contact) != 1 {
		t.Fatalf("created sanctuary = %+v", created)
	}
	if _, err := repo.Create(ctx, Sanctuary{ID: duplicateID, Author: ownerID, SanctuaryName: created.SanctuaryName, Image: "x", TypeofSanctuary: "Wildlife"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate sanctuary error = %v, want ErrConflict", err)
	}

	capacity := 15
	updated, err := repo.Update(ctx, id.Hex(), UpdatePatch{Capacity: &capacity})
	if err != nil || updated.Capacity != capacity || len(updated.Animals) != 1 || len(updated.Contact) != 1 {
		t.Fatalf("updated sanctuary = %+v, err=%v", updated, err)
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
		t.Fatalf("created sanctuary %s missing from list", id.Hex())
	}
	deleted, err := repo.Delete(ctx, id.Hex())
	if err != nil || deleted.ID != id {
		t.Fatalf("deleted sanctuary = %+v, err=%v", deleted, err)
	}
	if _, err := repo.FindByID(ctx, id.Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted lookup error = %v, want ErrNotFound", err)
	}
}
