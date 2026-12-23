package saved

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMongoSavedRestaurantIsIdempotentAndPerUser(t *testing.T) {
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	database := client.Database("api_guide_saved_test_" + bson.NewObjectID().Hex())
	defer database.Drop(context.Background())
	repo := NewMongoRepositoryWithClient(client, database.Name())
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	owner, other, restaurantID := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	created, err := repo.SaveRestaurant(ctx, owner, restaurantID)
	if err != nil || !created {
		t.Fatalf("first save created=%t err=%v", created, err)
	}
	created, err = repo.SaveRestaurant(ctx, owner, restaurantID)
	if err != nil || created {
		t.Fatalf("repeat save created=%t err=%v", created, err)
	}
	if _, err := repo.SaveRestaurant(ctx, other, restaurantID); err != nil {
		t.Fatal(err)
	}
	ownerItems, err := repo.ListRestaurants(ctx, owner)
	if err != nil || len(ownerItems) != 1 {
		t.Fatalf("owner items=%v err=%v", ownerItems, err)
	}
	otherItems, err := repo.ListRestaurants(ctx, other)
	if err != nil || len(otherItems) != 1 {
		t.Fatalf("other items=%v err=%v", otherItems, err)
	}
	if err := repo.RemoveRestaurant(ctx, owner, restaurantID); err != nil {
		t.Fatal(err)
	}
	ownerItems, err = repo.ListRestaurants(ctx, owner)
	if err != nil || len(ownerItems) != 0 {
		t.Fatalf("owner after remove=%v err=%v", ownerItems, err)
	}
	otherItems, err = repo.ListRestaurants(ctx, other)
	if err != nil || len(otherItems) != 1 {
		t.Fatalf("other after owner remove=%v err=%v", otherItems, err)
	}
}

func TestMongoSavedRecipeIsIdempotentAndPerUser(t *testing.T) {
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	database := client.Database("api_guide_saved_recipe_test_" + bson.NewObjectID().Hex())
	defer database.Drop(context.Background())
	repo := NewMongoRepositoryWithClient(client, database.Name())
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	owner, other, recipeID := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	created, err := repo.SaveRecipe(ctx, owner, recipeID)
	if err != nil || !created {
		t.Fatalf("first save created=%t err=%v", created, err)
	}
	created, err = repo.SaveRecipe(ctx, owner, recipeID)
	if err != nil || created {
		t.Fatalf("repeat save created=%t err=%v", created, err)
	}
	if _, err := repo.SaveRecipe(ctx, other, recipeID); err != nil {
		t.Fatal(err)
	}
	ownerItems, err := repo.ListRecipes(ctx, owner)
	if err != nil || len(ownerItems) != 1 {
		t.Fatalf("owner recipes=%v err=%v", ownerItems, err)
	}
	if err := repo.RemoveRecipe(ctx, owner, recipeID); err != nil {
		t.Fatal(err)
	}
	ownerItems, err = repo.ListRecipes(ctx, owner)
	if err != nil || len(ownerItems) != 0 {
		t.Fatalf("owner after remove=%v err=%v", ownerItems, err)
	}
	otherItems, err := repo.ListRecipes(ctx, other)
	if err != nil || len(otherItems) != 1 {
		t.Fatalf("other recipes=%v err=%v", otherItems, err)
	}
}
