package saved

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoRepository struct {
	collection *mongo.Collection
	recipes    *mongo.Collection
}

func NewMongoRepositoryWithClient(client *mongo.Client, database string) *MongoRepository {
	return &MongoRepository{collection: client.Database(database).Collection("savedRestaurants"), recipes: client.Database(database).Collection("savedRecipes")}
}

func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	if _, err := r.collection.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "restaurantId", Value: 1}}, Options: options.Index().SetUnique(true)}); err != nil {
		return err
	}
	_, err := r.recipes.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "recipeId", Value: 1}}, Options: options.Index().SetUnique(true)})
	return err
}

func (r *MongoRepository) SaveRecipe(ctx context.Context, userID, recipeID bson.ObjectID) (bool, error) {
	result, err := r.recipes.UpdateOne(ctx, bson.M{"userId": userID, "recipeId": recipeID}, bson.M{"$setOnInsert": bson.M{"userId": userID, "recipeId": recipeID, "createdAt": time.Now().UTC()}}, options.UpdateOne().SetUpsert(true))
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, failure := range writeErr.WriteErrors {
				if failure.Code == 11000 {
					return false, nil
				}
			}
		}
		return false, err
	}
	return result.UpsertedCount == 1, nil
}

func (r *MongoRepository) ListRecipes(ctx context.Context, userID bson.ObjectID) ([]Recipe, error) {
	cursor, err := r.recipes.Find(ctx, bson.M{"userId": userID}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "recipeId", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]Recipe, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MongoRepository) RemoveRecipe(ctx context.Context, userID, recipeID bson.ObjectID) error {
	_, err := r.recipes.DeleteOne(ctx, bson.M{"userId": userID, "recipeId": recipeID})
	return err
}

func (r *MongoRepository) SaveRestaurant(ctx context.Context, userID, restaurantID bson.ObjectID) (bool, error) {
	result, err := r.collection.UpdateOne(ctx,
		bson.M{"userId": userID, "restaurantId": restaurantID},
		bson.M{"$setOnInsert": bson.M{"userId": userID, "restaurantId": restaurantID, "createdAt": time.Now().UTC()}},
		options.UpdateOne().SetUpsert(true),
	)
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, item := range writeErr.WriteErrors {
				if item.Code == 11000 {
					return false, nil
				}
			}
		}
		return false, err
	}
	return result.UpsertedCount == 1, nil
}

func (r *MongoRepository) ListRestaurants(ctx context.Context, userID bson.ObjectID) ([]Restaurant, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"userId": userID}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "restaurantId", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]Restaurant, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MongoRepository) RemoveRestaurant(ctx context.Context, userID, restaurantID bson.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"userId": userID, "restaurantId": restaurantID})
	return err
}
