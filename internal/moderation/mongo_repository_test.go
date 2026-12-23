package moderation

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMongoRepositoryEnforcesUniqueReportsAndStoresResolutionHistory(t *testing.T) {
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
	database := client.Database("api_guide_moderation_test_" + bson.NewObjectID().Hex())
	defer database.Drop(context.Background())
	repo := NewMongoRepositoryWithClient(client, database.Name())
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	reviewID, reporterID := bson.NewObjectID(), bson.NewObjectID()
	created, err := repo.Create(ctx, Report{ReviewID: reviewID, ReporterID: reporterID, Reason: "spam"})
	if err != nil || created.Status != "open" {
		t.Fatalf("create report=%+v err=%v", created, err)
	}
	if _, err := repo.Create(ctx, Report{ReviewID: reviewID, ReporterID: reporterID, Reason: "fake"}); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate error=%v, want ErrDuplicate", err)
	}
	if _, err := repo.Create(ctx, Report{ReviewID: reviewID, ReporterID: bson.NewObjectID(), Reason: "fake"}); err != nil {
		t.Fatalf("different reporter should be allowed: %v", err)
	}
	updated, err := repo.Resolve(ctx, created.ID, Resolution{Status: "resolved", AdminID: bson.NewObjectID(), Note: "reviewed"})
	if err != nil || updated.Status != "resolved" || len(updated.History) != 1 || updated.History[0].Note != "reviewed" {
		t.Fatalf("resolved report=%+v err=%v", updated, err)
	}
	items, total, err := repo.List(ctx, "resolved", 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("resolved reports=%d items=%d err=%v", total, len(items), err)
	}
}
