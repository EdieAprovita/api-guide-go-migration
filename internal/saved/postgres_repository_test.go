package saved

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"os"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/postgres"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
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

	ownerID := objectid.NewObjectID()
	restaurantIDs := []objectid.ObjectID{objectid.NewObjectID(), objectid.NewObjectID()}
	recipeIDs := []objectid.ObjectID{objectid.NewObjectID(), objectid.NewObjectID()}
	users := user.NewPostgresRepository(pool)
	restaurants := restaurant.NewPostgresRepository(pool)
	recipes := recipe.NewPostgresRepository(pool)
	repo := NewPostgresRepository(pool)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM saved_items WHERE user_id=$1`, ownerID.Hex())
		for _, id := range restaurantIDs {
			_, _ = restaurants.Delete(context.Background(), id.Hex())
		}
		for _, id := range recipeIDs {
			_, _ = recipes.Delete(context.Background(), id.Hex())
		}
		_ = users.Delete(context.Background(), ownerID.Hex())
	})
	if _, err := users.Create(ctx, user.User{ID: ownerID, Username: ownerID.Hex(), Email: ownerID.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true}); err != nil {
		t.Fatal(err)
	}
	for i, id := range restaurantIDs {
		if _, err := restaurants.Create(ctx, restaurant.Restaurant{ID: id, Author: ownerID, RestaurantName: "Saved restaurant " + id.Hex(), Address: "Centro"}); err != nil {
			t.Fatal(err)
		}
		if _, err := recipes.Create(ctx, recipe.Recipe{ID: recipeIDs[i], Author: ownerID, Title: "Saved recipe " + recipeIDs[i].Hex(), Description: "Test", Instructions: "Mix", CookingTime: 10}); err != nil {
			t.Fatal(err)
		}
	}

	created, err := repo.SaveRestaurant(ctx, ownerID, restaurantIDs[0])
	if err != nil || !created {
		t.Fatalf("first restaurant save = %v, err=%v", created, err)
	}
	created, err = repo.SaveRestaurant(ctx, ownerID, restaurantIDs[0])
	if err != nil || created {
		t.Fatalf("duplicate restaurant save = %v, err=%v", created, err)
	}
	created, err = repo.SaveRestaurant(ctx, ownerID, restaurantIDs[1])
	if err != nil || !created {
		t.Fatalf("second restaurant save = %v, err=%v", created, err)
	}
	created, err = repo.SaveRecipe(ctx, ownerID, recipeIDs[0])
	if err != nil || !created {
		t.Fatalf("first recipe save = %v, err=%v", created, err)
	}
	created, err = repo.SaveRecipe(ctx, ownerID, recipeIDs[1])
	if err != nil || !created {
		t.Fatalf("second recipe save = %v, err=%v", created, err)
	}
	if _, err := repo.SaveRecipe(ctx, ownerID, restaurantIDs[0]); err == nil {
		t.Fatal("saving a restaurant as a recipe should violate the catalog kind foreign key")
	}

	// Set distinct timestamps so the newest-first contract is deterministic.
	if _, err := pool.Exec(ctx, `UPDATE saved_items SET created_at=CASE item_id WHEN $1 THEN $3::timestamptz ELSE $2::timestamptz END WHERE user_id=$4`, restaurantIDs[0].Hex(), time.Now().Add(-time.Hour), time.Now(), ownerID.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE saved_items SET created_at=CASE item_id WHEN $1 THEN $3::timestamptz ELSE $2::timestamptz END WHERE user_id=$4 AND item_kind='Recipe'`, recipeIDs[1].Hex(), time.Now().Add(-time.Hour), time.Now(), ownerID.Hex()); err != nil {
		t.Fatal(err)
	}
	restaurantItems, err := repo.ListRestaurants(ctx, ownerID)
	if err != nil || len(restaurantItems) != 2 || restaurantItems[0].RestaurantID != restaurantIDs[0] || restaurantItems[0].UserID != ownerID {
		t.Fatalf("listed restaurants = %+v, err=%v", restaurantItems, err)
	}
	recipeItems, err := repo.ListRecipes(ctx, ownerID)
	if err != nil || len(recipeItems) != 2 || recipeItems[0].RecipeID != recipeIDs[1] || recipeItems[0].UserID != ownerID {
		t.Fatalf("listed recipes = %+v, err=%v", recipeItems, err)
	}
	if err := repo.RemoveRestaurant(ctx, ownerID, restaurantIDs[0]); err != nil {
		t.Fatal(err)
	}
	if err := repo.RemoveRestaurant(ctx, ownerID, restaurantIDs[0]); err != nil {
		t.Fatalf("repeated restaurant remove = %v", err)
	}
	if err := repo.RemoveRecipe(ctx, ownerID, recipeIDs[1]); err != nil {
		t.Fatal(err)
	}
	restaurantItems, err = repo.ListRestaurants(ctx, ownerID)
	if err != nil || len(restaurantItems) != 1 || restaurantItems[0].RestaurantID != restaurantIDs[1] {
		t.Fatalf("restaurants after remove = %+v, err=%v", restaurantItems, err)
	}
	recipeItems, err = repo.ListRecipes(ctx, ownerID)
	if err != nil || len(recipeItems) != 1 || recipeItems[0].RecipeID != recipeIDs[0] {
		t.Fatalf("recipes after remove = %+v, err=%v", recipeItems, err)
	}
}
