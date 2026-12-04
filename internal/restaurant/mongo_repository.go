package restaurant

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoRepository struct {
	client     *mongo.Client
	collection *mongo.Collection
}

func NewMongoRepository(ctx context.Context, uri, database string) (*MongoRepository, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	return &MongoRepository{
		client:     client,
		collection: client.Database(database).Collection("restaurants"),
	}, nil
}

func (r *MongoRepository) FindByID(ctx context.Context, id string) (Restaurant, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Restaurant{}, err
	}
	var result Restaurant
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Restaurant{}, ErrNotFound
		}
		return Restaurant{}, err
	}
	return result, nil
}

func (r *MongoRepository) Ready(ctx context.Context) error {
	return r.client.Ping(ctx, nil)
}

func (r *MongoRepository) Close(ctx context.Context) error {
	return r.client.Disconnect(ctx)
}
