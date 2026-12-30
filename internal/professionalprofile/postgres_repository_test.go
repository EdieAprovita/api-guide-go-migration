package professionalprofile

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
	if err := postgres.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	ownerID, otherOwnerID, profileID, duplicateID := objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID()
	users := user.NewPostgresRepository(pool)
	repo := NewPostgresRepository(pool)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM professional_profiles WHERE id=ANY($1)`, []string{profileID.Hex(), duplicateID.Hex()})
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=ANY($1)`, []string{ownerID.Hex(), otherOwnerID.Hex()})
	})
	for _, id := range []objectid.ObjectID{ownerID, otherOwnerID} {
		if _, err := users.Create(ctx, user.User{ID: id, Username: id.Hex(), Email: id.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Ready(ctx); err != nil {
		t.Fatal(err)
	}

	start := time.Now().UTC().Truncate(time.Microsecond)
	profile := ProfessionalProfile{
		ID: profileID, User: ownerID, Date: start,
		Contact:    []Contact{{Phone: 5551234, Email: "profile@example.test"}},
		Skills:     []Skill{{Skill: "Derecho fiscal", Company: "Estudio sintético", From: start, Current: true}},
		Experience: []Experience{{Title: "Abogada", Company: "Estudio sintético", From: start, Current: true}},
		Education:  []Education{{School: "Universidad sintética", Degree: "Licenciatura", FieldOfStudy: "Derecho", From: start, Current: true}},
		Social:     []Social{{YouTube: "https://example.test/youtube", Facebook: "https://example.test/facebook", Twitter: "https://example.test/twitter", Instagram: "https://example.test/instagram", LinkedIn: "https://example.test/linkedin"}},
		Reviews:    []objectid.ObjectID{objectid.NewObjectID()}, Rating: 4.5, NumReviews: 1,
	}
	created, err := repo.Create(ctx, profile)
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != profileID || created.User != ownerID || len(created.Contact) != 1 || len(created.Skills) != 1 || len(created.Experience) != 1 || len(created.Education) != 1 || len(created.Social) != 1 || created.Social[0].Twitter != profile.Social[0].Twitter || created.Date.IsZero() || created.Rating != 4.5 || created.NumReviews != 1 || len(created.Reviews) != 1 {
		t.Fatalf("created profile = %+v", created)
	}
	second, err := repo.Create(ctx, ProfessionalProfile{ID: duplicateID, User: ownerID})
	if err != nil || second.ID != duplicateID || second.User != ownerID {
		t.Fatalf("second profile for the same user = %+v, err=%v", second, err)
	}
	if _, err := repo.Create(ctx, ProfessionalProfile{ID: objectid.NewObjectID(), User: objectid.NewObjectID()}); err == nil {
		t.Fatal("profile with missing user should fail")
	}

	newContact := []Contact{{Phone: 5554321, Email: "updated@example.test"}}
	newSocial := []Social{{YouTube: "https://example.test/new-video", LinkedIn: "https://example.test/new-linkedin"}}
	newDate := start.Add(24 * time.Hour)
	updated, err := repo.Update(ctx, profileID.Hex(), ownerID.Hex(), UpdatePatch{Contact: &newContact, Social: &newSocial, Date: &newDate})
	if err != nil || len(updated.Contact) != 1 || updated.Contact[0].Email != newContact[0].Email || len(updated.Social) != 1 || updated.Social[0].LinkedIn != newSocial[0].LinkedIn || !updated.Date.Equal(newDate) {
		t.Fatalf("updated profile = %+v, err=%v", updated, err)
	}
	if _, err := repo.Update(ctx, profileID.Hex(), otherOwnerID.Hex(), UpdatePatch{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update by another owner error = %v, want ErrNotFound", err)
	}

	listed, err := repo.List(ctx)
	if err != nil || len(listed) != 2 {
		t.Fatalf("listed profiles = %+v, err=%v", listed, err)
	}
	found := map[objectid.ObjectID]bool{}
	for _, item := range listed {
		found[item.ID] = true
	}
	if !found[profileID] || !found[duplicateID] {
		t.Fatalf("listed profiles missing IDs: %+v", listed)
	}
	secondDeleted, err := repo.Delete(ctx, duplicateID.Hex())
	if err != nil || secondDeleted.ID != duplicateID {
		t.Fatalf("delete second profile = %+v, err=%v", secondDeleted, err)
	}
	deleted, err := repo.Delete(ctx, profileID.Hex())
	if err != nil || deleted.ID != profileID || deleted.User != ownerID {
		t.Fatalf("deleted profile = %+v, err=%v", deleted, err)
	}
	if _, err := repo.FindByID(ctx, profileID.Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("find deleted profile error = %v, want ErrNotFound", err)
	}
	if _, err := repo.Delete(ctx, profileID.Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete missing profile error = %v, want ErrNotFound", err)
	}
}
