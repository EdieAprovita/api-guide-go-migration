package professionalprofile

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("professional profile not found")

type Repository interface {
	FindByID(context.Context, string) (ProfessionalProfile, error)
	Ready(context.Context) error
}
type Lister interface {
	List(context.Context) ([]ProfessionalProfile, error)
}
type Creator interface {
	Create(context.Context, ProfessionalProfile) (ProfessionalProfile, error)
}
type UpdatePatch struct {
	Contact    *[]Contact
	Skills     *[]Skill
	Experience *[]Experience
	Education  *[]Education
	Social     *[]Social
	Date       *time.Time
}
type Updater interface {
	Update(context.Context, string, string, UpdatePatch) (ProfessionalProfile, error)
}
type Deleter interface {
	Delete(context.Context, string) (ProfessionalProfile, error)
}
