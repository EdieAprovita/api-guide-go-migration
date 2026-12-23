package restaurant

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("restaurant not found")
var ErrConflict = errors.New("restaurant already exists")

type Repository interface {
	FindByID(context.Context, string) (Restaurant, error)
	Ready(context.Context) error
}

// Lister is implemented by repositories that support the public collection
// endpoint without forcing the read-only pilot interface to change.
type Lister interface {
	List(context.Context) ([]Restaurant, error)
}

type SearchQuery struct {
	Name, Cuisine string
	Page, Limit   int
	Location      *GeoJSONPoint
	RadiusMeters  float64
}

type Searcher interface {
	Search(context.Context, SearchQuery) ([]Restaurant, int, error)
}

type Creator interface {
	Create(context.Context, Restaurant) (Restaurant, error)
}

type UpdatePatch struct {
	RestaurantName *string
	Address        *string
	Location       *GeoJSONPoint
	Contact        *[]Contact
	Cuisine        *[]string
	Budget         *string
	Rating         *float64
}

type Updater interface {
	Update(context.Context, string, UpdatePatch) (Restaurant, error)
}

type Deleter interface {
	Delete(context.Context, string) (Restaurant, error)
}
