package recipe

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Recipe mirrors the persisted fields of the TypeScript Recipe model.
type Recipe struct {
	ID           bson.ObjectID   `bson:"_id" json:"_id"`
	Title        string          `bson:"title" json:"title"`
	Author       bson.ObjectID   `bson:"author" json:"author"`
	Description  string          `bson:"description" json:"description"`
	Instructions string          `bson:"instructions" json:"instructions"`
	Ingredients  []string        `bson:"ingredients" json:"ingredients"`
	TypeDish     string          `bson:"typeDish,omitempty" json:"typeDish,omitempty"`
	Image        string          `bson:"image,omitempty" json:"image,omitempty"`
	CookingTime  int             `bson:"cookingTime" json:"cookingTime"`
	Difficulty   string          `bson:"difficulty,omitempty" json:"difficulty,omitempty"`
	Reviews      []bson.ObjectID `bson:"reviews,omitempty" json:"reviews,omitempty"`
	Rating       float64         `bson:"rating" json:"rating"`
	NumReviews   int             `bson:"numReviews" json:"numReviews"`
	Budget       string          `bson:"budget,omitempty" json:"budget,omitempty"`
	CreatedAt    time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt    time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
