package restaurant

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMongoSearchFiltersAndPaginatesStably(t *testing.T) {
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
	database := client.Database("api_guide_search_test_" + bson.NewObjectID().Hex())
	defer database.Drop(context.Background())
	repo := NewMongoRepositoryWithClient(client, database.Name())
	ids := []bson.ObjectID{bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()}
	base := time.Now().UTC()
	docs := []any{
		Restaurant{ID: ids[0], RestaurantName: "Vegan House", Cuisine: []string{"Mexican"}, CreatedAt: base},
		Restaurant{ID: ids[1], RestaurantName: "Vegan House West", Cuisine: []string{"Mexican"}, CreatedAt: base.Add(-time.Second)},
		Restaurant{ID: ids[2], RestaurantName: "Vegan House Bistro", Cuisine: []string{"Italian"}, CreatedAt: base.Add(-2 * time.Second)},
	}
	if _, err := database.Collection("restaurants").InsertMany(ctx, docs); err != nil {
		t.Fatal(err)
	}
	first, total, err := repo.Search(ctx, SearchQuery{Name: "Vegan", Cuisine: "Mexican", Page: 1, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	second, total2, err := repo.Search(ctx, SearchQuery{Name: "Vegan", Cuisine: "Mexican", Page: 2, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || total2 != 2 || len(first) != 1 || len(second) != 1 || first[0].ID != ids[0] || second[0].ID != ids[1] {
		t.Fatalf("page1=%v page2=%v totals=%d/%d", first, second, total, total2)
	}
}

func TestMongoSearchFiltersByGeographicRadius(t *testing.T) {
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
	database := client.Database("api_guide_geo_search_test_" + bson.NewObjectID().Hex())
	defer database.Drop(context.Background())
	repo := NewMongoRepositoryWithClient(client, database.Name())
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	insideID, outsideID := bson.NewObjectID(), bson.NewObjectID()
	_, err = database.Collection("restaurants").InsertMany(ctx, []any{
		Restaurant{ID: insideID, RestaurantName: "Geo Inside", Location: &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{-99.1, 19.4}}},
		Restaurant{ID: outsideID, RestaurantName: "Geo Outside", Location: &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{-98.0, 19.4}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	items, total, err := repo.Search(ctx, SearchQuery{Name: "Geo", Page: 1, Limit: 10, Location: &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{-99.1, 19.4}}, RadiusMeters: 1000})
	if err != nil || total != 1 || len(items) != 1 || items[0].ID != insideID {
		t.Fatalf("radius results=%v total=%d err=%v", items, total, err)
	}
}

func TestRestaurantListAndSearchUseCurrentReviewAggregates(t *testing.T) {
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
	database := client.Database("api_guide_review_summary_test_" + bson.NewObjectID().Hex())
	defer database.Drop(context.Background())
	repo := NewMongoRepositoryWithClient(client, database.Name())
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	restaurantID := bson.NewObjectID()
	if _, err := database.Collection("restaurants").InsertOne(ctx, Restaurant{ID: restaurantID, RestaurantName: "Summary Cafe", Rating: 1, NumReviews: 99}); err != nil {
		t.Fatal(err)
	}
	reviews := database.Collection("reviews")
	firstReviewID, secondReviewID := bson.NewObjectID(), bson.NewObjectID()
	if _, err := reviews.InsertMany(ctx, []any{
		bson.M{"_id": firstReviewID, "entityType": "Restaurant", "entity": restaurantID, "rating": 2},
		bson.M{"_id": secondReviewID, "entityType": "Restaurant", "entity": restaurantID, "rating": 4},
	}); err != nil {
		t.Fatal(err)
	}
	assertSummary := func(wantRating float64, wantCount int) {
		t.Helper()
		items, err := repo.List(ctx)
		if err != nil || len(items) != 1 || items[0].Rating != wantRating || items[0].NumReviews != wantCount {
			t.Fatalf("list summary=%+v err=%v", items, err)
		}
		searched, total, err := repo.Search(ctx, SearchQuery{Name: "Summary", Page: 1, Limit: 10})
		if err != nil || total != 1 || len(searched) != 1 || searched[0].Rating != wantRating || searched[0].NumReviews != wantCount {
			t.Fatalf("search summary=%+v total=%d err=%v", searched, total, err)
		}
	}
	assertSummary(3, 2)
	if _, err := reviews.UpdateOne(ctx, bson.M{"_id": secondReviewID}, bson.M{"$set": bson.M{"rating": 5}}); err != nil {
		t.Fatal(err)
	}
	assertSummary(3.5, 2)
	if _, err := reviews.DeleteOne(ctx, bson.M{"_id": firstReviewID}); err != nil {
		t.Fatal(err)
	}
	assertSummary(5, 1)
}
