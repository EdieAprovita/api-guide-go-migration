package recipe

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"os"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/postgres"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

func TestPostgresRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_URL must target disposable local database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ownerID, itemID := objectid.NewObjectID(), objectid.NewObjectID()
	users := user.NewPostgresRepository(pool)
	if _, err := users.Create(ctx, user.User{ID: ownerID, Username: ownerID.Hex(), Email: ownerID.Hex() + "@example.test", Password: "synthetic-hash", IsActive: true}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM recipes WHERE item_id=$1`, itemID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id=$1`, itemID.Hex())
		_, _ = pool.Exec(ctx, `DELETE FROM catalog_items WHERE id=$1`, itemID.Hex())
		_ = users.Delete(ctx, ownerID.Hex())
	})
	repo := NewPostgresRepository(pool)
	uniqueTitle := "Sopa sintética " + itemID.Hex()
	created, err := repo.Create(ctx, Recipe{ID: itemID, Author: ownerID, Title: uniqueTitle, Description: "Prueba", Instructions: "Mezclar", Ingredients: []string{" agua ", "sal"}, TypeDish: "Sopa", CookingTime: 25, Difficulty: "Fácil", Budget: "bajo"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Title != uniqueTitle || len(created.Ingredients) != 2 || created.Ingredients[0] != "agua" || created.CookingTime != 25 || created.Reviews == nil {
		t.Fatalf("created recipe=%+v", created)
	}
	if _, err = repo.Create(ctx, Recipe{ID: objectid.NewObjectID(), Author: ownerID, Title: uniqueTitle, Description: "d", Instructions: "i"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate title error=%v, want ErrConflict", err)
	}
	newTitle, newIngredient := "Receta actualizada", "limón"
	updated, err := repo.Update(ctx, itemID.Hex(), UpdatePatch{Title: &newTitle, Ingredients: &[]string{" arroz ", "", newIngredient}})
	if err != nil || updated.Title != newTitle || len(updated.Ingredients) != 2 || updated.Ingredients[0] != "arroz" {
		t.Fatalf("updated recipe=%+v err=%v", updated, err)
	}
	listed, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, v := range listed {
		if v.ID == itemID {
			found = true
		}
	}
	if !found {
		t.Fatalf("created recipe absent from list: %+v", listed)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO saved_items (user_id, item_id, item_kind, created_at) VALUES ($1, $2, 'Recipe', $3)`, ownerID.Hex(), itemID.Hex(), time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Delete(ctx, itemID.Hex()); !errors.Is(err, ErrConflict) {
		t.Fatalf("delete with saved item error=%v, want ErrConflict", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM saved_items WHERE user_id=$1 AND item_id=$2`, ownerID.Hex(), itemID.Hex()); err != nil {
		t.Fatal(err)
	}
	deleted, err := repo.Delete(ctx, itemID.Hex())
	if err != nil || deleted.ID != itemID {
		t.Fatalf("delete=%+v err=%v", deleted, err)
	}
	if _, err = repo.FindByID(ctx, itemID.Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted lookup error=%v", err)
	}
}
