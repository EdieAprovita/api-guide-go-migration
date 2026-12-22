package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

type handlerTokenStore struct{ values map[string]string }

func (s *handlerTokenStore) Set(_ context.Context, key, value string, _ time.Duration) error {
	if s.values == nil {
		s.values = map[string]string{}
	}
	s.values[key] = value
	return nil
}
func (s *handlerTokenStore) Get(_ context.Context, key string) (string, error) {
	value, ok := s.values[key]
	if !ok {
		return "", auth.ErrStoreNotFound
	}
	return value, nil
}
func (s *handlerTokenStore) Delete(_ context.Context, key string) error {
	delete(s.values, key)
	return nil
}

func advancedAuthHandler() (http.Handler, *auth.Service) {
	store := &handlerTokenStore{}
	service := auth.NewService(auth.Config{Secret: "access", RefreshSecret: "refresh", Issuer: "vegan-guide-api", Audience: "vegan-guide-client", AccessTTL: time.Minute, RefreshTTL: time.Hour}, store)
	return NewHandlerWithCatalogAndReviewAndAuth(fakeRepository{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, &fakeUserRepository{users: map[string]user.User{}}, service), service
}

func TestRefreshTokenEndpointRotatesToken(t *testing.T) {
	h, service := advancedAuthHandler()
	pair, err := service.IssuePair(context.Background(), "user-1", "u@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh-token", strings.NewReader(`{"refreshToken":"`+pair.RefreshToken+`"}`))
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var body struct {
		Data auth.TokenPair `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Data.RefreshToken == "" || body.Data.RefreshToken == pair.RefreshToken {
		t.Fatalf("unexpected rotated pair: %+v", body.Data)
	}
}

func TestLogoutRejectsTokenAfterBlacklisting(t *testing.T) {
	h, service := advancedAuthHandler()
	pair, err := service.IssuePair(context.Background(), "user-1", "u@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	request.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("logout status = %d, body = %s", response.Code, response.Body.String())
	}
	profile := httptest.NewRecorder()
	profileRequest := httptest.NewRequest(http.MethodGet, "/api/v1/users/profile", nil)
	profileRequest.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	h.ServeHTTP(profile, profileRequest)
	if profile.Code != http.StatusUnauthorized {
		t.Fatalf("profile status after logout = %d, want 401", profile.Code)
	}
}

func TestRevokeAllTokensRejectsExistingAccessToken(t *testing.T) {
	h, service := advancedAuthHandler()
	pair, err := service.IssuePair(context.Background(), "user-1", "u@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/revoke-all-tokens", nil)
	request.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("revoke status = %d, body = %s", response.Code, response.Body.String())
	}
	profile := httptest.NewRecorder()
	profileRequest := httptest.NewRequest(http.MethodGet, "/api/v1/users/profile", nil)
	profileRequest.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	h.ServeHTTP(profile, profileRequest)
	if profile.Code != http.StatusUnauthorized {
		t.Fatalf("profile status after revoke-all = %d, want 401", profile.Code)
	}
}
