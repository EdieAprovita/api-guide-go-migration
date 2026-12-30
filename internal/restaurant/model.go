package restaurant

import (
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/geopoint"
)

type Contact struct {
	Phone     string `json:"phone,omitempty"`
	Facebook  string `json:"facebook,omitempty"`
	Instagram string `json:"instagram,omitempty"`
}

type GeoJSONPoint = geopoint.Point

// Restaurant preserves the public API shape used by the TypeScript service.
type Restaurant struct {
	ID             objectid.ObjectID   `json:"_id"`
	RestaurantName string              `json:"restaurantName"`
	Budget         string              `json:"budget,omitempty"`
	Address        string              `json:"address"`
	Location       *GeoJSONPoint       `json:"location,omitempty"`
	Author         objectid.ObjectID   `json:"author"`
	Contact        []Contact           `json:"contact,omitempty"`
	Cuisine        []string            `json:"cuisine"`
	Rating         float64             `json:"rating"`
	Reviews        []objectid.ObjectID `json:"reviews,omitempty"`
	NumReviews     int                 `json:"numReviews"`
	CreatedAt      time.Time           `json:"createdAt,omitempty"`
	UpdatedAt      time.Time           `json:"updatedAt,omitempty"`
}
