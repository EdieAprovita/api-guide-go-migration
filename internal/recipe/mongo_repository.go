package recipe

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoRepository struct {
	client     *mongo.Client
	collection *mongo.Collection
}

func NewMongoRepositoryWithClient(client *mongo.Client, database string) *MongoRepository {
	return &MongoRepository{client: client, collection: client.Database(database).Collection("recipes")}
}

// Deprecated: construct repositories with NewMongoRepositoryWithClient so the process shares one pool.
func NewMongoRepository(ctx context.Context, uri, database string) (*MongoRepository, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	return &MongoRepository{
		client:     client,
		collection: client.Database(database).Collection("recipes"),
	}, nil
}

func (r *MongoRepository) FindByID(ctx context.Context, id string) (Recipe, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Recipe{}, err
	}
	var result Recipe
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Recipe{}, ErrNotFound
		}
		return Recipe{}, err
	}
	return result, nil
}

func (r *MongoRepository) List(ctx context.Context) ([]Recipe, error) {
	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]Recipe, 0)
	for cursor.Next(ctx) {
		var item Recipe
		if err := cursor.Decode(&item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MongoRepository) Create(ctx context.Context, item Recipe) (Recipe, error) {
	if item.ID.IsZero() {
		item.ID = bson.NewObjectID()
	}
	now := time.Now().UTC()
	item.CreatedAt, item.UpdatedAt = now, now
	if item.Reviews == nil {
		item.Reviews = []bson.ObjectID{}
	}
	result, err := r.collection.InsertOne(ctx, item)
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, item := range writeErr.WriteErrors {
				if item.Code == 11000 {
					return Recipe{}, ErrConflict
				}
			}
		}
		return Recipe{}, err
	}
	if result.InsertedID != nil {
		return r.FindByID(ctx, item.ID.Hex())
	}
	return item, nil
}

func (r *MongoRepository) Update(ctx context.Context, id string, patch UpdatePatch) (Recipe, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Recipe{}, ErrNotFound
	}
	fields := bson.M{"updatedAt": time.Now().UTC()}
	if patch.Title != nil {
		fields["title"] = strings.TrimSpace(*patch.Title)
	}
	if patch.Description != nil {
		fields["description"] = strings.TrimSpace(*patch.Description)
	}
	if patch.Instructions != nil {
		fields["instructions"] = strings.TrimSpace(*patch.Instructions)
	}
	if patch.Ingredients != nil {
		fields["ingredients"] = trimStrings(*patch.Ingredients)
	}
	if patch.TypeDish != nil {
		fields["typeDish"] = strings.TrimSpace(*patch.TypeDish)
	}
	if patch.Image != nil {
		fields["image"] = strings.TrimSpace(*patch.Image)
	}
	if patch.CookingTime != nil {
		fields["cookingTime"] = *patch.CookingTime
	}
	if patch.Difficulty != nil {
		fields["difficulty"] = strings.TrimSpace(*patch.Difficulty)
	}
	if patch.Budget != nil {
		fields["budget"] = strings.TrimSpace(*patch.Budget)
	}
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": fields})
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, item := range writeErr.WriteErrors {
				if item.Code == 11000 {
					return Recipe{}, ErrConflict
				}
			}
		}
		return Recipe{}, err
	}
	if result.MatchedCount == 0 {
		return Recipe{}, ErrNotFound
	}
	return r.FindByID(ctx, id)
}

func (r *MongoRepository) Delete(ctx context.Context, id string) (Recipe, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Recipe{}, ErrNotFound
	}
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return Recipe{}, err
	}
	if result.DeletedCount == 0 {
		return Recipe{}, ErrNotFound
	}
	return Recipe{ID: objectID}, nil
}

func trimStrings(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}

func (r *MongoRepository) Ready(ctx context.Context) error { return r.client.Ping(ctx, nil) }

func (r *MongoRepository) Close(ctx context.Context) error { return r.client.Disconnect(ctx) }
