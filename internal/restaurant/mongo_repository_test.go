package restaurant

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestNewMongoRepositoryWithClientUsesCallerClient(t *testing.T) {
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://127.0.0.1:27017").SetServerSelectionTimeout(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = client.Disconnect(context.Background())
	}()

	repository := NewMongoRepositoryWithClient(client, "test-db")
	if repository.client != client {
		t.Fatal("repository must retain the caller-owned MongoDB client")
	}
	if repository.collection.Name() != "restaurants" {
		t.Fatalf("unexpected collection: %s", repository.collection.Name())
	}
}
