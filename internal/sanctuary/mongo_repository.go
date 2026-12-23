package sanctuary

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
	return &MongoRepository{client: client, collection: client.Database(database).Collection("sanctuaries")}
}

// Deprecated: construct repositories with NewMongoRepositoryWithClient so the process shares one pool.
func NewMongoRepository(ctx context.Context, uri, database string) (*MongoRepository, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	return &MongoRepository{client: client, collection: client.Database(database).Collection("sanctuaries")}, nil
}

func (r *MongoRepository) FindByID(ctx context.Context, id string) (Sanctuary, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Sanctuary{}, err
	}
	var result Sanctuary
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Sanctuary{}, ErrNotFound
		}
		return Sanctuary{}, err
	}
	return result, nil
}

func (r *MongoRepository) List(ctx context.Context) ([]Sanctuary, error) {
	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]Sanctuary, 0)
	for cursor.Next(ctx) {
		var item Sanctuary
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

func (r *MongoRepository) Create(ctx context.Context, item Sanctuary) (Sanctuary, error) {
	if item.ID.IsZero() {
		item.ID = bson.NewObjectID()
	}
	now := time.Now().UTC()
	item.CreatedAt, item.UpdatedAt = now, now
	if item.Reviews == nil {
		item.Reviews = []bson.ObjectID{}
	}
	if item.Animals == nil {
		item.Animals = []Animal{}
	}
	if item.Caretakers == nil {
		item.Caretakers = []string{}
	}
	result, err := r.collection.InsertOne(ctx, item)
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, item := range writeErr.WriteErrors {
				if item.Code == 11000 {
					return Sanctuary{}, ErrConflict
				}
			}
		}
		return Sanctuary{}, err
	}
	if result.InsertedID != nil {
		return r.FindByID(ctx, item.ID.Hex())
	}
	return item, nil
}

func (r *MongoRepository) Update(ctx context.Context, id string, patch UpdatePatch) (Sanctuary, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Sanctuary{}, ErrNotFound
	}
	fields := bson.M{"updatedAt": time.Now().UTC()}
	if patch.SanctuaryName != nil {
		fields["sanctuaryName"] = strings.TrimSpace(*patch.SanctuaryName)
	}
	if patch.Address != nil {
		fields["address"] = strings.TrimSpace(*patch.Address)
	}
	if patch.Location != nil {
		fields["location"] = patch.Location
	}
	if patch.Image != nil {
		fields["image"] = strings.TrimSpace(*patch.Image)
	}
	if patch.TypeofSanctuary != nil {
		fields["typeofSanctuary"] = strings.TrimSpace(*patch.TypeofSanctuary)
	}
	if patch.Animals != nil {
		fields["animals"] = *patch.Animals
	}
	if patch.Capacity != nil {
		fields["capacity"] = *patch.Capacity
	}
	if patch.Caretakers != nil {
		fields["caretakers"] = *patch.Caretakers
	}
	if patch.Contact != nil {
		fields["contact"] = *patch.Contact
	}
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": fields})
	if err != nil {
		return Sanctuary{}, err
	}
	if result.MatchedCount == 0 {
		return Sanctuary{}, ErrNotFound
	}
	return r.FindByID(ctx, id)
}

func (r *MongoRepository) Delete(ctx context.Context, id string) (Sanctuary, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Sanctuary{}, ErrNotFound
	}
	var existing Sanctuary
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&existing); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Sanctuary{}, ErrNotFound
		}
		return Sanctuary{}, err
	}
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return Sanctuary{}, err
	}
	if result.DeletedCount == 0 {
		return Sanctuary{}, ErrNotFound
	}
	return existing, nil
}

func (r *MongoRepository) Ready(ctx context.Context) error { return r.client.Ping(ctx, nil) }

func (r *MongoRepository) Close(ctx context.Context) error { return r.client.Disconnect(ctx) }
