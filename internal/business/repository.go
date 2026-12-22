package business

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("business not found")
var ErrConflict = errors.New("business already exists")

type Repository interface {
	FindByID(context.Context, string) (Business, error)
	Ready(context.Context) error
}
type Lister interface {
	List(context.Context) ([]Business, error)
}
type Creator interface {
	Create(context.Context, Business) (Business, error)
}
type UpdatePatch struct {
	NamePlace    *string
	Address      *string
	Location     *GeoJSONPoint
	Image        *string
	Contact      *[]Contact
	Budget       *float64
	TypeBusiness *string
	Hours        *[]Hours
}
type Updater interface {
	Update(context.Context, string, UpdatePatch) (Business, error)
}
type Deleter interface {
	Delete(context.Context, string) (Business, error)
}
