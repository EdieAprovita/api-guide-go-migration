package professionalprofile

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

type Skill struct {
	Skill       string     `bson:"skill" json:"skill"`
	Company     string     `bson:"company" json:"company"`
	Location    string     `bson:"location" json:"location"`
	From        time.Time  `bson:"from" json:"from"`
	To          *time.Time `bson:"to,omitempty" json:"to,omitempty"`
	Current     bool       `bson:"current" json:"current"`
	Description string     `bson:"description" json:"description"`
}

type Experience struct {
	Title       string     `bson:"title" json:"title"`
	Company     string     `bson:"company" json:"company"`
	Location    string     `bson:"location" json:"location"`
	From        time.Time  `bson:"from" json:"from"`
	To          *time.Time `bson:"to,omitempty" json:"to,omitempty"`
	Current     bool       `bson:"current" json:"current"`
	Description string     `bson:"description" json:"description"`
}

type Education struct {
	School       string     `bson:"school" json:"school"`
	Degree       string     `bson:"degree" json:"degree"`
	FieldOfStudy string     `bson:"fieldOfStudy" json:"fieldOfStudy"`
	From         time.Time  `bson:"from" json:"from"`
	To           *time.Time `bson:"to,omitempty" json:"to,omitempty"`
	Current      bool       `bson:"current" json:"current"`
	Description  string     `bson:"description" json:"description"`
}

type Social struct {
	YouTube   string `bson:"youtube,omitempty" json:"youtube,omitempty"`
	Facebook  string `bson:"facebook,omitempty" json:"facebook,omitempty"`
	Twitter   string `bson:"twitter,omitempty" json:"twitter,omitempty"`
	Instagram string `bson:"instagram,omitempty" json:"instagram,omitempty"`
	LinkedIn  string `bson:"linkedin,omitempty" json:"linkedin,omitempty"`
}

// ProfessionalProfile mirrors the persisted TypeScript model.
type ProfessionalProfile struct {
	ID         bson.ObjectID   `bson:"_id" json:"_id"`
	User       bson.ObjectID   `bson:"user" json:"user"`
	Contact    []Contact       `bson:"contact,omitempty" json:"contact,omitempty"`
	Skills     []Skill         `bson:"skills,omitempty" json:"skills,omitempty"`
	Experience []Experience    `bson:"experience,omitempty" json:"experience,omitempty"`
	Education  []Education     `bson:"education,omitempty" json:"education,omitempty"`
	Social     []Social        `bson:"social,omitempty" json:"social,omitempty"`
	Date       time.Time       `bson:"date,omitempty" json:"date,omitempty"`
	Reviews    []bson.ObjectID `bson:"reviews,omitempty" json:"reviews,omitempty"`
	Rating     float64         `bson:"rating" json:"rating"`
	NumReviews int             `bson:"numReviews" json:"numReviews"`
	CreatedAt  time.Time       `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt  time.Time       `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
