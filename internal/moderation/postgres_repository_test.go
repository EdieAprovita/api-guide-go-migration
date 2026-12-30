package moderation

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"os"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/postgres"
	"github.com/eacm/api-guide-go-migration/internal/review"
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

	reporterID, secondReporterID, adminID, ownerID := objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID(), objectid.NewObjectID()
	businessID, reviewID := objectid.NewObjectID(), objectid.NewObjectID()
	firstID, secondID := objectid.NewObjectID(), objectid.NewObjectID()
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM review_report_history WHERE report_id=ANY($1)`, []string{firstID.Hex(), secondID.Hex()})
		_, _ = pool.Exec(context.Background(), `DELETE FROM review_reports WHERE id=ANY($1)`, []string{firstID.Hex(), secondID.Hex()})
		_, _ = pool.Exec(context.Background(), `DELETE FROM reviews WHERE id=$1`, reviewID.Hex())
		_, _ = pool.Exec(context.Background(), `DELETE FROM businesses WHERE item_id=$1`, businessID.Hex())
		_, _ = pool.Exec(context.Background(), `DELETE FROM catalog_review_entity_types WHERE item_id=$1`, businessID.Hex())
		_, _ = pool.Exec(context.Background(), `DELETE FROM catalog_items WHERE id=$1`, businessID.Hex())
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=ANY($1)`, []string{reporterID.Hex(), secondReporterID.Hex(), adminID.Hex(), ownerID.Hex()})
	})

	users := user.NewPostgresRepository(pool)
	for _, id := range []objectid.ObjectID{reporterID, secondReporterID, adminID, ownerID} {
		if _, err := users.Create(ctx, user.User{ID: id, Username: id.Hex(), Email: id.Hex() + "@example.test", Password: "synthetic-hash", Role: "user", IsActive: true}); err != nil {
			t.Fatal(err)
		}
	}
	businessRepo := business.NewPostgresRepository(pool)
	if _, err := businessRepo.Create(ctx, business.Business{ID: businessID, Author: ownerID, NamePlace: "Moderation fixture " + businessID.Hex(), Address: "Synthetic", TypeBusiness: "restaurant"}); err != nil {
		t.Fatal(err)
	}
	reviewRepo := review.NewPostgresRepository(pool)
	if _, err := reviewRepo.Create(ctx, review.Review{ID: reviewID, Author: ownerID, Entity: businessID, EntityType: "Business", Rating: 4, Title: "Test", Content: "Synthetic moderation target"}); err != nil {
		t.Fatal(err)
	}

	repo := NewPostgresRepository(pool)
	created, err := repo.Create(ctx, Report{ID: firstID, ReviewID: reviewID, ReporterID: reporterID, Reason: "spam", Details: "synthetic first report"})
	if err != nil || created.Status != "open" || len(created.History) != 0 || created.Details != "synthetic first report" {
		t.Fatalf("created report = %+v, err=%v", created, err)
	}
	second, err := repo.Create(ctx, Report{ID: secondID, ReviewID: reviewID, ReporterID: secondReporterID, Reason: "abuse", Details: "synthetic second report"})
	if err != nil || second.Status != "open" {
		t.Fatalf("second report = %+v, err=%v", second, err)
	}
	if _, err := repo.Create(ctx, Report{ID: objectid.NewObjectID(), ReviewID: reviewID, ReporterID: reporterID, Reason: "spam"}); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate report error = %v, want ErrDuplicate", err)
	}
	if _, err := repo.Create(ctx, Report{ReviewID: objectid.NewObjectID(), ReporterID: reporterID, Reason: "spam"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing review error = %v, want ErrNotFound", err)
	}
	if _, err := repo.Create(ctx, Report{ReviewID: reviewID, ReporterID: objectid.NewObjectID(), Reason: "spam"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing reporter error = %v, want ErrNotFound", err)
	}

	older, newer := time.Now().UTC().Add(-time.Hour), time.Now().UTC()
	if _, err := pool.Exec(ctx, `UPDATE review_reports SET created_at=CASE id WHEN $1 THEN $2::timestamptz ELSE $3::timestamptz END`, firstID.Hex(), older, newer); err != nil {
		t.Fatal(err)
	}
	page, total, err := repo.List(ctx, "open", 1, 1)
	if err != nil || total != 2 || len(page) != 1 || page[0].ID != secondID {
		t.Fatalf("first open report page = %+v, total=%d, err=%v", page, total, err)
	}
	page, total, err = repo.List(ctx, "open", 2, 1)
	if err != nil || total != 2 || len(page) != 1 || page[0].ID != firstID {
		t.Fatalf("second open report page = %+v, total=%d, err=%v", page, total, err)
	}

	resolution := Resolution{Status: "resolved", AdminID: objectid.NewObjectID(), Note: "synthetic failure must roll back", At: time.Now().UTC().Truncate(time.Microsecond)}
	if _, err := repo.Resolve(ctx, firstID, resolution); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing admin error = %v, want ErrNotFound", err)
	}
	openReports, total, err := repo.List(ctx, "open", 1, 10)
	if err != nil || total != 2 || len(openReports) != 2 {
		t.Fatalf("failed resolution was not rolled back: reports=%+v total=%d err=%v", openReports, total, err)
	}

	resolution.AdminID, resolution.Note = adminID, "reviewed synthetic report"
	resolved, err := repo.Resolve(ctx, firstID, resolution)
	if err != nil || resolved.Status != "resolved" || len(resolved.History) != 1 || !sameResolution(resolved.History[0], resolution) {
		t.Fatalf("resolved report = %+v, err=%v", resolved, err)
	}
	resolvedReports, total, err := repo.List(ctx, "resolved", 1, 10)
	if err != nil || total != 1 || len(resolvedReports) != 1 || resolvedReports[0].ID != firstID || len(resolvedReports[0].History) != 1 || !sameResolution(resolvedReports[0].History[0], resolution) {
		t.Fatalf("resolved reports = %+v, total=%d, err=%v", resolvedReports, total, err)
	}
	if _, err := repo.Resolve(ctx, objectid.NewObjectID(), resolution); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing report resolution error = %v, want ErrNotFound", err)
	}
}

func sameResolution(left, right Resolution) bool {
	return left.Status == right.Status && left.AdminID == right.AdminID && left.Note == right.Note && left.At.Equal(right.At)
}
