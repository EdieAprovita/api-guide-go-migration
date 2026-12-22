package business

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Contact struct {
	Phone     string `bson:"phone,omitempty" json:"phone,omitempty"`
	Email     string `bson:"email,omitempty" json:"email,omitempty"`
	Facebook  string `bson:"facebook,omitempty" json:"facebook,omitempty"`
	Instagram string `bson:"instagram,omitempty" json:"instagram,omitempty"`
}

type Hours struct {
	DayOfWeek string `bson:"dayOfWeek" json:"dayOfWeek"`
	OpenTime  string `bson:"openTime" json:"openTime"`
	CloseTime string `bson:"closeTime" json:"closeTime"`
}

type GeoJSONPoint struct {
	Type        string     `bson:"type" json:"type"`
	Coordinates [2]float64 `bson:"coordinates" json:"coordinates"`
}

// Business mirrors the Mongo document shape used by the TypeScript service.
type Business struct {
	ID           bson.ObjectID   `bson:"_id" json:"_id"`
	NamePlace    string          `bson:"namePlace" json:"namePlace"`
	Author       bson.ObjectID   `bson:"author" json:"author"`
	Address      string          `bson:"address" json:"address"`
	Location     *GeoJSONPoint   `bson:"location,omitempty" json:"location,omitempty"`
	Image        string          `bson:"image,omitempty" json:"image,omitempty"`
	Contact      []Contact       `bson:"contact,omitempty" json:"contact,omitempty"`
	Budget       float64         `bson:"budget" json:"budget"`
	TypeBusiness string          `bson:"typeBusiness" json:"typeBusiness"`
	Hours        []Hours         `bson:"hours" json:"hours"`
	Reviews      []bson.ObjectID `bson:"reviews,omitempty" json:"reviews,omitempty"`
	Rating       float64         `bson:"rating" json:"rating"`
	NumReviews   int             `bson:"numReviews" json:"numReviews"`
	CreatedAt    time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt    time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
