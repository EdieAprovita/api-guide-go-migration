package profession

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Contact struct {
	Phone     float64 `bson:"phone" json:"phone"`
	Email     string  `bson:"email" json:"email"`
	Facebook  string  `bson:"facebook,omitempty" json:"facebook,omitempty"`
	Instagram string  `bson:"instagram,omitempty" json:"instagram,omitempty"`
}

type GeoJSONPoint struct {
	Type        string     `bson:"type" json:"type"`
	Coordinates [2]float64 `bson:"coordinates" json:"coordinates"`
}

// Profession mirrors the persisted TypeScript Profession model.
type Profession struct {
	ID             bson.ObjectID   `bson:"_id" json:"_id"`
	ProfessionName string          `bson:"professionName" json:"professionName"`
	Author         bson.ObjectID   `bson:"author" json:"author"`
	Address        string          `bson:"address" json:"address"`
	Location       *GeoJSONPoint   `bson:"location,omitempty" json:"location,omitempty"`
	Specialty      string          `bson:"specialty" json:"specialty"`
	Contact        []Contact       `bson:"contact,omitempty" json:"contact,omitempty"`
	Reviews        []bson.ObjectID `bson:"reviews,omitempty" json:"reviews,omitempty"`
	Rating         float64         `bson:"rating" json:"rating"`
	NumReviews     int             `bson:"numReviews" json:"numReviews"`
	CreatedAt      time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt      time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
