package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/moderation"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestReviewReportValidation(t *testing.T) {
	for _, reason := range []string{"spam", "harassment", "fake", "other"} {
		if !validReportReason(reason) {
			t.Errorf("valid reason rejected: %s", reason)
		}
	}
	for _, reason := range []string{"", "abuse", "SPAM"} {
		if validReportReason(reason) {
			t.Errorf("invalid reason accepted: %s", reason)
		}
	}
	for raw, want := range map[string]bool{"": true, "status=resolved&page=2&limit=10": true, "status=unknown": false, "page=0": false, "limit=101": false, "other=x": false, "page=1&page=2": false} {
		if got := validReportListQuery(mustParseQuery(t, raw)); got != want {
			t.Errorf("query %q valid=%t, want %t", raw, got, want)
		}
	}
}

type reportReviewRepository struct{ id string }

func (r reportReviewRepository) FindByID(context.Context, string) (review.Review, error) {
	return review.Review{ID: mustObjectID(r.id)}, nil
}
func (r reportReviewRepository) Ready(context.Context) error { return nil }

type reportModerationRepository struct {
	item      moderation.Report
	listCalls int
}

func (*reportModerationRepository) EnsureIndexes(context.Context) error { return nil }
func (r *reportModerationRepository) Create(_ context.Context, item moderation.Report) (moderation.Report, error) {
	if !r.item.ID.IsZero() {
		return moderation.Report{}, moderation.ErrDuplicate
	}
	item.ID, item.Status = bson.NewObjectID(), "open"
	r.item = item
	return item, nil
}
func (r *reportModerationRepository) List(_ context.Context, status string, _, _ int) ([]moderation.Report, int, error) {
	r.listCalls++
	if r.item.Status == status {
		return []moderation.Report{r.item}, 1, nil
	}
	return []moderation.Report{}, 0, nil
}
func (r *reportModerationRepository) Resolve(_ context.Context, id bson.ObjectID, resolution moderation.Resolution) (moderation.Report, error) {
	if r.item.ID != id {
		return moderation.Report{}, moderation.ErrNotFound
	}
	r.item.Status = resolution.Status
	r.item.History = append(r.item.History, resolution)
	return r.item, nil
}

func TestReviewReportHTTPFlowAndAdminPermission(t *testing.T) {
	userID, adminID, reviewID := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{
		userID.Hex():  {ID: userID, IsActive: true},
		adminID.Hex(): {ID: adminID, IsActive: true, IsAdmin: true},
	}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client", AccessTTL: time.Minute})
	repo := &reportModerationRepository{}
	handler := WithReviewReports(http.NotFoundHandler(), repo, reportReviewRepository{id: reviewID.Hex()}, users, service)
	userToken, _ := service.Issue(userID.Hex(), "user@example.com", "user")
	adminToken, _ := service.Issue(adminID.Hex(), "admin@example.com", "admin")
	request := func(method, path, token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	if got := request(http.MethodGet, reviewReportsPath, userToken, "").Code; got != http.StatusForbidden {
		t.Fatalf("non-admin list status=%d, want 403", got)
	}
	created := request(http.MethodPost, "/api/v1/reviews/"+reviewID.Hex()+"/reports", userToken, `{"reason":"spam","details":"test"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("report status=%d body=%s", created.Code, created.Body)
	}
	if got := request(http.MethodPost, "/api/v1/reviews/"+reviewID.Hex()+"/reports", userToken, `{"reason":"spam"}`).Code; got != http.StatusConflict {
		t.Fatalf("duplicate status=%d, want 409", got)
	}
	listed := request(http.MethodGet, reviewReportsPath, adminToken, "")
	if listed.Code != http.StatusOK {
		t.Fatalf("admin list status=%d body=%s", listed.Code, listed.Body)
	}
	var listBody struct {
		Data []moderation.Report `json:"data"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &listBody); err != nil || len(listBody.Data) != 1 {
		t.Fatalf("admin list body=%s err=%v", listed.Body, err)
	}
	resolved := request(http.MethodPatch, reviewReportsPath+"/"+repo.item.ID.Hex(), adminToken, `{"status":"resolved","note":"checked"}`)
	if resolved.Code != http.StatusOK || len(repo.item.History) != 1 {
		t.Fatalf("resolution status=%d history=%d body=%s", resolved.Code, len(repo.item.History), resolved.Body)
	}
}

func TestReviewReportHTTPFlowWithMongo(t *testing.T) {
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	database := "api_guide_review_http_test_" + bson.NewObjectID().Hex()
	defer client.Database(database).Drop(context.Background())
	reports := moderation.NewMongoRepositoryWithClient(client, database)
	if err := reports.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	userID, adminID, reviewID := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	users := &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}, adminID.Hex(): {ID: adminID, IsActive: true, IsAdmin: true}}}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client", AccessTTL: time.Minute})
	userToken, _ := service.Issue(userID.Hex(), "user@example.com", "user")
	adminToken, _ := service.Issue(adminID.Hex(), "admin@example.com", "admin")
	handler := WithReviewReports(http.NotFoundHandler(), reports, reportReviewRepository{id: reviewID.Hex()}, users, service)
	request := func(method, path, token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	created := request(http.MethodPost, "/api/v1/reviews/"+reviewID.Hex()+"/reports", userToken, `{"reason":"spam"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body)
	}
	if got := request(http.MethodPost, "/api/v1/reviews/"+reviewID.Hex()+"/reports", userToken, `{"reason":"spam"}`).Code; got != http.StatusConflict {
		t.Fatalf("duplicate status=%d, want 409", got)
	}
	listed := request(http.MethodGet, reviewReportsPath, adminToken, "")
	var body struct {
		Data []moderation.Report `json:"data"`
	}
	if listed.Code != http.StatusOK || json.Unmarshal(listed.Body.Bytes(), &body) != nil || len(body.Data) != 1 {
		t.Fatalf("list status=%d body=%s reports=%d", listed.Code, listed.Body, len(body.Data))
	}
	resolved := request(http.MethodPatch, reviewReportsPath+"/"+body.Data[0].ID.Hex(), adminToken, `{"status":"resolved","note":"checked"}`)
	if resolved.Code != http.StatusOK {
		t.Fatalf("resolve status=%d body=%s", resolved.Code, resolved.Body)
	}
	resolvedList := request(http.MethodGet, reviewReportsPath+"?status=resolved", adminToken, "")
	if json.Unmarshal(resolvedList.Body.Bytes(), &body) != nil || len(body.Data) != 1 || len(body.Data[0].History) != 1 {
		t.Fatalf("resolved history body=%s", resolvedList.Body)
	}
}

func mustObjectID(value string) bson.ObjectID {
	id, _ := bson.ObjectIDFromHex(value)
	return id
}

func mustParseQuery(t *testing.T, raw string) url.Values {
	t.Helper()
	query, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatal(err)
	}
	return query
}
