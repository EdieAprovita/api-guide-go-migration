package profession

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"os"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/postgres"
	"github.com/eacm/api-guide-go-migration/internal/review"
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
	if err := postgres.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	ownerID, professionID, reviewID := objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID()
	users := user.NewPostgresRepository(pool)
	professions := NewPostgresRepository(pool)
	reviews := review.NewPostgresRepository(pool)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM reviews WHERE id=$1`, reviewID.Hex())
		_, _ = pool.Exec(context.Background(), `DELETE FROM professions WHERE item_id=$1`, professionID.Hex())
		_, _ = pool.Exec(context.Background(), `DELETE FROM catalog_review_entity_types WHERE item_id=$1`, professionID.Hex())
		_, _ = pool.Exec(context.Background(), `DELETE FROM catalog_items WHERE id=$1`, professionID.Hex())
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, ownerID.Hex())
	})
	if _, err := users.Create(ctx, user.User{ID: ownerID, Username: ownerID.Hex(), Email: ownerID.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true}); err != nil {
		t.Fatal(err)
	}

	point := &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{-99.1332, 19.4326}}
	created, err := professions.Create(ctx, Profession{ID: professionID, Author: ownerID, ProfessionName: "Servicios sintéticos", Address: "Centro", Location: point, Specialty: "Legal", Contact: []Contact{{Phone: 555, Email: "test@example.test"}}})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != professionID || created.Location == nil || created.Location.Coordinates != point.Coordinates || created.Specialty != "Legal" || len(created.Contact) != 1 {
		t.Fatalf("created profession = %+v", created)
	}

	createdReview, err := reviews.Create(ctx, review.Review{ID: reviewID, Author: ownerID, Entity: professionID, EntityType: "Business", Rating: 5, Title: "Útil", Content: "Reseña sintética"})
	if err != nil {
		t.Fatalf("create legacy Business review for Profession: %v", err)
	}
	if createdReview.Entity != professionID {
		t.Fatalf("created review entity = %s, want %s", createdReview.Entity.Hex(), professionID.Hex())
	}
	withReview, err := professions.FindByID(ctx, professionID.Hex())
	if err != nil || withReview.NumReviews != 1 || withReview.Rating != 5 || len(withReview.Reviews) != 1 || withReview.Reviews[0] != reviewID {
		t.Fatalf("profession after legacy Business review = %+v, err=%v", withReview, err)
	}

	name, specialty := "Servicios actualizados", "Fiscal"
	updated, err := professions.Update(ctx, professionID.Hex(), UpdatePatch{ProfessionName: &name, Specialty: &specialty})
	if err != nil || updated.ProfessionName != name || updated.Specialty != specialty {
		t.Fatalf("updated profession = %+v, err=%v", updated, err)
	}
	listed, err := professions.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range listed {
		if item.ID == professionID {
			found = true
		}
	}
	if !found {
		t.Fatalf("profession %s not found in list", professionID.Hex())
	}

	if _, err := professions.Delete(ctx, professionID.Hex()); !errors.Is(err, ErrConflict) {
		t.Fatalf("delete profession with review error = %v, want ErrConflict", err)
	}
	if _, err := reviews.FindByID(ctx, reviewID.Hex()); err != nil {
		t.Fatalf("blocked profession delete removed its review: %v", err)
	}
	if _, err := reviews.Delete(ctx, reviewID.Hex(), ownerID.Hex()); err != nil {
		t.Fatal(err)
	}
	withoutReview, err := professions.FindByID(ctx, professionID.Hex())
	if err != nil || withoutReview.NumReviews != 0 || withoutReview.Rating != 0 || len(withoutReview.Reviews) != 0 {
		t.Fatalf("profession after review delete = %+v, err=%v", withoutReview, err)
	}
	if _, err := professions.FindByID(ctx, "bad-id"); err != ErrNotFound {
		t.Fatalf("invalid ID error = %v, want ErrNotFound", err)
	}
}
