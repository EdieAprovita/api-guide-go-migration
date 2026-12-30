package saved

import (
	"context"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) EnsureIndexes(context.Context) error { return nil }

func (r *PostgresRepository) SaveRestaurant(ctx context.Context, userID, restaurantID objectid.ObjectID) (bool, error) {
	return r.save(ctx, userID, restaurantID, "Restaurant")
}

func (r *PostgresRepository) SaveRecipe(ctx context.Context, userID, recipeID objectid.ObjectID) (bool, error) {
	return r.save(ctx, userID, recipeID, "Recipe")
}

func (r *PostgresRepository) save(ctx context.Context, userID, itemID objectid.ObjectID, kind string) (bool, error) {
	result, err := r.pool.Exec(ctx, `INSERT INTO saved_items (user_id, item_id, item_kind, created_at)
		VALUES ($1, $2, $3, $4) ON CONFLICT (user_id, item_id) DO UPDATE SET item_kind = EXCLUDED.item_kind WHERE saved_items.item_kind <> EXCLUDED.item_kind`, userID.Hex(), itemID.Hex(), kind, time.Now().UTC())
	if err != nil {
		return false, err
	}
	return result.RowsAffected() == 1, nil
}

func (r *PostgresRepository) ListRestaurants(ctx context.Context, userID objectid.ObjectID) ([]Restaurant, error) {
	rows, err := r.pool.Query(ctx, `SELECT user_id, item_id, created_at FROM saved_items
		WHERE user_id=$1 AND item_kind='Restaurant' ORDER BY created_at DESC, item_id DESC`, userID.Hex())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Restaurant, 0)
	for rows.Next() {
		var user, restaurant string
		var item Restaurant
		if err := rows.Scan(&user, &restaurant, &item.CreatedAt); err != nil {
			return nil, err
		}
		if err := assignIDs(user, restaurant, &item.UserID, &item.RestaurantID); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) RemoveRestaurant(ctx context.Context, userID, restaurantID objectid.ObjectID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM saved_items WHERE user_id=$1 AND item_id=$2 AND item_kind='Restaurant'`, userID.Hex(), restaurantID.Hex())
	return err
}

func (r *PostgresRepository) ListRecipes(ctx context.Context, userID objectid.ObjectID) ([]Recipe, error) {
	rows, err := r.pool.Query(ctx, `SELECT user_id, item_id, created_at FROM saved_items
		WHERE user_id=$1 AND item_kind='Recipe' ORDER BY created_at DESC, item_id DESC`, userID.Hex())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Recipe, 0)
	for rows.Next() {
		var user, recipe string
		var item Recipe
		if err := rows.Scan(&user, &recipe, &item.CreatedAt); err != nil {
			return nil, err
		}
		if err := assignIDs(user, recipe, &item.UserID, &item.RecipeID); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) RemoveRecipe(ctx context.Context, userID, recipeID objectid.ObjectID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM saved_items WHERE user_id=$1 AND item_id=$2 AND item_kind='Recipe'`, userID.Hex(), recipeID.Hex())
	return err
}

func assignIDs(userID, itemID string, user, item *objectid.ObjectID) error {
	var err error
	*user, err = objectid.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}
	*item, err = objectid.ObjectIDFromHex(itemID)
	return err
}

var _ Repository = (*PostgresRepository)(nil)
