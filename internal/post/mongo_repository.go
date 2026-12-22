package post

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
	return &MongoRepository{client: client, collection: client.Database(database).Collection("posts")}
}

// Deprecated: construct repositories with NewMongoRepositoryWithClient so the process shares one pool.
func NewMongoRepository(ctx context.Context, uri, database string) (*MongoRepository, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	return &MongoRepository{client: client, collection: client.Database(database).Collection("posts")}, nil
}

func (r *MongoRepository) FindByID(ctx context.Context, id string) (Post, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Post{}, err
	}
	var result Post
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Post{}, ErrNotFound
		}
		return Post{}, err
	}
	return result, nil
}

func (r *MongoRepository) List(ctx context.Context) ([]Post, error) {
	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]Post, 0)
	for cursor.Next(ctx) {
		var item Post
		if err := cursor.Decode(&item); err != nil {
			return nil, err
		}
		if item.Likes == nil {
			item.Likes = []Like{}
		}
		if item.Comments == nil {
			item.Comments = []Comment{}
		}
		items = append(items, item)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MongoRepository) Create(ctx context.Context, item Post) (Post, error) {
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
	if item.Likes == nil {
		item.Likes = []Like{}
	}
	if item.Comments == nil {
		item.Comments = []Comment{}
	}
	_, err := r.collection.InsertOne(ctx, item)
	if err != nil {
		return Post{}, err
	}
	return item, nil
}

func (r *MongoRepository) Like(ctx context.Context, postID, userID string) ([]Like, error) {
	postObjectID, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, ErrNotFound
	}
	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrNotFound
	}
	result, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": postObjectID, "likes.username": bson.M{"$ne": userObjectID}},
		bson.M{
			"$addToSet": bson.M{"likes": Like{Username: userObjectID}},
			"$set":      bson.M{"updatedAt": time.Now().UTC()},
		},
	)
	if err != nil {
		return nil, err
	}
	if result.MatchedCount == 0 {
		if _, findErr := r.FindByID(ctx, postID); errors.Is(findErr, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, ErrAlreadyLiked
	}
	item, err := r.FindByID(ctx, postID)
	if err != nil {
		return nil, err
	}
	if item.Likes == nil {
		item.Likes = []Like{}
	}
	return item.Likes, nil
}

func (r *MongoRepository) Unlike(ctx context.Context, postID, userID string) ([]Like, error) {
	postObjectID, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, ErrNotFound
	}
	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrNotFound
	}
	result, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": postObjectID, "likes.username": userObjectID},
		bson.M{
			"$pull": bson.M{"likes": bson.M{"username": userObjectID}},
			"$set":  bson.M{"updatedAt": time.Now().UTC()},
		},
	)
	if err != nil {
		return nil, err
	}
	if result.MatchedCount == 0 {
		if _, findErr := r.FindByID(ctx, postID); errors.Is(findErr, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, ErrNotLiked
	}
	item, err := r.FindByID(ctx, postID)
	if err != nil {
		return nil, err
	}
	if item.Likes == nil {
		item.Likes = []Like{}
	}
	return item.Likes, nil
}

func (r *MongoRepository) Comment(ctx context.Context, postID, userID string, comment Comment) ([]Comment, error) {
	postObjectID, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return nil, ErrNotFound
	}
	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrNotFound
	}
	if comment.ID.IsZero() {
		comment.ID = bson.NewObjectID()
	}
	comment.Username = userObjectID
	comment.Text = strings.TrimSpace(comment.Text)
	if comment.Date == nil {
		now := time.Now().UTC()
		comment.Date = &now
	}
	if _, err := r.collection.UpdateOne(ctx, bson.M{"_id": postObjectID, "comments": nil}, bson.M{"$set": bson.M{"comments": []Comment{}}}); err != nil {
		return nil, err
	}
	result, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": postObjectID},
		bson.M{
			"$push": bson.M{"comments": comment},
			"$set":  bson.M{"updatedAt": time.Now().UTC()},
		},
	)
	if err != nil {
		return nil, err
	}
	if result.MatchedCount == 0 {
		return nil, ErrNotFound
	}
	item, err := r.FindByID(ctx, postID)
	if err != nil {
		return nil, err
	}
	if item.Comments == nil {
		item.Comments = []Comment{}
	}
	return item.Comments, nil
}

func (r *MongoRepository) Update(ctx context.Context, postID, userID string, patch UpdatePatch) (Post, error) {
	postObjectID, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return Post{}, ErrNotFound
	}
	authorID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return Post{}, ErrForbidden
	}
	fields := bson.M{"updatedAt": time.Now().UTC()}
	if patch.Text != nil {
		fields["text"] = strings.TrimSpace(*patch.Text)
	}
	if patch.Name != nil {
		fields["name"] = strings.TrimSpace(*patch.Name)
	}
	if patch.Avatar != nil {
		fields["avatar"] = strings.TrimSpace(*patch.Avatar)
	}
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": postObjectID, "username": authorID}, bson.M{"$set": fields})
	if err != nil {
		return Post{}, err
	}
	if result.MatchedCount == 0 {
		current, findErr := r.FindByID(ctx, postID)
		if errors.Is(findErr, ErrNotFound) {
			return Post{}, ErrNotFound
		}
		if findErr != nil {
			return Post{}, findErr
		}
		if current.Username == nil || *current.Username != authorID {
			return Post{}, ErrForbidden
		}
		return Post{}, ErrNotFound
	}
	return r.FindByID(ctx, postID)
}

func (r *MongoRepository) Delete(ctx context.Context, postID, userID string) (Post, error) {
	postObjectID, err := bson.ObjectIDFromHex(postID)
	if err != nil {
		return Post{}, ErrNotFound
	}
	authorID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return Post{}, ErrForbidden
	}
	var existing Post
	if err := r.collection.FindOne(ctx, bson.M{"_id": postObjectID}).Decode(&existing); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Post{}, ErrNotFound
		}
		return Post{}, err
	}
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": postObjectID, "username": authorID})
	if err != nil {
		return Post{}, err
	}
	if result.DeletedCount == 0 {
		if existing.Username == nil || *existing.Username != authorID {
			return Post{}, ErrForbidden
		}
		return Post{}, ErrNotFound
	}
	return existing, nil
}

func (r *MongoRepository) AuditOwnership(ctx context.Context, sampleLimit int) (OwnershipAudit, error) {
	if sampleLimit < 0 {
		sampleLimit = 0
	}
	result := OwnershipAudit{SampleIDs: make([]string, 0, sampleLimit)}
	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetProjection(bson.M{"_id": 1, "username": 1}))
	if err != nil {
		return OwnershipAudit{}, err
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var row struct {
			ID       bson.ObjectID  `bson:"_id"`
			Username *bson.ObjectID `bson:"username"`
		}
		if err := cursor.Decode(&row); err != nil {
			return OwnershipAudit{}, err
		}
		result.Scanned++
		if row.Username == nil {
			result.MissingOwner++
			if len(result.SampleIDs) < sampleLimit {
				result.SampleIDs = append(result.SampleIDs, row.ID.Hex())
			}
		} else {
			result.Owned++
		}
	}
	if err := cursor.Err(); err != nil {
		return OwnershipAudit{}, err
	}
	return result, nil
}

func (r *MongoRepository) Ready(ctx context.Context) error { return r.client.Ping(ctx, nil) }

func (r *MongoRepository) Close(ctx context.Context) error { return r.client.Disconnect(ctx) }
