package main

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/doctor"
	"github.com/eacm/api-guide-go-migration/internal/market"
	"github.com/eacm/api-guide-go-migration/internal/mongodb"
	"github.com/eacm/api-guide-go-migration/internal/profession"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestGeospatialIndexesAreCreatedAcrossCatalogs(t *testing.T) {
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client, err := mongodb.NewClient(uri, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	database := "api_guide_geo_indexes_" + bson.NewObjectID().Hex()
	defer client.Database(database).Drop(context.Background())
	repositories := []struct {
		collection string
		repo       interface{ EnsureIndexes(context.Context) error }
	}{
		{"restaurants", restaurant.NewMongoRepositoryWithClient(client, database)},
		{"businesses", business.NewMongoRepositoryWithClient(client, database)},
		{"doctors", doctor.NewMongoRepositoryWithClient(client, database)},
		{"markets", market.NewMongoRepositoryWithClient(client, database)},
		{"professions", profession.NewMongoRepositoryWithClient(client, database)},
		{"sanctuaries", sanctuary.NewMongoRepositoryWithClient(client, database)},
	}
	for _, item := range repositories {
		if err := item.repo.EnsureIndexes(ctx); err != nil {
			t.Fatalf("%s EnsureIndexes: %v", item.collection, err)
		}
		cursor, err := client.Database(database).Collection(item.collection).Indexes().List(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var indexes []bson.M
		if err := cursor.All(ctx, &indexes); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, index := range indexes {
			if index["name"] == "location_2dsphere" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s missing location_2dsphere index", item.collection)
		}
	}
}
