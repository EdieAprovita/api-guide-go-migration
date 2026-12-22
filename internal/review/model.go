package review

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Review mirrors the persisted TypeScript Review model.
type Review struct {
	ID                bson.ObjectID   `bson:"_id" json:"_id"`
	Rating            int             `bson:"rating" json:"rating"`
	Title             string          `bson:"title" json:"title"`
	Content           string          `bson:"content" json:"content"`
	VisitDate         *time.Time      `bson:"visitDate,omitempty" json:"visitDate,omitempty"`
	RecommendedDishes []string        `bson:"recommendedDishes" json:"recommendedDishes"`
	Tags              []string        `bson:"tags" json:"tags"`
	Author            bson.ObjectID   `bson:"author" json:"author"`
	EntityType        string          `bson:"entityType" json:"entityType"`
	Entity            bson.ObjectID   `bson:"entity" json:"entity"`
	Restaurant        *bson.ObjectID  `bson:"restaurant,omitempty" json:"restaurant,omitempty"`
	HelpfulCount      int             `bson:"helpfulCount" json:"helpfulCount"`
	HelpfulVotes      []bson.ObjectID `bson:"helpfulVotes" json:"helpfulVotes"`
	CreatedAt         time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt         time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

func normalizeReview(value *Review) {
	if value.RecommendedDishes == nil {
		value.RecommendedDishes = []string{}
	}
	if value.Tags == nil {
		value.Tags = []string{}
	}
	if value.HelpfulVotes == nil {
		value.HelpfulVotes = []bson.ObjectID{}
	}
}
