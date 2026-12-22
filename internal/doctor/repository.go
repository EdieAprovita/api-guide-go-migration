package doctor

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("doctor not found")
var ErrConflict = errors.New("doctor already exists")

type Repository interface {
	FindByID(context.Context, string) (Doctor, error)
	Ready(context.Context) error
}

type Lister interface {
	List(context.Context) ([]Doctor, error)
}

type Creator interface {
	Create(context.Context, Doctor) (Doctor, error)
}
type UpdatePatch struct {
	DoctorName *string
	Address    *string
	Location   *GeoJSONPoint
	Image      *string
	Specialty  *string
	Contact    *[]Contact
}
type Updater interface {
	Update(context.Context, string, UpdatePatch) (Doctor, error)
}
type Deleter interface {
	Delete(context.Context, string) (Doctor, error)
}
