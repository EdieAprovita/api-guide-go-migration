package professionalprofile

import (
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"
)

type Contact struct {
	Phone     float64 `json:"phone"`
	Email     string  `json:"email"`
	Facebook  string  `json:"facebook,omitempty"`
	Instagram string  `json:"instagram,omitempty"`
}

type Skill struct {
	Skill       string     `json:"skill"`
	Company     string     `json:"company"`
	Location    string     `json:"location"`
	From        time.Time  `json:"from"`
	To          *time.Time `json:"to,omitempty"`
	Current     bool       `json:"current"`
	Description string     `json:"description"`
}

type Experience struct {
	Title       string     `json:"title"`
	Company     string     `json:"company"`
	Location    string     `json:"location"`
	From        time.Time  `json:"from"`
	To          *time.Time `json:"to,omitempty"`
	Current     bool       `json:"current"`
	Description string     `json:"description"`
}

type Education struct {
	School       string     `json:"school"`
	Degree       string     `json:"degree"`
	FieldOfStudy string     `json:"fieldOfStudy"`
	From         time.Time  `json:"from"`
	To           *time.Time `json:"to,omitempty"`
	Current      bool       `json:"current"`
	Description  string     `json:"description"`
}

type Social struct {
	YouTube   string `json:"youtube,omitempty"`
	Facebook  string `json:"facebook,omitempty"`
	Twitter   string `json:"twitter,omitempty"`
	Instagram string `json:"instagram,omitempty"`
	LinkedIn  string `json:"linkedin,omitempty"`
}

// ProfessionalProfile mirrors the persisted TypeScript model.
type ProfessionalProfile struct {
	ID         objectid.ObjectID   `json:"_id"`
	User       objectid.ObjectID   `json:"user"`
	Contact    []Contact           `json:"contact,omitempty"`
	Skills     []Skill             `json:"skills,omitempty"`
	Experience []Experience        `json:"experience,omitempty"`
	Education  []Education         `json:"education,omitempty"`
	Social     []Social            `json:"social,omitempty"`
	Date       time.Time           `json:"date,omitempty"`
	Reviews    []objectid.ObjectID `json:"reviews,omitempty"`
	Rating     float64             `json:"rating"`
	NumReviews int                 `json:"numReviews"`
	CreatedAt  time.Time           `json:"createdAt,omitempty"`
	UpdatedAt  time.Time           `json:"updatedAt,omitempty"`
}
