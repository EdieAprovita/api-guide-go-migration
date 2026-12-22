package market

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type GeoJSONPoint struct {
	Type        string     `bson:"type" json:"type"`
	Coordinates [2]float64 `bson:"coordinates" json:"coordinates"`
}

type Market struct {
	ID         bson.ObjectID   `bson:"_id" json:"_id"`
	MarketName string          `bson:"marketName" json:"marketName"`
	Author     bson.ObjectID   `bson:"author" json:"author"`
	Address    string          `bson:"address" json:"address"`
	Location   *GeoJSONPoint   `bson:"location,omitempty" json:"location,omitempty"`
	Image      string          `bson:"image,omitempty" json:"image,omitempty"`
	TypeMarket string          `bson:"typeMarket" json:"typeMarket"`
	Reviews    []bson.ObjectID `bson:"reviews,omitempty" json:"reviews,omitempty"`
	Rating     float64         `bson:"rating" json:"rating"`
	NumReviews int             `bson:"numReviews" json:"numReviews"`
	CreatedAt  time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt  time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
