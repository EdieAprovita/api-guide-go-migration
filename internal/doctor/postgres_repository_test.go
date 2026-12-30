package doctor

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
		t.Skip("POSTGRES_TEST_URL must target disposable local database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ownerID, itemID := objectid.NewObjectID(), objectid.NewObjectID()
	users := user.NewPostgresRepository(pool)
	if _, err := users.Create(ctx, user.User{ID: ownerID, Username: ownerID.Hex(), Email: ownerID.Hex() + "@example.test", Password: "synthetic-hash", IsActive: true}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM doctors WHERE item_id=$1`, itemID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id=$1`, itemID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_items WHERE id=$1`, itemID.Hex())
		_ = users.Delete(ctx, ownerID.Hex())
	})
	repo := NewPostgresRepository(pool)
	uniqueName := "Dra. Sintética " + itemID.Hex()
	point := &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{-99.1332, 19.4326}}
	created, err := repo.Create(ctx, Doctor{ID: itemID, Author: ownerID, DoctorName: " " + uniqueName + " ", Address: "Centro", Location: point, Image: "doctor.png", Specialty: "Pediatría", Contact: []Contact{{Phone: "555", Email: "test@example.test"}}})
	if err != nil {
		t.Fatal(err)
	}
	if created.DoctorName != uniqueName || created.Location == nil || created.Location.Coordinates != point.Coordinates || len(created.Contact) != 1 || created.Rating != 0 || created.Reviews == nil {
		t.Fatalf("created doctor = %+v", created)
	}
	if _, err = repo.Create(ctx, Doctor{ID: objectid.NewObjectID(), Author: ownerID, DoctorName: uniqueName, Address: "otro", Image: "doctor-duplicate.png", Specialty: "General"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate name error=%v, want ErrConflict", err)
	}
	newName, newPhone := "Dra. Actualizada", "777"
	updated, err := repo.Update(ctx, itemID.Hex(), UpdatePatch{DoctorName: &newName, Contact: &[]Contact{{Phone: newPhone}}})
	if err != nil || updated.DoctorName != newName || updated.Contact[0].Phone != newPhone {
		t.Fatalf("updated doctor=%+v err=%v", updated, err)
	}
	listed, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, v := range listed {
		if v.ID == itemID {
			found = true
		}
	}
	if !found {
		t.Fatalf("created doctor absent from list: %+v", listed)
	}
	deleted, err := repo.Delete(ctx, itemID.Hex())
	if err != nil || deleted.ID != itemID {
		t.Fatalf("delete=%+v err=%v", deleted, err)
	}
	if _, err = repo.FindByID(ctx, itemID.Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted lookup error=%v", err)
	}
}
