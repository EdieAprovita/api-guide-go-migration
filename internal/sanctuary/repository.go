package sanctuary

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("sanctuary not found")
var ErrConflict = errors.New("sanctuary already exists")

type Repository interface {
	FindByID(context.Context, string) (Sanctuary, error)
	Ready(context.Context) error
}
type Lister interface {
	List(context.Context) ([]Sanctuary, error)
}
type Creator interface {
	Create(context.Context, Sanctuary) (Sanctuary, error)
}
type UpdatePatch struct {
	SanctuaryName   *string
	Address         *string
	Location        *GeoJSONPoint
	Image           *string
	TypeofSanctuary *string
	Animals         *[]Animal
	Capacity        *int
	Caretakers      *[]string
	Contact         *[]Contact
}
type Updater interface {
	Update(context.Context, string, UpdatePatch) (Sanctuary, error)
}
type Deleter interface {
	Delete(context.Context, string) (Sanctuary, error)
}
