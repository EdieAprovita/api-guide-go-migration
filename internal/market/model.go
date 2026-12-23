package market

import (
	"time"

	"github.com/eacm/api-guide-go-migration/internal/geopoint"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type GeoJSONPoint = geopoint.Point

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
