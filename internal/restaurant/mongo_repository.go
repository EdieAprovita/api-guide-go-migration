package restaurant

import (
	"context"
	"errors"
	"regexp"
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
	return &MongoRepository{client: client, collection: client.Database(database).Collection("restaurants")}
}

// Deprecated: construct repositories with NewMongoRepositoryWithClient so the process shares one pool.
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

func (r *MongoRepository) List(ctx context.Context) ([]Restaurant, error) {
	pipeline := mongo.Pipeline{{{Key: "$sort", Value: bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}}}}}
	pipeline = append(pipeline, restaurantReviewStatsStages()...)
	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	items := make([]Restaurant, 0)
	for cursor.Next(ctx) {
		var item Restaurant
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

func (r *MongoRepository) Search(ctx context.Context, query SearchQuery) ([]Restaurant, int, error) {
	filter := bson.D{}
	if query.Name != "" {
		filter = append(filter, bson.E{Key: "restaurantName", Value: bson.Regex{Pattern: regexp.QuoteMeta(strings.TrimSpace(query.Name)), Options: "i"}})
	}
	if query.Cuisine != "" {
		filter = append(filter, bson.E{Key: "cuisine", Value: bson.Regex{Pattern: "^" + regexp.QuoteMeta(strings.TrimSpace(query.Cuisine)) + "$", Options: "i"}})
	}
	if query.Location != nil && query.RadiusMeters > 0 {
		filter = append(filter, bson.E{Key: "location", Value: bson.M{"$geoWithin": bson.M{"$centerSphere": bson.A{bson.A{query.Location.Coordinates[0], query.Location.Coordinates[1]}, query.RadiusMeters / 6371008.8}}}})
	}
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$sort", Value: bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}}}},
		{{Key: "$skip", Value: int64((query.Page - 1) * query.Limit)}},
		{{Key: "$limit", Value: int64(query.Limit)}},
	}
	pipeline = append(pipeline, restaurantReviewStatsStages()...)
	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	items := make([]Restaurant, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, 0, err
	}
	return items, int(total), nil
}

func restaurantReviewStatsStages() mongo.Pipeline {
	lookupEntity := bson.D{{Key: "$lookup", Value: bson.D{
		{Key: "from", Value: "reviews"},
		{Key: "localField", Value: "_id"},
		{Key: "foreignField", Value: "entity"},
		{Key: "as", Value: "_entityReviews"},
	}}}
	filterEntity := bson.D{{Key: "$set", Value: bson.D{{Key: "_entityReviews", Value: bson.D{{Key: "$filter", Value: bson.D{
		{Key: "input", Value: "$_entityReviews"},
		{Key: "as", Value: "review"},
		{Key: "cond", Value: bson.D{{Key: "$eq", Value: bson.A{"$$review.entityType", "Restaurant"}}}},
	}}}}}}}
	lookupLegacy := bson.D{{Key: "$lookup", Value: bson.D{
		{Key: "from", Value: "reviews"},
		{Key: "localField", Value: "_id"},
		{Key: "foreignField", Value: "restaurant"},
		{Key: "as", Value: "_legacyReviews"},
	}}}
	combine := bson.D{{Key: "$set", Value: bson.D{{Key: "_allReviews", Value: bson.D{{Key: "$setUnion", Value: bson.A{"$_entityReviews", "$_legacyReviews"}}}}}}}
	ratingValues := bson.D{{Key: "$map", Value: bson.D{
		{Key: "input", Value: "$_allReviews"},
		{Key: "as", Value: "review"},
		{Key: "in", Value: "$$review.rating"},
	}}}
	setStats := bson.D{{Key: "$set", Value: bson.D{
		{Key: "rating", Value: bson.D{{Key: "$ifNull", Value: bson.A{bson.D{{Key: "$avg", Value: ratingValues}}, 0}}}},
		{Key: "numReviews", Value: bson.D{{Key: "$size", Value: "$_allReviews"}}},
	}}}
	unset := bson.D{{Key: "$unset", Value: bson.A{"_entityReviews", "_legacyReviews", "_allReviews"}}}
	return mongo.Pipeline{lookupEntity, filterEntity, lookupLegacy, combine, setStats, unset}
}

func (r *MongoRepository) Create(ctx context.Context, item Restaurant) (Restaurant, error) {
	now := time.Now().UTC()
	if item.ID.IsZero() {
		item.ID = bson.NewObjectID()
	}
	item.CreatedAt = now
	item.UpdatedAt = now
	if item.Rating < 0 {
		item.Rating = 0
	}
	if item.Reviews == nil {
		item.Reviews = []bson.ObjectID{}
	}
	_, err := r.collection.InsertOne(ctx, item)
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, item := range writeErr.WriteErrors {
				if item.Code == 11000 {
					return Restaurant{}, ErrConflict
				}
			}
		}
		return Restaurant{}, err
	}
	return item, nil
}

func (r *MongoRepository) Update(ctx context.Context, id string, patch UpdatePatch) (Restaurant, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Restaurant{}, ErrNotFound
	}
	fields := bson.M{"updatedAt": time.Now().UTC()}
	if patch.RestaurantName != nil {
		fields["restaurantName"] = strings.TrimSpace(*patch.RestaurantName)
	}
	if patch.Address != nil {
		fields["address"] = strings.TrimSpace(*patch.Address)
	}
	if patch.Location != nil {
		fields["location"] = *patch.Location
	}
	if patch.Contact != nil {
		fields["contact"] = *patch.Contact
	}
	if patch.Cuisine != nil {
		fields["cuisine"] = trimCuisine(*patch.Cuisine)
	}
	if patch.Budget != nil {
		fields["budget"] = *patch.Budget
	}
	if patch.Rating != nil {
		fields["rating"] = *patch.Rating
	}
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": fields})
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, item := range writeErr.WriteErrors {
				if item.Code == 11000 {
					return Restaurant{}, ErrConflict
				}
			}
		}
		return Restaurant{}, err
	}
	if result.MatchedCount == 0 {
		return Restaurant{}, ErrNotFound
	}
	return r.FindByID(ctx, id)
}

func (r *MongoRepository) Delete(ctx context.Context, id string) (Restaurant, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Restaurant{}, ErrNotFound
	}
	var existing Restaurant
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&existing); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Restaurant{}, ErrNotFound
		}
		return Restaurant{}, err
	}
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return Restaurant{}, err
	}
	if result.DeletedCount == 0 {
		return Restaurant{}, ErrNotFound
	}
	return existing, nil
}

func trimCuisine(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, strings.TrimSpace(value))
	}
	return result
}

func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "restaurantName", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "location", Value: "2dsphere"}}, Options: options.Index().SetName("location_2dsphere")},
		{Keys: bson.D{{Key: "location", Value: "2dsphere"}, {Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}}, Options: options.Index().SetName("location_2dsphere_createdAt_-1__id_-1")},
		{Keys: bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}}, Options: options.Index().SetName("createdAt_-1__id_-1")},
	})
	return err
}

func (r *MongoRepository) Ready(ctx context.Context) error {
	return r.client.Ping(ctx, nil)
}

func (r *MongoRepository) Close(ctx context.Context) error {
	return r.client.Disconnect(ctx)
}
