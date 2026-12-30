package business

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
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cancel)
	t.Cleanup(func() { pool.Close() })
	if err := postgres.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	ownerID, businessID := objectid.NewObjectID(), objectid.NewObjectID()
	users := user.NewPostgresRepository(pool)
	if _, err := users.Create(ctx, user.User{ID: ownerID, Username: ownerID.Hex(), Email: ownerID.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM businesses WHERE item_id = $1`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id = $1`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_items WHERE id = $1`, businessID.Hex())
		_ = users.Delete(ctx, ownerID.Hex())
	})
	repo := NewPostgresRepository(pool)
	point := &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{-99.1332, 19.4326}}
	created, err := repo.Create(ctx, Business{ID: businessID, Author: ownerID, NamePlace: "  Verde  ", Address: "Avenida", Location: point, Image: "image.png", Contact: []Contact{{Phone: "555"}}, Budget: 35.5, TypeBusiness: "restaurant", Hours: []Hours{{DayOfWeek: "Monday", OpenTime: "09:00", CloseTime: "17:00"}}})
	if err != nil {
		t.Fatal(err)
	}
	if created.NamePlace != "Verde" || created.Location == nil || created.Location.Coordinates != point.Coordinates || created.Rating != 0 || created.NumReviews != 0 || len(created.Contact) != 1 || len(created.Hours) != 1 {
		t.Fatalf("created business = %+v", created)
	}
	if _, err := repo.Create(ctx, Business{ID: objectid.NewObjectID(), Author: ownerID, NamePlace: "Verde", Address: "Other", TypeBusiness: "market"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate name error = %v, want ErrConflict", err)
	}
	newAddress := "Calle nueva"
	newHours := []Hours{{DayOfWeek: "Tuesday", OpenTime: "10:00", CloseTime: "18:00"}}
	updated, err := repo.Update(ctx, businessID.Hex(), UpdatePatch{Address: &newAddress, Hours: &newHours})
	if err != nil || updated.Address != newAddress || updated.Hours[0].DayOfWeek != "Tuesday" {
		t.Fatalf("updated business = %+v, err=%v", updated, err)
	}
	listed, err := repo.List(ctx)
	if err != nil || len(listed) != 1 || listed[0].ID != businessID {
		t.Fatalf("list = %+v, err=%v", listed, err)
	}
	deleted, err := repo.Delete(ctx, businessID.Hex())
	if err != nil || deleted.ID != businessID {
		t.Fatalf("delete = %+v, err=%v", deleted, err)
	}
	if _, err := repo.FindByID(ctx, businessID.Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted lookup error = %v", err)
	}
}
