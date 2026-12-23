package moderation

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoRepository struct{ collection *mongo.Collection }

func NewMongoRepositoryWithClient(client *mongo.Client, database string) *MongoRepository {
	return &MongoRepository{collection: client.Database(database).Collection("reviewReports")}
}

func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "reviewId", Value: 1}, {Key: "reporterId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "createdAt", Value: -1}}},
	})
	return err
}

func (r *MongoRepository) Create(ctx context.Context, item Report) (Report, error) {
	if item.ID.IsZero() {
		item.ID = bson.NewObjectID()
	}
	now := time.Now().UTC()
	item.Status, item.CreatedAt, item.UpdatedAt = "open", now, now
	item.History = []Resolution{}
	if _, err := r.collection.InsertOne(ctx, item); err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, failure := range writeErr.WriteErrors {
				if failure.Code == 11000 {
					return Report{}, ErrDuplicate
				}
			}
		}
		return Report{}, err
	}
	return item, nil
}

func (r *MongoRepository) List(ctx context.Context, status string, page, limit int) ([]Report, int, error) {
	filter := bson.M{"status": status}
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	cursor, err := r.collection.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}}).SetSkip(int64((page-1)*limit)).SetLimit(int64(limit)))
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	items := make([]Report, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, 0, err
	}
	return items, int(total), nil
}

func (r *MongoRepository) Resolve(ctx context.Context, id bson.ObjectID, resolution Resolution) (Report, error) {
	resolution.At = time.Now().UTC()
	var item Report
	err := r.collection.FindOneAndUpdate(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"status": resolution.Status, "updatedAt": resolution.At}, "$push": bson.M{"history": resolution}}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&item)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Report{}, ErrNotFound
	}
	return item, err
}
