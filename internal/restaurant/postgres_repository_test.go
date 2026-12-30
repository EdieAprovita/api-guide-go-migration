package restaurant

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
	ownerID, reviewerID, legacyReviewerID := objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID()
	restaurantID, outsideID := objectid.NewObjectID(), objectid.NewObjectID()
	users := user.NewPostgresRepository(pool)
	for _, id := range []objectid.ObjectID{ownerID, reviewerID, legacyReviewerID} {
		if _, err := users.Create(ctx, user.User{ID: id, Username: id.Hex(), Email: id.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true}); err != nil {
			t.Fatal(err)
		}
	}
	repo := NewPostgresRepository(pool)
	inside := &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{-99.1332, 19.4326}}
	if _, err := repo.Create(ctx, Restaurant{ID: restaurantID, Author: ownerID, RestaurantName: "Vegan Garden", Address: "Inside", Location: inside, Contact: []Contact{{Phone: "555"}}, Cuisine: []string{"Mexican"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(ctx, Restaurant{ID: outsideID, Author: ownerID, RestaurantName: "Vegan Far", Address: "Outside", Location: &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{-98.5, 19.4}}, Cuisine: []string{"Mexican"}}); err != nil {
		t.Fatal(err)
	}
	adminRating := 2.5
	updated, err := repo.Update(ctx, restaurantID.Hex(), UpdatePatch{Rating: &adminRating})
	if err != nil || updated.Rating != adminRating {
		t.Fatalf("admin rating update = %+v, err=%v", updated, err)
	}
	reviewRepo := review.NewPostgresRepository(pool)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM review_reports WHERE review_id IN (SELECT id FROM reviews WHERE entity_id = ANY($1))`, []string{restaurantID.Hex(), outsideID.Hex()})
		_, _ = pool.Exec(ctx, `DELETE FROM review_helpful_votes WHERE review_id IN (SELECT id FROM reviews WHERE entity_id = ANY($1) OR legacy_restaurant_id = ANY($1))`, []string{restaurantID.Hex(), outsideID.Hex()})
		_, _ = pool.Exec(ctx, `DELETE FROM reviews WHERE entity_id = ANY($1) OR legacy_restaurant_id = ANY($1)`, []string{restaurantID.Hex(), outsideID.Hex()})
		for _, id := range []objectid.ObjectID{restaurantID, outsideID} {
			_, _ = pool.Exec(ctx, `DELETE FROM restaurants WHERE item_id = $1`, id.Hex())
			_, _ = pool.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id = $1`, id.Hex())
			_, _ = pool.Exec(ctx, `DELETE FROM catalog_items WHERE id = $1`, id.Hex())
		}
		for _, id := range []objectid.ObjectID{ownerID, reviewerID, legacyReviewerID} {
			_ = users.Delete(ctx, id.Hex())
		}
	})
	firstReview, err := reviewRepo.Create(ctx, review.Review{Author: reviewerID, EntityType: "Restaurant", Entity: restaurantID, Rating: 5, Title: "Exact", Content: "Review"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reviewRepo.Create(ctx, review.Review{Author: legacyReviewerID, EntityType: "Restaurant", Entity: restaurantID, Restaurant: &restaurantID, Rating: 3, Title: "Legacy", Content: "Review"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := repo.FindByID(ctx, restaurantID.Hex())
	if err != nil || loaded.Rating != 4 || loaded.NumReviews != 2 || len(loaded.Reviews) != 2 || loaded.Location == nil || loaded.Location.Coordinates != inside.Coordinates || len(loaded.Contact) != 1 {
		t.Fatalf("restaurant with reviews = %+v, err=%v", loaded, err)
	}
	stats, err := reviewRepo.GetStats(ctx, "Restaurant", restaurantID.Hex())
	if err != nil || stats.TotalReviews != 2 || stats.AverageRating != 4 || stats.RatingDistribution["5"] != 1 || stats.RatingDistribution["3"] != 1 {
		t.Fatalf("restaurant review stats = %+v, err=%v", stats, err)
	}
	items, total, err := repo.Search(ctx, SearchQuery{Name: "vegan", Cuisine: "mexican", Page: 1, Limit: 10, Location: inside, RadiusMeters: 1000})
	if err != nil || total != 1 || len(items) != 1 || items[0].ID != restaurantID || items[0].NumReviews != 2 || items[0].Rating != 4 {
		t.Fatalf("restaurant search = %+v, total=%d, err=%v", items, total, err)
	}
	listed, err := repo.List(ctx)
	if err != nil || len(listed) != 2 {
		t.Fatalf("restaurant list = %+v, err=%v", listed, err)
	}
	if _, err := repo.Delete(ctx, restaurantID.Hex()); !errors.Is(err, ErrConflict) {
		t.Fatalf("delete with reviews error = %v, want ErrConflict", err)
	}
	if _, err := reviewRepo.Delete(ctx, firstReview.ID.Hex(), reviewerID.Hex()); err != nil {
		t.Fatal(err)
	}
	legacyReview, err := reviewRepo.ListByEntity(ctx, "Restaurant", restaurantID.Hex(), 1, 10, nil, "-createdAt")
	if err != nil || legacyReview.Pagination.TotalItems != 1 || legacyReview.Data[0].Author != legacyReviewerID {
		t.Fatalf("remaining legacy review = %+v, err=%v", legacyReview, err)
	}
	if _, err := reviewRepo.Delete(ctx, legacyReview.Data[0].ID.Hex(), legacyReviewerID.Hex()); err != nil {
		t.Fatal(err)
	}
	loaded, err = repo.FindByID(ctx, restaurantID.Hex())
	if err != nil || loaded.Rating != 0 || loaded.NumReviews != 0 || len(loaded.Reviews) != 0 {
		t.Fatalf("restaurant after review deletes = %+v, err=%v", loaded, err)
	}
	if _, err := repo.Delete(ctx, restaurantID.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FindByID(ctx, restaurantID.Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted restaurant lookup error = %v", err)
	}
}
