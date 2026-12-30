package recipe

import (
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"
)

// Recipe mirrors the persisted fields of the TypeScript Recipe model.
type Recipe struct {
	ID           objectid.ObjectID   `json:"_id"`
	Title        string              `json:"title"`
	Author       objectid.ObjectID   `json:"author"`
	Description  string              `json:"description"`
	Instructions string              `json:"instructions"`
	Ingredients  []string            `json:"ingredients"`
	TypeDish     string              `json:"typeDish,omitempty"`
	Image        string              `json:"image,omitempty"`
	CookingTime  int                 `json:"cookingTime"`
	Difficulty   string              `json:"difficulty,omitempty"`
	Reviews      []objectid.ObjectID `json:"reviews,omitempty"`
	Rating       float64             `json:"rating"`
	NumReviews   int                 `json:"numReviews"`
	Budget       string              `json:"budget,omitempty"`
	CreatedAt    time.Time           `json:"createdAt,omitempty"`
	UpdatedAt    time.Time           `json:"updatedAt,omitempty"`
}
