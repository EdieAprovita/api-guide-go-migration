package user

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"os"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/postgres"
)

func TestPostgresRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_URL must target a disposable local database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	repo := NewPostgresRepository(pool)
	firstID := objectid.NewObjectID()
	inactiveID := objectid.NewObjectID()
	postID := objectid.NewObjectID()
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, "DELETE FROM posts WHERE id = $1", postID.Hex())
		_, _ = pool.Exec(cleanupCtx, "DELETE FROM users WHERE id = ANY($1)", []string{firstID.Hex(), inactiveID.Hex()})
	})

	now := time.Now().UTC().Truncate(time.Microsecond)
	first, err := repo.Create(ctx, User{
		ID: firstID, Username: "synthetic-user-p3", Email: "  P3@Example.Test ", Password: "bcrypt-hash",
		Role: "user", IsActive: true, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != firstID || first.Email != "p3@example.test" {
		t.Fatalf("created user = %+v", first)
	}
	if _, err := repo.FindByEmail(ctx, " P3@EXAMPLE.TEST "); err != nil {
		t.Fatalf("find by normalized email: %v", err)
	}
	if _, err := repo.FindByID(ctx, "invalid"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("malformed ID error = %v, want ErrNotFound", err)
	}
	if _, err := repo.Create(ctx, User{ID: objectid.NewObjectID(), Username: "different", Email: "P3@example.test", Password: "hash", Role: "user", IsActive: true, CreatedAt: now, UpdatedAt: now}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate email error = %v, want ErrConflict", err)
	}
	if _, err := repo.Create(ctx, User{ID: objectid.NewObjectID(), Username: first.Username, Email: "other-p3@example.test", Password: "hash", Role: "user", IsActive: true, CreatedAt: now, UpdatedAt: now}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate username error = %v, want ErrConflict", err)
	}

	username, firstName := "synthetic-user-updated", "First"
	updated, err := repo.UpdateProfile(ctx, firstID.Hex(), ProfileUpdate{Username: &username, FirstName: &firstName})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Username != username || updated.FirstName != firstName {
		t.Fatalf("updated profile = %+v", updated)
	}

	if _, err := repo.Create(ctx, User{ID: inactiveID, Username: "synthetic-inactive-p3", Email: "inactive-p3@example.test", Password: "hash", Role: "user", IsActive: false, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	inactiveUsername := "synthetic-inactive-updated"
	if _, err := repo.UpdateProfile(ctx, inactiveID.Hex(), ProfileUpdate{Username: &inactiveUsername}); !errors.Is(err, ErrInactive) {
		t.Fatalf("inactive profile update error = %v, want ErrInactive", err)
	}

	expires := time.Now().UTC().Add(time.Minute)
	matched, err := repo.SetPasswordReset(ctx, first.Email, "synthetic-reset-hash", expires)
	if err != nil || !matched {
		t.Fatalf("set reset token: matched=%t err=%v", matched, err)
	}
	if _, err := repo.FindByResetToken(ctx, "synthetic-reset-hash"); err != nil {
		t.Fatalf("find reset token: %v", err)
	}
	type consumeResult struct {
		id       string
		consumed bool
		err      error
	}
	results := make(chan consumeResult, 2)
	for i := 0; i < 2; i++ {
		go func() {
			id, consumed, err := repo.ConsumePasswordReset(ctx, "synthetic-reset-hash", "new-bcrypt-hash")
			results <- consumeResult{id: id, consumed: consumed, err: err}
		}()
	}
	consumedCount := 0
	for i := 0; i < 2; i++ {
		result := <-results
		if result.err != nil {
			t.Fatal(result.err)
		}
		if result.consumed {
			consumedCount++
			if result.id != firstID.Hex() {
				t.Fatalf("reset token returned user %s, want %s", result.id, firstID.Hex())
			}
		}
	}
	if consumedCount != 1 {
		t.Fatalf("concurrent reset token consumers succeeded %d times, want exactly once", consumedCount)
	}
	matched, err = repo.SetPasswordReset(ctx, first.Email, "synthetic-expired-reset-hash", time.Now().UTC().Add(-time.Second))
	if err != nil || !matched {
		t.Fatalf("set expired reset token: matched=%t err=%v", matched, err)
	}
	if _, err := repo.FindByResetToken(ctx, "synthetic-expired-reset-hash"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired reset token lookup error = %v, want ErrNotFound", err)
	}
	if _, consumed, err := repo.ConsumePasswordReset(ctx, "synthetic-expired-reset-hash", "unused-hash"); err != nil || consumed {
		t.Fatalf("expired reset token consumed=%t err=%v, want false", consumed, err)
	}
	matched, err = repo.SetPasswordReset(ctx, first.Email, "synthetic-unique-reset-hash", time.Now().UTC().Add(time.Minute))
	if err != nil || !matched {
		t.Fatalf("set unique reset token: matched=%t err=%v", matched, err)
	}
	if _, err := repo.SetPasswordReset(ctx, "inactive-p3@example.test", "synthetic-unique-reset-hash", time.Now().UTC().Add(time.Minute)); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate reset hash error = %v, want ErrConflict", err)
	}
	resetUser, err := repo.FindByResetToken(ctx, "synthetic-unique-reset-hash")
	if err != nil || resetUser.ID != firstID {
		t.Fatalf("duplicate reset hash points to user=%s err=%v, want original user", resetUser.ID.Hex(), err)
	}

	if _, err := pool.Exec(ctx, "INSERT INTO posts (id, user_id, text, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)", postID.Hex(), firstID.Hex(), "synthetic reference", now, now); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, firstID.Hex()); !errors.Is(err, ErrConflict) {
		t.Fatalf("referenced user deletion error = %v, want ErrConflict", err)
	}
	if err := repo.Delete(ctx, inactiveID.Hex()); err != nil {
		t.Fatalf("delete unreferenced user: %v", err)
	}
	if err := repo.Delete(ctx, inactiveID.Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete missing user error = %v, want ErrNotFound", err)
	}
	items, err := repo.List(ctx)
	if err != nil || len(items) == 0 {
		t.Fatalf("admin list: count=%d err=%v", len(items), err)
	}
}
