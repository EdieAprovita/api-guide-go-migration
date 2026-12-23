package professionalprofile

import (
	"context"
	"errors"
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
	return &MongoRepository{client: client, collection: client.Database(database).Collection("professionalprofiles")}
}

// Deprecated: construct repositories with NewMongoRepositoryWithClient so the process shares one pool.
func NewMongoRepository(ctx context.Context, uri, database string) (*MongoRepository, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	return &MongoRepository{client: client, collection: client.Database(database).Collection("professionalprofiles")}, nil
}

func (r *MongoRepository) FindByID(ctx context.Context, id string) (ProfessionalProfile, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return ProfessionalProfile{}, err
	}
	var result ProfessionalProfile
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return ProfessionalProfile{}, ErrNotFound
		}
		return ProfessionalProfile{}, err
	}
	return result, nil
}

func (r *MongoRepository) List(ctx context.Context) ([]ProfessionalProfile, error) {
	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]ProfessionalProfile, 0)
	for cursor.Next(ctx) {
		var item ProfessionalProfile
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

func (r *MongoRepository) Create(ctx context.Context, item ProfessionalProfile) (ProfessionalProfile, error) {
	if item.ID.IsZero() {
		item.ID = bson.NewObjectID()
	}
	now := time.Now().UTC()
	item.CreatedAt, item.UpdatedAt = now, now
	if item.Date.IsZero() {
		item.Date = now
	}
	if item.Contact == nil {
		item.Contact = []Contact{}
	}
	if item.Skills == nil {
		item.Skills = []Skill{}
	}
	if item.Experience == nil {
		item.Experience = []Experience{}
	}
	if item.Education == nil {
		item.Education = []Education{}
	}
	if item.Social == nil {
		item.Social = []Social{}
	}
	if item.Reviews == nil {
		item.Reviews = []bson.ObjectID{}
	}
	result, err := r.collection.InsertOne(ctx, item)
	if err != nil {
		return ProfessionalProfile{}, err
	}
	if result.InsertedID != nil {
		return r.FindByID(ctx, item.ID.Hex())
	}
	return item, nil
}

func (r *MongoRepository) Update(ctx context.Context, id, ownerID string, patch UpdatePatch) (ProfessionalProfile, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return ProfessionalProfile{}, ErrNotFound
	}
	ownerObjectID, err := bson.ObjectIDFromHex(ownerID)
	if err != nil {
		return ProfessionalProfile{}, ErrNotFound
	}
	fields := bson.M{"updatedAt": time.Now().UTC()}
	if patch.Contact != nil {
		fields["contact"] = *patch.Contact
	}
	if patch.Skills != nil {
		fields["skills"] = *patch.Skills
	}
	if patch.Experience != nil {
		fields["experience"] = *patch.Experience
	}
	if patch.Education != nil {
		fields["education"] = *patch.Education
	}
	if patch.Social != nil {
		fields["social"] = *patch.Social
	}
	if patch.Date != nil {
		fields["date"] = *patch.Date
	}
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID, "user": ownerObjectID}, bson.M{"$set": fields})
	if err != nil {
		return ProfessionalProfile{}, err
	}
	if result.MatchedCount == 0 {
		return ProfessionalProfile{}, ErrNotFound
	}
	return r.FindByID(ctx, id)
}

func (r *MongoRepository) Delete(ctx context.Context, id string) (ProfessionalProfile, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return ProfessionalProfile{}, ErrNotFound
	}
	var existing ProfessionalProfile
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&existing); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return ProfessionalProfile{}, ErrNotFound
		}
		return ProfessionalProfile{}, err
	}
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return ProfessionalProfile{}, err
	}
	if result.DeletedCount == 0 {
		return ProfessionalProfile{}, ErrNotFound
	}
	return existing, nil
}

func (r *MongoRepository) Ready(ctx context.Context) error { return r.client.Ping(ctx, nil) }

func (r *MongoRepository) Close(ctx context.Context) error { return r.client.Disconnect(ctx) }
