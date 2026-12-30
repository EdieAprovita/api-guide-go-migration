package review

import (
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"
)

// Review mirrors the persisted TypeScript Review model.
type Review struct {
	ID                objectid.ObjectID   `json:"_id"`
	Rating            int                 `json:"rating"`
	Title             string              `json:"title"`
	Content           string              `json:"content"`
	VisitDate         *time.Time          `json:"visitDate,omitempty"`
	RecommendedDishes []string            `json:"recommendedDishes"`
	Tags              []string            `json:"tags"`
	Author            objectid.ObjectID   `json:"author"`
	EntityType        string              `json:"entityType"`
	Entity            objectid.ObjectID   `json:"entity"`
	Restaurant        *objectid.ObjectID  `json:"restaurant,omitempty"`
	HelpfulCount      int                 `json:"helpfulCount"`
	HelpfulVotes      []objectid.ObjectID `json:"helpfulVotes"`
	CreatedAt         time.Time           `json:"createdAt,omitempty"`
	UpdatedAt         time.Time           `json:"updatedAt,omitempty"`
}

func normalizeReview(value *Review) {
	if value.RecommendedDishes == nil {
		value.RecommendedDishes = []string{}
	}
	if value.Tags == nil {
		value.Tags = []string{}
	}
	if value.HelpfulVotes == nil {
		value.HelpfulVotes = []objectid.ObjectID{}
	}
}
