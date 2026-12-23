package doctor

import (
	"time"

	"github.com/eacm/api-guide-go-migration/internal/geopoint"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Contact struct {
	Phone     string `bson:"phone,omitempty" json:"phone,omitempty"`
	Email     string `bson:"email,omitempty" json:"email,omitempty"`
	Facebook  string `bson:"facebook,omitempty" json:"facebook,omitempty"`
	Instagram string `bson:"instagram,omitempty" json:"instagram,omitempty"`
}

type GeoJSONPoint = geopoint.Point

// Doctor mirrors the Mongo document shape used by the TypeScript service.
type Doctor struct {
	ID         bson.ObjectID   `bson:"_id" json:"_id"`
	DoctorName string          `bson:"doctorName" json:"doctorName"`
	Author     bson.ObjectID   `bson:"author" json:"author"`
	Address    string          `bson:"address" json:"address"`
	Location   *GeoJSONPoint   `bson:"location,omitempty" json:"location,omitempty"`
	Image      string          `bson:"image,omitempty" json:"image,omitempty"`
	Specialty  string          `bson:"specialty" json:"specialty"`
	Contact    []Contact       `bson:"contact,omitempty" json:"contact,omitempty"`
	Reviews    []bson.ObjectID `bson:"reviews,omitempty" json:"reviews,omitempty"`
	Rating     float64         `bson:"rating" json:"rating"`
	NumReviews int             `bson:"numReviews" json:"numReviews"`
	CreatedAt  time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt  time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
