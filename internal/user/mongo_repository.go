package user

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
	collection *mongo.Collection
}

func NewMongoRepositoryWithClient(client *mongo.Client, database string) *MongoRepository {
	return &MongoRepository{collection: client.Database(database).Collection("users")}
}

func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "username", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
	})
	return err
}

func (r *MongoRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	var result User
	err := r.collection.FindOne(ctx, bson.M{"email": strings.ToLower(strings.TrimSpace(email))}).Decode(&result)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	return result, nil
}

func (r *MongoRepository) FindByID(ctx context.Context, id string) (User, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return User{}, ErrNotFound
	}
	var result User
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	return result, nil
}

func (r *MongoRepository) Create(ctx context.Context, item User) (User, error) {
	now := time.Now().UTC()
	if item.ID.IsZero() {
		item.ID = bson.NewObjectID()
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = item.CreatedAt
	}
	_, err := r.collection.InsertOne(ctx, item)
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, e := range writeErr.WriteErrors {
				if e.Code == 11000 {
					return User{}, ErrConflict
				}
			}
		}
		return User{}, err
	}
	return item, nil
}

func (r *MongoRepository) UpdateProfile(ctx context.Context, id string, patch ProfileUpdate) (User, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return User{}, ErrNotFound
	}
	fields := bson.M{"updatedAt": time.Now().UTC()}
	if patch.Username != nil {
		fields["username"] = strings.TrimSpace(*patch.Username)
	}
	if patch.FirstName != nil {
		fields["firstName"] = strings.TrimSpace(*patch.FirstName)
	}
	if patch.LastName != nil {
		fields["lastName"] = strings.TrimSpace(*patch.LastName)
	}
	if len(fields) == 1 {
		return r.FindByID(ctx, id)
	}
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID, "isActive": true, "isDeleted": false}, bson.M{"$set": fields})
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, item := range writeErr.WriteErrors {
				if item.Code == 11000 {
					return User{}, ErrConflict
				}
			}
		}
		return User{}, err
	}
	if result.MatchedCount == 0 {
		current, findErr := r.FindByID(ctx, id)
		if findErr != nil && !errors.Is(findErr, ErrNotFound) {
			return User{}, findErr
		}
		if findErr == nil && (current.IsDeleted || !current.IsActive) {
			return User{}, ErrInactive
		}
		return User{}, ErrNotFound
	}
	return r.FindByID(ctx, id)
}

func (r *MongoRepository) SetPasswordReset(ctx context.Context, email, tokenHash string, expiresAt time.Time) (bool, error) {
	result, err := r.collection.UpdateOne(ctx, bson.M{"email": strings.ToLower(strings.TrimSpace(email)), "isDeleted": bson.M{"$ne": true}}, bson.M{"$set": bson.M{"resetTokenHash": tokenHash, "resetTokenExpiresAt": expiresAt, "updatedAt": time.Now().UTC()}})
	if err != nil {
		return false, err
	}
	return result.MatchedCount > 0, nil
}

func (r *MongoRepository) FindByResetToken(ctx context.Context, tokenHash string) (User, error) {
	var result User
	err := r.collection.FindOne(ctx, bson.M{"resetTokenHash": tokenHash, "resetTokenExpiresAt": bson.M{"$gt": time.Now().UTC()}, "isDeleted": bson.M{"$ne": true}}).Decode(&result)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	return result, nil
}

func (r *MongoRepository) ConsumePasswordReset(ctx context.Context, tokenHash, passwordHash string) (string, bool, error) {
	var result User
	err := r.collection.FindOneAndUpdate(ctx, bson.M{
		"resetTokenHash":      tokenHash,
		"resetTokenExpiresAt": bson.M{"$gt": time.Now().UTC()},
		"isDeleted":           bson.M{"$ne": true},
	}, bson.M{
		"$set":   bson.M{"password": passwordHash, "updatedAt": time.Now().UTC()},
		"$unset": bson.M{"resetTokenHash": "", "resetTokenExpiresAt": ""},
	}, options.FindOneAndUpdate().SetReturnDocument(options.Before)).Decode(&result)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return result.ID.Hex(), true, nil
}

func (r *MongoRepository) UpdatePassword(ctx context.Context, id, passwordHash string) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return ErrNotFound
	}
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": bson.M{"password": passwordHash, "updatedAt": time.Now().UTC()}, "$unset": bson.M{"resetTokenHash": "", "resetTokenExpiresAt": ""}})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MongoRepository) List(ctx context.Context) ([]User, error) {
	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]User, 0)
	for cursor.Next(ctx) {
		var item User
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

func (r *MongoRepository) Delete(ctx context.Context, id string) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return ErrNotFound
	}
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
