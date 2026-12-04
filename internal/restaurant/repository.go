package restaurant

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("restaurant not found")

type Repository interface {
	FindByID(context.Context, string) (Restaurant, error)
	Ready(context.Context) error
}
