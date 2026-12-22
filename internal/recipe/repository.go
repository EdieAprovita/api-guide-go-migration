package recipe

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("recipe not found")
var ErrConflict = errors.New("recipe already exists")

type Repository interface {
	FindByID(context.Context, string) (Recipe, error)
	Ready(context.Context) error
}
type Lister interface {
	List(context.Context) ([]Recipe, error)
}

type Creator interface {
	Create(context.Context, Recipe) (Recipe, error)
}

type UpdatePatch struct {
	Title        *string
	Description  *string
	Instructions *string
	Ingredients  *[]string
	TypeDish     *string
	Image        *string
	CookingTime  *int
	Difficulty   *string
	Budget       *string
}

type Updater interface {
	Update(context.Context, string, UpdatePatch) (Recipe, error)
}
type Deleter interface {
	Delete(context.Context, string) (Recipe, error)
}
