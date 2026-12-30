package review

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"os"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/postgres"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

func TestNormalizeStringsReturnsEmptyArrayForNil(t *testing.T) {
	values := normalizeStrings(nil)
	if values == nil || len(values) != 0 {
		t.Fatalf("normalizeStrings(nil) = %#v", values)
	}
}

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
	ownerID, otherID, businessID := objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID()
	users := user.NewPostgresRepository(pool)
	for _, id := range []objectid.ObjectID{ownerID, otherID} {
		if _, err := users.Create(ctx, user.User{ID: id, Username: id.Hex(), Email: id.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true}); err != nil {
			t.Fatal(err)
		}
	}
	businessRepo := business.NewPostgresRepository(pool)
	if _, err := businessRepo.Create(ctx, business.Business{ID: businessID, Author: ownerID, NamePlace: "Synthetic review target", Address: "Test address", TypeBusiness: "restaurant"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM review_reports WHERE review_id IN (SELECT id FROM reviews WHERE entity_id = $1)`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM review_helpful_votes WHERE review_id IN (SELECT id FROM reviews WHERE entity_id = $1)`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM reviews WHERE entity_id = $1`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM businesses WHERE item_id = $1`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id = $1`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_items WHERE id = $1`, businessID.Hex())
		_ = users.Delete(ctx, ownerID.Hex())
		_ = users.Delete(ctx, otherID.Hex())
	})
	repo := NewPostgresRepository(pool)
	first, err := repo.Create(ctx, Review{Author: ownerID, EntityType: "Business", Entity: businessID, Rating: 5, Title: "  Great  ", Content: "  Synthetic review  ", Tags: []string{"local"}})
	if err != nil {
		t.Fatal(err)
	}
	if first.Title != "Great" || first.Content != "Synthetic review" || first.HelpfulVotes == nil || first.Tags[0] != "local" {
		t.Fatalf("created review = %+v", first)
	}
	if _, err := repo.Create(ctx, Review{Author: ownerID, EntityType: "Business", Entity: businessID, Rating: 4, Title: "duplicate", Content: "same author"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate review error = %v, want ErrConflict", err)
	}
	second, err := repo.Create(ctx, Review{Author: otherID, EntityType: "Business", Entity: businessID, Rating: 3, Title: "Okay", Content: "Second"})
	if err != nil {
		t.Fatal(err)
	}
	stats, err := repo.GetStats(ctx, "Business", businessID.Hex())
	if err != nil || stats.TotalReviews != 2 || stats.AverageRating != 4 || stats.RatingDistribution["5"] != 1 || stats.RatingDistribution["3"] != 1 {
		t.Fatalf("stats = %+v, err=%v", stats, err)
	}
	projected, err := businessRepo.FindByID(ctx, businessID.Hex())
	if err != nil || projected.NumReviews != 2 || projected.Rating != 4 || len(projected.Reviews) != 2 {
		t.Fatalf("business projection = %+v, err=%v", projected, err)
	}
	page, err := repo.ListByEntity(ctx, "Business", businessID.Hex(), 1, 1, nil, "-rating")
	if err != nil || page.Pagination.TotalItems != 2 || len(page.Data) != 1 || page.Data[0].ID != first.ID {
		t.Fatalf("review page = %+v, err=%v", page, err)
	}
	if _, err := repo.AddHelpful(ctx, first.ID.Hex(), otherID.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AddHelpful(ctx, first.ID.Hex(), otherID.Hex()); !errors.Is(err, ErrAlreadyHelpful) {
		t.Fatalf("duplicate vote error = %v", err)
	}
	loaded, err := repo.FindByID(ctx, first.ID.Hex())
	if err != nil || loaded.HelpfulCount != 1 || len(loaded.HelpfulVotes) != 1 || loaded.HelpfulVotes[0] != otherID {
		t.Fatalf("review with vote = %+v, err=%v", loaded, err)
	}
	if _, err := repo.RemoveHelpful(ctx, first.ID.Hex(), otherID.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.RemoveHelpful(ctx, first.ID.Hex(), otherID.Hex()); !errors.Is(err, ErrHelpfulNotFound) {
		t.Fatalf("missing vote error = %v", err)
	}
	newRating := 1
	updated, err := repo.Update(ctx, second.ID.Hex(), otherID.Hex(), UpdatePatch{Rating: &newRating})
	if err != nil || updated.Rating != 1 {
		t.Fatalf("updated review = %+v, err=%v", updated, err)
	}
	projected, err = businessRepo.FindByID(ctx, businessID.Hex())
	if err != nil || projected.Rating != 3 || projected.NumReviews != 2 {
		t.Fatalf("updated projection = %+v, err=%v", projected, err)
	}
	if _, err := repo.Update(ctx, second.ID.Hex(), ownerID.Hex(), UpdatePatch{Rating: &newRating}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-owner update error = %v", err)
	}
	if _, err := repo.Delete(ctx, first.ID.Hex(), ownerID.Hex()); err != nil {
		t.Fatal(err)
	}
	projected, err = businessRepo.FindByID(ctx, businessID.Hex())
	if err != nil || projected.NumReviews != 1 || projected.Rating != 1 || len(projected.Reviews) != 1 {
		t.Fatalf("deleted projection = %+v, err=%v", projected, err)
	}
	top, err := repo.TopRated(ctx, "Business")
	if err != nil || len(top) != 0 {
		t.Fatalf("top rated = %+v, err=%v", top, err)
	}
}

func TestPostgresConcurrentBusinessReviewsKeepAggregate(t *testing.T) {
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
	ownerIDs := []objectid.ObjectID{objectid.NewObjectID(), objectid.NewObjectID()}
	businessID := objectid.NewObjectID()
	users := user.NewPostgresRepository(pool)
	for _, id := range ownerIDs {
		if _, err := users.Create(ctx, user.User{ID: id, Username: id.Hex(), Email: id.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := business.NewPostgresRepository(pool).Create(ctx, business.Business{ID: businessID, Author: ownerIDs[0], NamePlace: "Concurrent synthetic business", Address: "Test address", TypeBusiness: "restaurant"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM review_helpful_votes WHERE review_id IN (SELECT id FROM reviews WHERE entity_id = $1)`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM reviews WHERE entity_id = $1`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM businesses WHERE item_id = $1`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id = $1`, businessID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_items WHERE id = $1`, businessID.Hex())
		for _, id := range ownerIDs {
			_ = users.Delete(ctx, id.Hex())
		}
	})
	results := make(chan error, len(ownerIDs))
	for i, id := range ownerIDs {
		go func(rating int, author objectid.ObjectID) {
			_, err := NewPostgresRepository(pool).Create(ctx, Review{Author: author, Entity: businessID, EntityType: "Business", Rating: rating + 3, Title: "Concurrent", Content: "Synthetic"})
			results <- err
		}(i, id)
	}
	for range ownerIDs {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	stats, err := NewPostgresRepository(pool).GetStats(ctx, "Business", businessID.Hex())
	if err != nil || stats.TotalReviews != 2 || stats.AverageRating != 3.5 {
		t.Fatalf("concurrent stats = %+v, err=%v", stats, err)
	}
	item, err := business.NewPostgresRepository(pool).FindByID(ctx, businessID.Hex())
	if err != nil || item.NumReviews != 2 || item.Rating != 3.5 {
		t.Fatalf("concurrent business projection = %+v, err=%v", item, err)
	}
}

func TestPostgresConcurrentRestaurantReviewsKeepAggregate(t *testing.T) {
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
	ownerID, reviewer1, reviewer2 := objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID()
	restaurantID := objectid.NewObjectID()
	users := user.NewPostgresRepository(pool)
	for _, id := range []objectid.ObjectID{ownerID, reviewer1, reviewer2} {
		if _, err := users.Create(ctx, user.User{ID: id, Username: id.Hex(), Email: id.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := restaurant.NewPostgresRepository(pool).Create(ctx, restaurant.Restaurant{ID: restaurantID, Author: ownerID, RestaurantName: "Concurrent synthetic restaurant", Address: "Test address"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM review_reports WHERE review_id IN (SELECT id FROM reviews WHERE entity_id = $1 OR legacy_restaurant_id = $1)`, restaurantID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM review_helpful_votes WHERE review_id IN (SELECT id FROM reviews WHERE entity_id = $1 OR legacy_restaurant_id = $1)`, restaurantID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM reviews WHERE entity_id = $1 OR legacy_restaurant_id = $1`, restaurantID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM restaurants WHERE item_id = $1`, restaurantID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id = $1`, restaurantID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_items WHERE id = $1`, restaurantID.Hex())
		for _, id := range []objectid.ObjectID{ownerID, reviewer1, reviewer2} {
			_ = users.Delete(ctx, id.Hex())
		}
	})
	results := make(chan error, 2)
	for i, authorID := range []objectid.ObjectID{reviewer1, reviewer2} {
		go func(rating int, author objectid.ObjectID) {
			_, err := NewPostgresRepository(pool).Create(ctx, Review{Author: author, Entity: restaurantID, EntityType: "Restaurant", Rating: rating + 3, Title: "Concurrent", Content: "Synthetic"})
			results <- err
		}(i, authorID)
	}
	for i := 0; i < 2; i++ {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	stats, err := NewPostgresRepository(pool).GetStats(ctx, "Restaurant", restaurantID.Hex())
	if err != nil || stats.TotalReviews != 2 || stats.AverageRating != 3.5 {
		t.Fatalf("concurrent restaurant stats = %+v, err=%v", stats, err)
	}
	item, err := restaurant.NewPostgresRepository(pool).FindByID(ctx, restaurantID.Hex())
	if err != nil || item.NumReviews != 2 || item.Rating != 3.5 {
		t.Fatalf("concurrent restaurant projection = %+v, err=%v", item, err)
	}
}
