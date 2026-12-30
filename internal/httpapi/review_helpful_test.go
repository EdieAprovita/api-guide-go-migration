package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type helpfulReviewRepository struct {
	item        review.Review
	addErr      error
	removeErr   error
	addedUser   objectid.ObjectID
	removedUser objectid.ObjectID
}

type fakeReviewCacheInvalidator struct {
	called bool
	err    error
}

func (f *fakeReviewCacheInvalidator) InvalidateReviewEntity(context.Context, string, string, string) error {
	f.called = true
	return f.err
}

func (f *helpfulReviewRepository) FindByID(_ context.Context, _ string) (review.Review, error) {
	if f.item.ID.IsZero() {
		return review.Review{}, review.ErrNotFound
	}
	return f.item, nil
}
func (f *helpfulReviewRepository) Ready(context.Context) error { return nil }
func (f *helpfulReviewRepository) AddHelpful(_ context.Context, _ string, userID string) (review.Review, error) {
	if f.addErr != nil {
		return review.Review{}, f.addErr
	}
	id, _ := objectid.ObjectIDFromHex(userID)
	f.addedUser = id
	f.item.HelpfulVotes = append(f.item.HelpfulVotes, id)
	f.item.HelpfulCount = len(f.item.HelpfulVotes)
	return f.item, nil
}
func (f *helpfulReviewRepository) RemoveHelpful(_ context.Context, _ string, userID string) (review.Review, error) {
	if f.removeErr != nil {
		return review.Review{}, f.removeErr
	}
	id, _ := objectid.ObjectIDFromHex(userID)
	f.removedUser = id
	return f.item, nil
}

func helpfulHandler(repo *helpfulReviewRepository, userID objectid.ObjectID, users ...user.Repository) http.Handler {
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	var userRepo user.Repository = &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}
	if len(users) > 0 {
		userRepo = users[0]
	}
	return NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, repo, userRepo, service)
}

func helpfulToken(t *testing.T, userID objectid.ObjectID) string {
	t.Helper()
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	token, err := service.Issue(userID.Hex(), "user@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestMarkReviewHelpfulUsesJWTUser(t *testing.T) {
	reviewID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	repo := &helpfulReviewRepository{item: review.Review{ID: reviewID, HelpfulVotes: []objectid.ObjectID{}}}
	h := helpfulHandler(repo, userID)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/reviews/"+reviewID.Hex()+"/helpful", nil)
	request.Header.Set("Authorization", "Bearer "+helpfulToken(t, userID))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if repo.addedUser != userID || repo.item.HelpfulCount != 1 {
		t.Fatalf("unexpected vote state: %+v", repo.item)
	}
}

func TestHelpfulRejectsInvalidIDAndDuplicate(t *testing.T) {
	userID := objectid.NewObjectID()
	for _, test := range []struct {
		path string
		err  error
		want int
	}{
		{path: "/api/v1/reviews/nope/helpful", want: http.StatusBadRequest},
		{path: "/api/v1/reviews/" + objectid.NewObjectID().Hex() + "/helpful", err: review.ErrAlreadyHelpful, want: http.StatusConflict},
	} {
		t.Run(test.path, func(t *testing.T) {
			repo := &helpfulReviewRepository{item: review.Review{ID: objectid.NewObjectID()}, addErr: test.err}
			h := helpfulHandler(repo, userID)
			request := httptest.NewRequest(http.MethodPost, test.path, nil)
			request.Header.Set("Authorization", "Bearer "+helpfulToken(t, userID))
			response := httptest.NewRecorder()
			h.ServeHTTP(response, request)
			if response.Code != test.want {
				t.Fatalf("status = %d, want %d", response.Code, test.want)
			}
		})
	}
}

func TestRemoveHelpfulMapsMissingVote(t *testing.T) {
	reviewID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	repo := &helpfulReviewRepository{item: review.Review{ID: reviewID}, removeErr: review.ErrHelpfulNotFound}
	h := helpfulHandler(repo, userID)
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/reviews/"+reviewID.Hex()+"/helpful", nil)
	request.Header.Set("Authorization", "Bearer "+helpfulToken(t, userID))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestHelpfulRejectsMissingAndInactiveUsers(t *testing.T) {
	reviewID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	for _, test := range []struct {
		name  string
		users user.Repository
	}{
		{"missing", &fakeUserRepository{users: map[string]user.User{}}},
		{"inactive", &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: false}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &helpfulReviewRepository{item: review.Review{ID: reviewID}}
			h := helpfulHandler(repo, userID, test.users)
			request := httptest.NewRequest(http.MethodPost, "/api/v1/reviews/"+reviewID.Hex()+"/helpful", nil)
			request.Header.Set("Authorization", "Bearer "+helpfulToken(t, userID))
			response := httptest.NewRecorder()
			h.ServeHTTP(response, request)
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
			}
		})
	}
}

func TestHelpfulKeepsConsistentLegacyCount(t *testing.T) {
	reviewID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	repo := &helpfulReviewRepository{item: review.Review{ID: reviewID, HelpfulCount: 2, HelpfulVotes: []objectid.ObjectID{objectid.NewObjectID(), objectid.NewObjectID()}}}
	h := helpfulHandler(repo, userID)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/reviews/"+reviewID.Hex()+"/helpful", nil)
	request.Header.Set("Authorization", "Bearer "+helpfulToken(t, userID))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK || repo.item.HelpfulCount != 3 || len(repo.item.HelpfulVotes) != 3 {
		t.Fatalf("inconsistent vote state: status=%d item=%+v", response.Code, repo.item)
	}
}

func TestHelpfulCacheFailureDoesNotFailVote(t *testing.T) {
	reviewID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	repo := &helpfulReviewRepository{item: review.Review{ID: reviewID, Entity: objectid.NewObjectID()}}
	cache := &fakeReviewCacheInvalidator{err: errors.New("redis unavailable")}
	service := auth.NewService(auth.Config{Secret: "test-secret", Issuer: "vegan-guide-api", Audience: "vegan-guide-client"})
	h := NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, repo, &fakeUserRepository{users: map[string]user.User{userID.Hex(): {ID: userID, IsActive: true}}}, service, cache)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/reviews/"+reviewID.Hex()+"/helpful", nil)
	request.Header.Set("Authorization", "Bearer "+helpfulToken(t, userID))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !cache.called {
		t.Fatalf("status=%d cacheCalled=%v, want 200 and true", response.Code, cache.called)
	}
}

func TestHelpfulAcceptsCookieAuth(t *testing.T) {
	reviewID, userID := objectid.NewObjectID(), objectid.NewObjectID()
	repo := &helpfulReviewRepository{item: review.Review{ID: reviewID}}
	h := helpfulHandler(repo, userID)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/reviews/"+reviewID.Hex()+"/helpful", strings.NewReader(""))
	request.AddCookie(&http.Cookie{Name: "jwt", Value: helpfulToken(t, userID)})
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}
