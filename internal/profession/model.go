package profession

import (
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/geopoint"
)

type Contact struct {
	Phone     float64 `json:"phone"`
	Email     string  `json:"email"`
	Facebook  string  `json:"facebook,omitempty"`
	Instagram string  `json:"instagram,omitempty"`
}

type GeoJSONPoint = geopoint.Point

// Profession mirrors the persisted TypeScript Profession model.
type Profession struct {
	ID             objectid.ObjectID   `json:"_id"`
	ProfessionName string              `json:"professionName"`
	Author         objectid.ObjectID   `json:"author"`
	Address        string              `json:"address"`
	Location       *GeoJSONPoint       `json:"location,omitempty"`
	Specialty      string              `json:"specialty"`
	Contact        []Contact           `json:"contact,omitempty"`
	Reviews        []objectid.ObjectID `json:"reviews,omitempty"`
	Rating         float64             `json:"rating"`
	NumReviews     int                 `json:"numReviews"`
	CreatedAt      time.Time           `json:"createdAt,omitempty"`
	UpdatedAt      time.Time           `json:"updatedAt,omitempty"`
}
