package recipe

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}
func (r *PostgresRepository) Ready(ctx context.Context) error { return r.pool.Ping(ctx) }

const postgresRecipeSelect = `SELECT ci.id,ci.author_id,r.title,r.description,r.instructions,r.ingredients,r.type_dish,r.image,r.cooking_time,r.difficulty,r.budget,ci.rating::double precision,ci.num_reviews,ci.created_at,ci.updated_at,COALESCE(ARRAY(SELECT rv.id FROM reviews rv WHERE rv.entity_type='Recipe' AND rv.entity_id=ci.id ORDER BY rv.created_at DESC,rv.id DESC),ARRAY[]::text[]) FROM catalog_items ci JOIN recipes r ON r.item_id=ci.id WHERE ci.id=$1 AND ci.kind='Recipe'`

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Recipe, error) {
	id, err := recipeID(id)
	if err != nil {
		return Recipe{}, ErrNotFound
	}
	item, err := scanRecipe(r.pool.QueryRow(ctx, postgresRecipeSelect, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Recipe{}, ErrNotFound
	}
	return item, err
}
func (r *PostgresRepository) List(ctx context.Context) ([]Recipe, error) {
	rows, err := r.pool.Query(ctx, `SELECT ci.id FROM catalog_items ci JOIN recipes r ON r.item_id=ci.id WHERE ci.kind='Recipe' ORDER BY ci.created_at DESC,ci.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	items := make([]Recipe, 0, len(ids))
	for _, id := range ids {
		item, err := scanRecipe(r.pool.QueryRow(ctx, postgresRecipeSelect, id))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
func (r *PostgresRepository) Create(ctx context.Context, item Recipe) (Recipe, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	if item.Author.IsZero() {
		return Recipe{}, ErrConflict
	}
	if item.CookingTime < 0 {
		return Recipe{}, errors.New("invalid recipe cooking time")
	}
	now := time.Now().UTC()
	items := trimRecipeStrings(item.Ingredients)
	if items == nil {
		items = []string{}
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Recipe{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `INSERT INTO catalog_items(id,kind,author_id,rating,num_reviews,created_at,updated_at) VALUES($1,'Recipe',$2,$3,$4,$5,$5)`, item.ID.Hex(), item.Author.Hex(), item.Rating, item.NumReviews, now)
	if err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO recipes(item_id,title,description,instructions,ingredients,type_dish,image,cooking_time,difficulty,budget) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, item.ID.Hex(), strings.TrimSpace(item.Title), strings.TrimSpace(item.Description), strings.TrimSpace(item.Instructions), items, recipeOptional(item.TypeDish), recipeOptional(item.Image), item.CookingTime, recipeOptional(item.Difficulty), recipeOptional(item.Budget))
	if err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO catalog_review_entity_types(item_id,catalog_kind,entity_type) VALUES($1,'Recipe','Recipe')`, item.ID.Hex()); err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	return r.FindByID(ctx, item.ID.Hex())
}
func (r *PostgresRepository) Update(ctx context.Context, id string, p UpdatePatch) (Recipe, error) {
	id, err := recipeID(id)
	if err != nil {
		return Recipe{}, ErrNotFound
	}
	if p.CookingTime != nil && *p.CookingTime < 0 {
		return Recipe{}, errors.New("invalid recipe cooking time")
	}
	var ingredients any
	if p.Ingredients != nil {
		ingredients = trimRecipeStrings(*p.Ingredients)
		if ingredients == nil {
			ingredients = []string{}
		}
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Recipe{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := tx.Exec(ctx, `UPDATE catalog_items SET updated_at=$2 WHERE id=$1 AND kind='Recipe'`, id, time.Now().UTC())
	if err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	if result.RowsAffected() == 0 {
		return Recipe{}, ErrNotFound
	}
	_, err = tx.Exec(ctx, `UPDATE recipes SET title=CASE WHEN $2 THEN btrim($3) ELSE title END,description=CASE WHEN $4 THEN btrim($5) ELSE description END,instructions=CASE WHEN $6 THEN btrim($7) ELSE instructions END,ingredients=CASE WHEN $8 THEN $9::text[] ELSE ingredients END,type_dish=CASE WHEN $10 THEN NULLIF(btrim($11),'') ELSE type_dish END,image=CASE WHEN $12 THEN NULLIF(btrim($13),'') ELSE image END,cooking_time=CASE WHEN $14 THEN $15 ELSE cooking_time END,difficulty=CASE WHEN $16 THEN NULLIF(btrim($17),'') ELSE difficulty END,budget=CASE WHEN $18 THEN NULLIF(btrim($19),'') ELSE budget END WHERE item_id=$1`, id, p.Title != nil, recipeString(p.Title), p.Description != nil, recipeString(p.Description), p.Instructions != nil, recipeString(p.Instructions), p.Ingredients != nil, ingredients, p.TypeDish != nil, recipeString(p.TypeDish), p.Image != nil, recipeString(p.Image), p.CookingTime != nil, recipeInt(p.CookingTime), p.Difficulty != nil, recipeString(p.Difficulty), p.Budget != nil, recipeString(p.Budget))
	if err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	return r.FindByID(ctx, id)
}
func (r *PostgresRepository) Delete(ctx context.Context, id string) (Recipe, error) {
	id, err := recipeID(id)
	if err != nil {
		return Recipe{}, ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Recipe{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := scanRecipe(tx.QueryRow(ctx, postgresRecipeSelect+` FOR UPDATE OF ci,r`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Recipe{}, ErrNotFound
	}
	if err != nil {
		return Recipe{}, err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM recipes WHERE item_id=$1`, id); err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id=$1`, id); err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM catalog_items WHERE id=$1`, id); err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return Recipe{}, mapRecipeError(err)
	}
	return item, nil
}

type recipeScanner interface{ Scan(...any) error }

func scanRecipe(row recipeScanner) (Recipe, error) {
	var v Recipe
	var id, author string
	var dish, image, difficulty, budget *string
	var reviewIDs []string
	err := row.Scan(&id, &author, &v.Title, &v.Description, &v.Instructions, &v.Ingredients, &dish, &image, &v.CookingTime, &difficulty, &budget, &v.Rating, &v.NumReviews, &v.CreatedAt, &v.UpdatedAt, &reviewIDs)
	if err != nil {
		return Recipe{}, err
	}
	v.ID, _ = objectid.ObjectIDFromHex(id)
	v.Author, _ = objectid.ObjectIDFromHex(author)
	v.TypeDish = recipeVal(dish)
	v.Image = recipeVal(image)
	v.Difficulty = recipeVal(difficulty)
	v.Budget = recipeVal(budget)
	if v.Ingredients == nil {
		v.Ingredients = []string{}
	}
	v.Reviews = make([]objectid.ObjectID, 0, len(reviewIDs))
	for _, rid := range reviewIDs {
		oid, e := objectid.ObjectIDFromHex(rid)
		if e != nil {
			return Recipe{}, e
		}
		v.Reviews = append(v.Reviews, oid)
	}
	return v, nil
}
func recipeID(id string) (string, error) {
	oid, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return "", err
	}
	return oid.Hex(), nil
}
func recipeVal(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
func recipeString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
func recipeInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}
func recipeOptional(v string) any {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return v
}
func trimRecipeStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
func mapRecipeError(err error) error {
	var pe *pgconn.PgError
	if errors.As(err, &pe) && (pe.Code == "23505" || pe.Code == "23503") {
		return ErrConflict
	}
	return err
}

var _ Repository = (*PostgresRepository)(nil)
var _ Lister = (*PostgresRepository)(nil)
var _ Creator = (*PostgresRepository)(nil)
var _ Updater = (*PostgresRepository)(nil)
var _ Deleter = (*PostgresRepository)(nil)
