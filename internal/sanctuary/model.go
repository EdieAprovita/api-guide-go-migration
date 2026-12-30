package sanctuary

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

type Animal struct {
	AnimalName  string     `json:"animalName"`
	Specie      string     `json:"specie"`
	Age         int        `json:"age"`
	Gender      string     `json:"gender"`
	Habitat     string     `json:"habitat"`
	Diet        []string   `json:"diet"`
	Image       string     `json:"image"`
	Vaccines    []string   `json:"vaccines"`
	LastVaccine *time.Time `json:"lastVaccine,omitempty"`
}

// Sanctuary mirrors the persisted TypeScript sanctuary model.
type Sanctuary struct {
	ID              objectid.ObjectID   `json:"_id"`
	SanctuaryName   string              `json:"sanctuaryName"`
	Author          objectid.ObjectID   `json:"author"`
	Address         string              `json:"address,omitempty"`
	Location        *GeoJSONPoint       `json:"location,omitempty"`
	Image           string              `json:"image"`
	TypeofSanctuary string              `json:"typeofSanctuary"`
	Animals         []Animal            `json:"animals"`
	Capacity        int                 `json:"capacity"`
	Caretakers      []string            `json:"caretakers"`
	Contact         []Contact           `json:"contact,omitempty"`
	Reviews         []objectid.ObjectID `json:"reviews,omitempty"`
	Rating          float64             `json:"rating"`
	NumReviews      int                 `json:"numReviews"`
	CreatedAt       time.Time           `json:"createdAt,omitempty"`
	UpdatedAt       time.Time           `json:"updatedAt,omitempty"`
}
