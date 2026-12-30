package doctor

import (
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/geopoint"
)

type Contact struct {
	Phone     string `json:"phone,omitempty"`
	Email     string `json:"email,omitempty"`
	Facebook  string `json:"facebook,omitempty"`
	Instagram string `json:"instagram,omitempty"`
}

type GeoJSONPoint = geopoint.Point

// Doctor preserves the public API shape used by the TypeScript service.
type Doctor struct {
	ID         objectid.ObjectID   `json:"_id"`
	DoctorName string              `json:"doctorName"`
	Author     objectid.ObjectID   `json:"author"`
	Address    string              `json:"address"`
	Location   *GeoJSONPoint       `json:"location,omitempty"`
	Image      string              `json:"image,omitempty"`
	Specialty  string              `json:"specialty"`
	Contact    []Contact           `json:"contact,omitempty"`
	Reviews    []objectid.ObjectID `json:"reviews,omitempty"`
	Rating     float64             `json:"rating"`
	NumReviews int                 `json:"numReviews"`
	CreatedAt  time.Time           `json:"createdAt,omitempty"`
	UpdatedAt  time.Time           `json:"updatedAt,omitempty"`
}
