package business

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

func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "location", Value: "2dsphere"}}, Options: options.Index().SetName("location_2dsphere")})
	return err
}

func NewMongoRepositoryWithClient(client *mongo.Client, database string) *MongoRepository {
	return &MongoRepository{client: client, collection: client.Database(database).Collection("businesses")}
}

// Deprecated: construct repositories with NewMongoRepositoryWithClient so the process shares one pool.
func NewMongoRepository(ctx context.Context, uri, database string) (*MongoRepository, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	return &MongoRepository{
		client:     client,
		collection: client.Database(database).Collection("businesses"),
	}, nil
}

func (r *MongoRepository) FindByID(ctx context.Context, id string) (Business, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Business{}, err
	}
	var result Business
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Business{}, ErrNotFound
		}
		return Business{}, err
	}
	return result, nil
}

func (r *MongoRepository) Create(ctx context.Context, item Business) (Business, error) {
	if item.ID.IsZero() {
		item.ID = bson.NewObjectID()
	}
	now := time.Now().UTC()
	item.CreatedAt = now
	item.UpdatedAt = now
	if item.Reviews == nil {
		item.Reviews = []bson.ObjectID{}
	}
	if item.Hours == nil {
		item.Hours = []Hours{}
	}
	result, err := r.collection.InsertOne(ctx, item)
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, item := range writeErr.WriteErrors {
				if item.Code == 11000 {
					return Business{}, ErrConflict
				}
			}
		}
		return Business{}, err
	}
	if result.InsertedID != nil {
		return r.FindByID(ctx, item.ID.Hex())
	}
	return item, nil
}

func (r *MongoRepository) Update(ctx context.Context, id string, patch UpdatePatch) (Business, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Business{}, ErrNotFound
	}
	fields := bson.M{"updatedAt": time.Now().UTC()}
	if patch.NamePlace != nil {
		fields["namePlace"] = strings.TrimSpace(*patch.NamePlace)
	}
	if patch.Address != nil {
		fields["address"] = strings.TrimSpace(*patch.Address)
	}
	if patch.Location != nil {
		fields["location"] = *patch.Location
	}
	if patch.Image != nil {
		fields["image"] = strings.TrimSpace(*patch.Image)
	}
	if patch.Contact != nil {
		fields["contact"] = *patch.Contact
	}
	if patch.Budget != nil {
		fields["budget"] = *patch.Budget
	}
	if patch.TypeBusiness != nil {
		fields["typeBusiness"] = strings.TrimSpace(*patch.TypeBusiness)
	}
	if patch.Hours != nil {
		fields["hours"] = *patch.Hours
	}
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": fields})
	if err != nil {
		return Business{}, err
	}
	if result.MatchedCount == 0 {
		return Business{}, ErrNotFound
	}
	return r.FindByID(ctx, id)
}

func (r *MongoRepository) Delete(ctx context.Context, id string) (Business, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Business{}, ErrNotFound
	}
	var existing Business
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&existing); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Business{}, ErrNotFound
		}
		return Business{}, err
	}
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return Business{}, err
	}
	if result.DeletedCount == 0 {
		return Business{}, ErrNotFound
	}
	return existing, nil
}

func (r *MongoRepository) List(ctx context.Context) ([]Business, error) {
	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]Business, 0)
	for cursor.Next(ctx) {
		var item Business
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

func (r *MongoRepository) Ready(ctx context.Context) error { return r.client.Ping(ctx, nil) }

func (r *MongoRepository) Close(ctx context.Context) error { return r.client.Disconnect(ctx) }
