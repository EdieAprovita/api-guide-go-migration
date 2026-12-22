package profession

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("profession not found")
var ErrConflict = errors.New("profession already exists")

type Repository interface {
	FindByID(context.Context, string) (Profession, error)
	Ready(context.Context) error
}
type Lister interface {
	List(context.Context) ([]Profession, error)
}

type Creator interface {
	Create(context.Context, Profession) (Profession, error)
}
type UpdatePatch struct {
	ProfessionName *string
	Address        *string
	Location       *GeoJSONPoint
	Specialty      *string
	Contact        *[]Contact
}
type Updater interface {
	Update(context.Context, string, UpdatePatch) (Profession, error)
}
type Deleter interface {
	Delete(context.Context, string) (Profession, error)
}
