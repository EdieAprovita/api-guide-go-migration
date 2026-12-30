package saved

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"
)

type Restaurant struct {
	UserID       objectid.ObjectID `json:"-"`
	RestaurantID objectid.ObjectID `json:"restaurantId"`
	CreatedAt    time.Time         `json:"createdAt"`
}

type Recipe struct {
	UserID    objectid.ObjectID `json:"-"`
	RecipeID  objectid.ObjectID `json:"recipeId"`
	CreatedAt time.Time         `json:"createdAt"`
}

type Repository interface {
	EnsureIndexes(context.Context) error
	SaveRestaurant(context.Context, objectid.ObjectID, objectid.ObjectID) (bool, error)
	ListRestaurants(context.Context, objectid.ObjectID) ([]Restaurant, error)
	RemoveRestaurant(context.Context, objectid.ObjectID, objectid.ObjectID) error
	SaveRecipe(context.Context, objectid.ObjectID, objectid.ObjectID) (bool, error)
	ListRecipes(context.Context, objectid.ObjectID) ([]Recipe, error)
	RemoveRecipe(context.Context, objectid.ObjectID, objectid.ObjectID) error
}
