package saved

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Restaurant struct {
	UserID       bson.ObjectID `bson:"userId" json:"-"`
	RestaurantID bson.ObjectID `bson:"restaurantId" json:"restaurantId"`
	CreatedAt    time.Time     `bson:"createdAt" json:"createdAt"`
}

type Recipe struct {
	UserID    bson.ObjectID `bson:"userId" json:"-"`
	RecipeID  bson.ObjectID `bson:"recipeId" json:"recipeId"`
	CreatedAt time.Time     `bson:"createdAt" json:"createdAt"`
}

type Repository interface {
	EnsureIndexes(context.Context) error
	SaveRestaurant(context.Context, bson.ObjectID, bson.ObjectID) (bool, error)
	ListRestaurants(context.Context, bson.ObjectID) ([]Restaurant, error)
	RemoveRestaurant(context.Context, bson.ObjectID, bson.ObjectID) error
	SaveRecipe(context.Context, bson.ObjectID, bson.ObjectID) (bool, error)
	ListRecipes(context.Context, bson.ObjectID) ([]Recipe, error)
	RemoveRecipe(context.Context, bson.ObjectID, bson.ObjectID) error
}
