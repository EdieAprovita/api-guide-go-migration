package review

import (
	"context"
	"errors"
	"fmt"
	"math"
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
	return &MongoRepository{client: client, collection: client.Database(database).Collection("reviews")}
}

func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{{
		Keys: bson.D{{Key: "author", Value: 1}, {Key: "entityType", Value: 1}, {Key: "entity", Value: 1}},
		Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.D{
			{Key: "author", Value: bson.D{{Key: "$exists", Value: true}}},
			{Key: "entityType", Value: bson.D{{Key: "$exists", Value: true}}},
			{Key: "entity", Value: bson.D{{Key: "$exists", Value: true}}},
		}),
	}, {
		Keys: bson.D{{Key: "entity", Value: 1}, {Key: "entityType", Value: 1}},
	}, {
		Keys: bson.D{{Key: "restaurant", Value: 1}},
	}, {
		Keys:    bson.D{{Key: "entity", Value: 1}, {Key: "entityType", Value: 1}, {Key: "createdAt", Value: -1}},
		Options: options.Index().SetName("entity_1_entityType_1_createdAt_-1"),
	}})
	return err
}

// Deprecated: construct repositories with NewMongoRepositoryWithClient so the process shares one pool.
func NewMongoRepository(ctx context.Context, uri, database string) (*MongoRepository, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	return &MongoRepository{client: client, collection: client.Database(database).Collection("reviews")}, nil
}

func (r *MongoRepository) FindByID(ctx context.Context, id string) (Review, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Review{}, err
	}
	var result Review
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Review{}, ErrNotFound
		}
		return Review{}, err
	}
	normalizeReview(&result)
	return result, nil
}

func (r *MongoRepository) TopRated(ctx context.Context, entityType string) ([]Review, error) {
	entityType = strings.TrimSpace(entityType)
	if entityType == "" {
		return nil, fmt.Errorf("entity type is required")
	}

	findOptions := options.Find().
		SetSort(bson.D{{Key: "rating", Value: -1}, {Key: "helpfulCount", Value: -1}, {Key: "createdAt", Value: -1}}).
		SetLimit(10)
	cursor, err := r.collection.Find(ctx, bson.M{
		"entityType": entityType,
		"rating":     bson.M{"$gte": 4},
	}, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	items := make([]Review, 0)
	for cursor.Next(ctx) {
		var item Review
		if err := cursor.Decode(&item); err != nil {
			return nil, err
		}
		normalizeReview(&item)
		items = append(items, item)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MongoRepository) Create(ctx context.Context, item Review) (Review, error) {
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
	normalizeReview(&item)
	if item.HelpfulCount < 0 {
		item.HelpfulCount = 0
	}
	_, err := r.collection.InsertOne(ctx, item)
	if err != nil {
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, item := range writeErr.WriteErrors {
				if item.Code == 11000 {
					return Review{}, ErrConflict
				}
			}
		}
		return Review{}, err
	}
	return item, nil
}

func (r *MongoRepository) Update(ctx context.Context, id, userID string, patch UpdatePatch) (Review, error) {
	reviewID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Review{}, ErrNotFound
	}
	authorID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return Review{}, ErrForbidden
	}
	fields := bson.M{"updatedAt": time.Now().UTC()}
	if patch.Rating != nil {
		fields["rating"] = *patch.Rating
	}
	if patch.Title != nil {
		fields["title"] = strings.TrimSpace(*patch.Title)
	}
	if patch.Content != nil {
		fields["content"] = strings.TrimSpace(*patch.Content)
	}
	if patch.VisitDateSet {
		fields["visitDate"] = patch.VisitDate
	}
	if patch.RecommendedDishes != nil {
		fields["recommendedDishes"] = normalizeStrings(*patch.RecommendedDishes)
	}
	if patch.Tags != nil {
		fields["tags"] = normalizeStrings(*patch.Tags)
	}
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": reviewID, "author": authorID}, bson.M{"$set": fields})
	if err != nil {
		return Review{}, err
	}
	if result.MatchedCount == 0 {
		current, findErr := r.FindByID(ctx, id)
		if errors.Is(findErr, ErrNotFound) {
			return Review{}, ErrNotFound
		}
		if findErr != nil {
			return Review{}, findErr
		}
		if current.Author != authorID {
			return Review{}, ErrForbidden
		}
		return Review{}, ErrNotFound
	}
	return r.FindByID(ctx, id)
}

func (r *MongoRepository) Delete(ctx context.Context, id, userID string) (Review, error) {
	reviewID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Review{}, ErrNotFound
	}
	authorID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return Review{}, ErrForbidden
	}
	var existing Review
	if err := r.collection.FindOne(ctx, bson.M{"_id": reviewID}).Decode(&existing); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Review{}, ErrNotFound
		}
		return Review{}, err
	}
	normalizeReview(&existing)
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": reviewID, "author": authorID})
	if err != nil {
		return Review{}, err
	}
	if result.DeletedCount == 0 {
		if existing.Author != authorID {
			return Review{}, ErrForbidden
		}
		return Review{}, ErrNotFound
	}
	return existing, nil
}

func normalizeStrings(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, strings.TrimSpace(value))
	}
	return result
}

func (r *MongoRepository) AddHelpful(ctx context.Context, reviewID, userID string) (Review, error) {
	// shortcut: helpfulCount is incremented atomically and assumes legacy documents keep it equal to len(helpfulVotes); reconcile legacy data before enabling writes.
	reviewObjectID, err := bson.ObjectIDFromHex(reviewID)
	if err != nil {
		return Review{}, ErrNotFound
	}
	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return Review{}, ErrNotFound
	}
	result, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": reviewObjectID, "helpfulVotes": bson.M{"$ne": userObjectID}},
		bson.M{"$addToSet": bson.M{"helpfulVotes": userObjectID}, "$inc": bson.M{"helpfulCount": 1}},
	)
	if err != nil {
		return Review{}, err
	}
	if result.MatchedCount == 0 {
		if _, findErr := r.FindByID(ctx, reviewID); errors.Is(findErr, ErrNotFound) {
			return Review{}, ErrNotFound
		}
		return Review{}, ErrAlreadyHelpful
	}
	return r.FindByID(ctx, reviewID)
}

func (r *MongoRepository) RemoveHelpful(ctx context.Context, reviewID, userID string) (Review, error) {
	// shortcut: helpfulCount is decremented atomically and assumes legacy documents keep it equal to len(helpfulVotes); reconcile legacy data before enabling writes.
	reviewObjectID, err := bson.ObjectIDFromHex(reviewID)
	if err != nil {
		return Review{}, ErrNotFound
	}
	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return Review{}, ErrNotFound
	}
	result, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": reviewObjectID, "helpfulVotes": userObjectID},
		bson.M{"$pull": bson.M{"helpfulVotes": userObjectID}, "$inc": bson.M{"helpfulCount": -1}},
	)
	if err != nil {
		return Review{}, err
	}
	if result.MatchedCount == 0 {
		if _, findErr := r.FindByID(ctx, reviewID); errors.Is(findErr, ErrNotFound) {
			return Review{}, ErrNotFound
		}
		return Review{}, ErrHelpfulNotFound
	}
	return r.FindByID(ctx, reviewID)
}

func (r *MongoRepository) GetStats(ctx context.Context, entityType, entityID string) (Stats, error) {
	objectID, err := bson.ObjectIDFromHex(entityID)
	if err != nil {
		return Stats{}, err
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{{Key: "$or", Value: bson.A{
			bson.D{{Key: "entityType", Value: entityType}, {Key: "entity", Value: objectID}},
			bson.D{{Key: "restaurant", Value: objectID}},
		}}}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: nil},
			{Key: "totalReviews", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "averageRating", Value: bson.D{{Key: "$avg", Value: "$rating"}}},
			{Key: "ratings", Value: bson.D{{Key: "$push", Value: "$rating"}}},
		}}},
	}
	type aggregateResult struct {
		TotalReviews  int       `bson:"totalReviews"`
		AverageRating float64   `bson:"averageRating"`
		Ratings       []float64 `bson:"ratings"`
	}
	var result aggregateResult
	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return Stats{}, err
	}
	defer cursor.Close(ctx)
	if cursor.Next(ctx) {
		if err := cursor.Decode(&result); err != nil {
			return Stats{}, err
		}
	}
	if err := cursor.Err(); err != nil {
		return Stats{}, err
	}
	distribution := map[string]int{"1": 0, "2": 0, "3": 0, "4": 0, "5": 0}
	for _, rating := range result.Ratings {
		key := fmt.Sprintf("%d", int(rating))
		if _, ok := distribution[key]; ok {
			distribution[key]++
		}
	}
	average := math.Round(result.AverageRating*100) / 100
	return Stats{TotalReviews: result.TotalReviews, AverageRating: average, RatingDistribution: distribution}, nil
}

func (r *MongoRepository) ListByEntity(ctx context.Context, entityType, entityID string, page, limit int, rating *int, sortField string) (ListResult, error) {
	objectID, err := bson.ObjectIDFromHex(entityID)
	if err != nil {
		return ListResult{}, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}
	allowedSorts := map[string]struct{}{"rating": {}, "createdAt": {}, "helpfulCount": {}, "visitDate": {}}
	direction := int32(-1)
	sortField = strings.TrimPrefix(sortField, "-")
	if sortField == "" {
		sortField = "createdAt"
	}
	if _, ok := allowedSorts[sortField]; !ok {
		sortField = "createdAt"
	}
	filter := bson.D{{Key: "entityType", Value: entityType}, {Key: "$or", Value: bson.A{
		bson.D{{Key: "entity", Value: objectID}},
		bson.D{{Key: "restaurant", Value: objectID}},
	}}}
	if rating != nil {
		safeRating := *rating
		if safeRating < 1 {
			safeRating = 1
		}
		if safeRating > 5 {
			safeRating = 5
		}
		filter = append(filter, bson.E{Key: "rating", Value: safeRating})
	}
	totalItems, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return ListResult{}, err
	}
	findOptions := options.Find().SetSort(bson.D{{Key: sortField, Value: direction}}).SetSkip(int64((page - 1) * limit)).SetLimit(int64(limit))
	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return ListResult{}, err
	}
	defer cursor.Close(ctx)
	data := make([]Review, 0)
	if err := cursor.All(ctx, &data); err != nil {
		return ListResult{}, err
	}
	for index := range data {
		normalizeReview(&data[index])
	}
	totalPages := int((totalItems + int64(limit) - 1) / int64(limit))
	return ListResult{Data: data, Pagination: Pagination{
		CurrentPage: page, TotalPages: totalPages, TotalItems: int(totalItems), ItemsPerPage: limit,
		HasNext: page < totalPages, HasPrevious: page > 1,
	}}, nil
}

func (r *MongoRepository) Ready(ctx context.Context) error { return r.client.Ping(ctx, nil) }

func (r *MongoRepository) Close(ctx context.Context) error { return r.client.Disconnect(ctx) }
