package business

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

type Hours struct {
	DayOfWeek string `json:"dayOfWeek"`
	OpenTime  string `json:"openTime"`
	CloseTime string `json:"closeTime"`
}

type GeoJSONPoint = geopoint.Point

// Business preserves the public API shape used by the TypeScript service.
type Business struct {
	ID           objectid.ObjectID   `json:"_id"`
	NamePlace    string              `json:"namePlace"`
	Author       objectid.ObjectID   `json:"author"`
	Address      string              `json:"address"`
	Location     *GeoJSONPoint       `json:"location,omitempty"`
	Image        string              `json:"image,omitempty"`
	Contact      []Contact           `json:"contact,omitempty"`
	Budget       float64             `json:"budget"`
	TypeBusiness string              `json:"typeBusiness"`
	Hours        []Hours             `json:"hours"`
	Reviews      []objectid.ObjectID `json:"reviews,omitempty"`
	Rating       float64             `json:"rating"`
	NumReviews   int                 `json:"numReviews"`
	CreatedAt    time.Time           `json:"createdAt,omitempty"`
	UpdatedAt    time.Time           `json:"updatedAt,omitempty"`
}
