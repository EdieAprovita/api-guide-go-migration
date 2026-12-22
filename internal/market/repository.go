package market

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("market not found")

var ErrConflict = errors.New("market already exists")

type Repository interface {
	FindByID(context.Context, string) (Market, error)
	Ready(context.Context) error
}

type Lister interface {
	List(context.Context) ([]Market, error)
}

type Creator interface {
	Create(context.Context, Market) (Market, error)
}
type UpdatePatch struct {
	MarketName *string
	Address    *string
	Location   *GeoJSONPoint
	Image      *string
	TypeMarket *string
}
type Updater interface {
	Update(context.Context, string, UpdatePatch) (Market, error)
}
type Deleter interface {
	Delete(context.Context, string) (Market, error)
}
