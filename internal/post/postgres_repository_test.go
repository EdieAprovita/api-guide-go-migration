package post

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/postgres"
	"github.com/eacm/api-guide-go-migration/internal/user"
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
	users := user.NewPostgresRepository(pool)
	ownerID, otherID := objectid.NewObjectID(), objectid.NewObjectID()
	now := time.Now().UTC().Truncate(time.Microsecond)
	for _, id := range []objectid.ObjectID{ownerID, otherID} {
		if _, err := users.Create(ctx, user.User{ID: id, Username: id.Hex(), Email: id.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	baselineAudit, err := NewPostgresRepository(pool).AuditOwnership(ctx, 1000)
	if err != nil {
		t.Fatal(err)
	}
	postID, ownerlessID := objectid.NewObjectID(), objectid.NewObjectID()
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		for _, id := range []objectid.ObjectID{postID, ownerlessID} {
			_, _ = pool.Exec(cleanupCtx, "DELETE FROM post_comments WHERE post_id = $1", id.Hex())
			_, _ = pool.Exec(cleanupCtx, "DELETE FROM post_likes WHERE post_id = $1", id.Hex())
			_, _ = pool.Exec(cleanupCtx, "DELETE FROM posts WHERE id = $1", id.Hex())
		}
		_, _ = pool.Exec(cleanupCtx, "DELETE FROM users WHERE id = ANY($1)", []string{ownerID.Hex(), otherID.Hex()})
	})

	owner := ownerID
	firstCommentID := objectid.NewObjectID()
	created, err := NewPostgresRepository(pool).Create(ctx, Post{
		ID: postID, Username: &owner, Text: "synthetic post", Name: "Owner", CreatedAt: now, UpdatedAt: now,
		Likes:    []Like{{Username: ownerID}, {}},
		Comments: []Comment{{ID: firstCommentID, Username: ownerID, Text: "first", Date: &now}, {ID: objectid.NewObjectID(), Text: "anonymous"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != postID {
		t.Fatalf("created post ID = %s, want %s", created.ID.Hex(), postID.Hex())
	}
	if len(created.Likes) != 2 || created.Likes[0].Username != ownerID || !created.Likes[1].Username.IsZero() || len(created.Comments) != 2 || created.Comments[0].Text != "first" || created.Comments[1].Text != "anonymous" {
		t.Fatalf("created post children/order differ: %+v", created)
	}
	if _, err := NewPostgresRepository(pool).Create(ctx, Post{ID: ownerlessID, Text: "legacy ownerless", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	listed, err := NewPostgresRepository(pool).List(ctx)
	if err != nil || len(listed) < 2 {
		t.Fatalf("list posts count=%d err=%v", len(listed), err)
	}
	loaded, err := NewPostgresRepository(pool).FindByID(ctx, postID.Hex())
	if err != nil || len(loaded.Likes) != 2 || len(loaded.Comments) != 2 {
		t.Fatalf("find post children=%+v err=%v", loaded, err)
	}

	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			_, err := NewPostgresRepository(pool).Like(ctx, postID.Hex(), otherID.Hex())
			results <- err
		}()
	}
	var likeSuccess, alreadyLiked int
	for i := 0; i < 2; i++ {
		err := <-results
		switch {
		case err == nil:
			likeSuccess++
		case errors.Is(err, ErrAlreadyLiked):
			alreadyLiked++
		default:
			t.Fatalf("concurrent like error = %v", err)
		}
	}
	if likeSuccess != 1 || alreadyLiked != 1 {
		t.Fatalf("concurrent like results success=%d already=%d", likeSuccess, alreadyLiked)
	}
	if _, err := NewPostgresRepository(pool).Like(ctx, postID.Hex(), otherID.Hex()); !errors.Is(err, ErrAlreadyLiked) {
		t.Fatalf("duplicate like error=%v, want ErrAlreadyLiked", err)
	}
	likes, err := NewPostgresRepository(pool).Unlike(ctx, postID.Hex(), ownerID.Hex())
	if err != nil || len(likes) != 2 || likes[0].Username != (objectid.ObjectID{}) || likes[1].Username != otherID {
		t.Fatalf("unlike remaining=%+v err=%v", likes, err)
	}
	if _, err := NewPostgresRepository(pool).Unlike(ctx, postID.Hex(), ownerID.Hex()); !errors.Is(err, ErrNotLiked) {
		t.Fatalf("missing unlike error=%v, want ErrNotLiked", err)
	}

	comments, err := NewPostgresRepository(pool).Comment(ctx, postID.Hex(), otherID.Hex(), Comment{Text: " appended ", Name: "Other"})
	if err != nil || len(comments) != 3 || comments[2].Text != "appended" || comments[2].Username != otherID {
		t.Fatalf("comment result=%+v err=%v", comments, err)
	}
	newText := "updated post"
	updated, err := NewPostgresRepository(pool).Update(ctx, postID.Hex(), ownerID.Hex(), UpdatePatch{Text: &newText})
	if err != nil || updated.Text != newText {
		t.Fatalf("update post=%+v err=%v", updated, err)
	}
	if _, err := NewPostgresRepository(pool).Update(ctx, postID.Hex(), otherID.Hex(), UpdatePatch{Text: &newText}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-owner update error=%v, want ErrForbidden", err)
	}
	if _, err := NewPostgresRepository(pool).Delete(ctx, postID.Hex(), otherID.Hex()); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-owner delete error=%v, want ErrForbidden", err)
	}
	deleted, err := NewPostgresRepository(pool).Delete(ctx, postID.Hex(), ownerID.Hex())
	if err != nil || deleted.ID != postID || len(deleted.Comments) != 3 {
		t.Fatalf("delete post=%+v err=%v", deleted, err)
	}
	if _, err := NewPostgresRepository(pool).FindByID(ctx, postID.Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted post lookup error=%v, want ErrNotFound", err)
	}
	audit, err := NewPostgresRepository(pool).AuditOwnership(ctx, 1000)
	if err != nil || audit.Scanned != baselineAudit.Scanned+1 || audit.Owned != baselineAudit.Owned || audit.MissingOwner != baselineAudit.MissingOwner+1 || !slices.Contains(audit.SampleIDs, ownerlessID.Hex()) {
		var remaining []string
		rows, queryErr := pool.Query(ctx, "SELECT id FROM posts ORDER BY id")
		if queryErr == nil {
			for rows.Next() {
				var id string
				if rows.Scan(&id) == nil {
					remaining = append(remaining, id)
				}
			}
			rows.Close()
		}
		t.Fatalf("ownership audit=%+v baseline=%+v remaining=%v postID=%s ownerlessID=%s queryErr=%v err=%v", audit, baselineAudit, remaining, postID.Hex(), ownerlessID.Hex(), queryErr, err)
	}
}
