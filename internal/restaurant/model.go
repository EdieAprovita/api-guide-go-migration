package restaurant

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Contact struct {
	Phone     string `bson:"phone,omitempty" json:"phone,omitempty"`
	Facebook  string `bson:"facebook,omitempty" json:"facebook,omitempty"`
	Instagram string `bson:"instagram,omitempty" json:"instagram,omitempty"`
}

type GeoJSONPoint struct {
	Type        string     `bson:"type" json:"type"`
	Coordinates [2]float64 `bson:"coordinates" json:"coordinates"`
}

// Restaurant mirrors the Mongo document shape used by the TypeScript service.
type Restaurant struct {
	ID             bson.ObjectID   `bson:"_id" json:"_id"`
	RestaurantName string          `bson:"restaurantName" json:"restaurantName"`
	Budget         string          `bson:"budget,omitempty" json:"budget,omitempty"`
	Address        string          `bson:"address" json:"address"`
	Location       *GeoJSONPoint   `bson:"location,omitempty" json:"location,omitempty"`
	Author         bson.ObjectID   `bson:"author" json:"author"`
	Contact        []Contact       `bson:"contact,omitempty" json:"contact,omitempty"`
	Cuisine        []string        `bson:"cuisine" json:"cuisine"`
	Rating         float64         `bson:"rating" json:"rating"`
	Reviews        []bson.ObjectID `bson:"reviews,omitempty" json:"reviews,omitempty"`
	NumReviews     int             `bson:"numReviews" json:"numReviews"`
	CreatedAt      time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt      time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
