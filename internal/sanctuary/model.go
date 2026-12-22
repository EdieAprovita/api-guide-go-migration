package sanctuary

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Contact struct {
	Phone     float64 `bson:"phone" json:"phone"`
	Email     string  `bson:"email" json:"email"`
	Facebook  string  `bson:"facebook,omitempty" json:"facebook,omitempty"`
	Instagram string  `bson:"instagram,omitempty" json:"instagram,omitempty"`
}

type GeoJSONPoint struct {
	Type        string     `bson:"type" json:"type"`
	Coordinates [2]float64 `bson:"coordinates" json:"coordinates"`
}

type Animal struct {
	AnimalName  string     `bson:"animalName" json:"animalName"`
	Specie      string     `bson:"specie" json:"specie"`
	Age         int        `bson:"age" json:"age"`
	Gender      string     `bson:"gender" json:"gender"`
	Habitat     string     `bson:"habitat" json:"habitat"`
	Diet        []string   `bson:"diet" json:"diet"`
	Image       string     `bson:"image" json:"image"`
	Vaccines    []string   `bson:"vaccines" json:"vaccines"`
	LastVaccine *time.Time `bson:"lastVaccine,omitempty" json:"lastVaccine,omitempty"`
}

// Sanctuary mirrors the persisted TypeScript sanctuary model.
type Sanctuary struct {
	ID              bson.ObjectID   `bson:"_id" json:"_id"`
	SanctuaryName   string          `bson:"sanctuaryName" json:"sanctuaryName"`
	Author          bson.ObjectID   `bson:"author" json:"author"`
	Address         string          `bson:"address,omitempty" json:"address,omitempty"`
	Location        *GeoJSONPoint   `bson:"location,omitempty" json:"location,omitempty"`
	Image           string          `bson:"image" json:"image"`
	TypeofSanctuary string          `bson:"typeofSanctuary" json:"typeofSanctuary"`
	Animals         []Animal        `bson:"animals" json:"animals"`
	Capacity        int             `bson:"capacity" json:"capacity"`
	Caretakers      []string        `bson:"caretakers" json:"caretakers"`
	Contact         []Contact       `bson:"contact,omitempty" json:"contact,omitempty"`
	Reviews         []bson.ObjectID `bson:"reviews,omitempty" json:"reviews,omitempty"`
	Rating          float64         `bson:"rating" json:"rating"`
	NumReviews      int             `bson:"numReviews" json:"numReviews"`
	CreatedAt       time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt       time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
