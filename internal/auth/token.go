package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	ErrNotConfigured = errors.New("authentication is not configured")
	ErrInvalidToken  = errors.New("invalid or expired token")
	ErrStoreNotFound = errors.New("token not found")
)

type Config struct {
	Secret        string
	Issuer        string
	Audience      string
	AccessTTL     time.Duration
	RefreshSecret string
	RefreshTTL    time.Duration
}

type Store interface {
	Set(context.Context, string, string, time.Duration) error
	Get(context.Context, string) (string, error)
	Delete(context.Context, string) error
}

type Service struct {
	config Config
	store  Store
}

type Claims struct {
	UserID         string `json:"userId"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	Issuer         string `json:"iss"`
	Audience       string `json:"aud"`
	IssuedAt       int64  `json:"iat"`
	ExpiresAt      int64  `json:"exp"`
	JTI            string `json:"jti,omitempty"`
	Type           string `json:"type,omitempty"`
	SessionVersion int64  `json:"sessionVersion,omitempty"`
}

func NewService(config Config, stores ...Store) *Service {
	var store Store
	if len(stores) > 0 {
		store = stores[0]
	}
	return &Service{config: config, store: store}
}

func (s *Service) Enabled() bool { return s != nil && s.config.Secret != "" }

func (s *Service) AccessTTL() time.Duration {
	if s == nil || s.config.AccessTTL <= 0 {
		return 15 * time.Minute
	}
	return s.config.AccessTTL
}

func (s *Service) RefreshTTL() time.Duration {
	if s == nil || s.config.RefreshTTL <= 0 {
		return 7 * 24 * time.Hour
	}
	return s.config.RefreshTTL
}

func (s *Service) SessionEnabled() bool {
	return s != nil && s.Enabled() && s.config.RefreshSecret != "" && s.store != nil
}

func (s *Service) Issue(userID, email, role string) (string, error) {
	if !s.Enabled() {
		return "", ErrNotConfigured
	}
	now := time.Now().Unix()
	ttl := s.AccessTTL()
	claims := Claims{UserID: userID, Email: email, Role: role, JTI: newJTI(), Issuer: s.config.Issuer, Audience: s.config.Audience, IssuedAt: now, ExpiresAt: time.Now().Add(ttl).Unix()}
	return s.sign(claims, s.config.Secret)
}

type TokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

func (s *Service) IssuePair(ctx context.Context, userID, email, role string) (TokenPair, error) {
	if !s.SessionEnabled() {
		return TokenPair{}, ErrNotConfigured
	}
	version, err := s.sessionVersion(ctx, userID)
	if err != nil {
		return TokenPair{}, err
	}
	pair, err := s.newTokenPair(userID, email, role, version)
	if err != nil {
		return TokenPair{}, err
	}
	issuer, ok := s.store.(interface {
		IssueRefresh(context.Context, string, string, string, int64, time.Duration) error
	})
	if !ok {
		return TokenPair{}, ErrNotConfigured
	}
	if err := issuer.IssueRefresh(ctx, refreshKey(userID), userRevocationKey(userID), pair.RefreshToken, version, s.RefreshTTL()); err != nil {
		return TokenPair{}, err
	}
	return pair, nil
}

func (s *Service) newTokenPair(userID, email, role string, version int64) (TokenPair, error) {
	now := time.Now().Unix()
	claims := Claims{UserID: userID, Email: email, Role: role, JTI: newJTI(), Issuer: s.config.Issuer, Audience: s.config.Audience, IssuedAt: now, ExpiresAt: time.Now().Add(s.AccessTTL()).Unix(), SessionVersion: version}
	access, err := s.sign(claims, s.config.Secret)
	if err != nil {
		return TokenPair{}, err
	}
	refreshClaims := claims
	refreshClaims.Type = "refresh"
	refreshClaims.ExpiresAt = time.Now().Add(s.RefreshTTL()).Unix()
	refresh, err := s.sign(refreshClaims, s.config.RefreshSecret)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *Service) sign(claims Claims, secret string) (string, error) {
	if secret == "" {
		return "", ErrNotConfigured
	}
	header := encodeJSON(map[string]string{"alg": "HS256", "typ": "JWT"})
	payload := encodeJSON(claims)
	unsigned := header + "." + payload
	return unsigned + "." + sign(unsigned, secret), nil
}

func (s *Service) Verify(token string) (Claims, error) {
	return s.verify(token, s.config.Secret, "")
}

func (s *Service) VerifyAccess(ctx context.Context, token string) (Claims, error) {
	claims, err := s.Verify(token)
	if err != nil {
		return claims, err
	}
	if claims.Type == "refresh" {
		return Claims{}, ErrInvalidToken
	}
	if !s.SessionEnabled() {
		return claims, nil
	}
	blacklisted, err := s.isPresent(ctx, blacklistKey(token))
	if err != nil || blacklisted {
		return Claims{}, ErrInvalidToken
	}
	version, err := s.sessionVersion(ctx, claims.UserID)
	if err != nil || claims.SessionVersion != version {
		return Claims{}, ErrInvalidToken
	}
	return claims, nil
}

func (s *Service) verify(token, secret, expectedType string) (Claims, error) {
	if !s.Enabled() {
		return Claims{}, ErrNotConfigured
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrInvalidToken
	}
	var header struct {
		Algorithm string `json:"alg"`
	}
	if err := decodeJSON(parts[0], &header); err != nil || header.Algorithm != "HS256" {
		return Claims{}, ErrInvalidToken
	}
	expected := sign(parts[0]+"."+parts[1], secret)
	expectedBytes, err := base64.RawURLEncoding.DecodeString(expected)
	actual, decodeErr := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || decodeErr != nil || !hmac.Equal(expectedBytes, actual) {
		return Claims{}, ErrInvalidToken
	}
	var claims Claims
	if err := decodeJSON(parts[1], &claims); err != nil || claims.UserID == "" || claims.Issuer != s.config.Issuer || claims.Audience != s.config.Audience || claims.ExpiresAt <= time.Now().Unix() || (expectedType != "" && claims.Type != expectedType) {
		return Claims{}, ErrInvalidToken
	}
	return claims, nil
}

func encodeJSON(value any) string {
	data, _ := json.Marshal(value)
	return base64.RawURLEncoding.EncodeToString(data)
}

func decodeJSON(value string, target any) error {
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func sign(value, secret string) string {
	digest := hmac.New(sha256.New, []byte(secret))
	_, _ = digest.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(digest.Sum(nil))
}

func (s *Service) RefreshTokens(ctx context.Context, token string) (TokenPair, error) {
	if !s.SessionEnabled() {
		return TokenPair{}, ErrNotConfigured
	}
	claims, err := s.verify(token, s.config.RefreshSecret, "refresh")
	if err != nil {
		return TokenPair{}, err
	}
	rotator, ok := s.store.(interface {
		RotateRefresh(context.Context, string, string, string, string, int64, time.Duration) (bool, error)
	})
	if !ok {
		return TokenPair{}, ErrNotConfigured
	}
	next, err := s.newTokenPair(claims.UserID, claims.Email, claims.Role, claims.SessionVersion)
	if err != nil {
		return TokenPair{}, err
	}
	rotated, err := rotator.RotateRefresh(ctx, refreshKey(claims.UserID), userRevocationKey(claims.UserID), token, next.RefreshToken, claims.SessionVersion, s.RefreshTTL())
	if err != nil {
		return TokenPair{}, err
	}
	if !rotated {
		return TokenPair{}, ErrInvalidToken
	}
	return next, nil
}

func (s *Service) Blacklist(ctx context.Context, token string) error {
	if !s.SessionEnabled() {
		return ErrNotConfigured
	}
	ttl := time.Hour
	if claims, err := decodeClaims(token); err == nil {
		remaining := time.Until(time.Unix(claims.ExpiresAt, 0))
		if remaining > ttl {
			ttl = remaining
		}
	}
	return s.store.Set(ctx, blacklistKey(token), "revoked", ttl)
}

func (s *Service) RevokeAllUserTokens(ctx context.Context, userID string) error {
	if !s.SessionEnabled() {
		return ErrNotConfigured
	}
	revoker, ok := s.store.(interface {
		RevokeRefresh(context.Context, string, string) error
	})
	if !ok {
		return ErrNotConfigured
	}
	return revoker.RevokeRefresh(ctx, refreshKey(userID), userRevocationKey(userID))
}

func (s *Service) sessionVersion(ctx context.Context, userID string) (int64, error) {
	value, err := s.store.Get(ctx, userRevocationKey(userID))
	if errors.Is(err, ErrStoreNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if value == "revoked" {
		return 1, nil
	}
	version, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, err
	}
	return version, nil
}

func (s *Service) isPresent(ctx context.Context, key string) (bool, error) {
	_, err := s.store.Get(ctx, key)
	if errors.Is(err, ErrStoreNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func decodeClaims(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrInvalidToken
	}
	var claims Claims
	if err := decodeJSON(parts[1], &claims); err != nil {
		return Claims{}, err
	}
	return claims, nil
}

func refreshKey(userID string) string        { return "refresh_token:" + userID }
func blacklistKey(token string) string       { return "blacklist:" + token }
func userRevocationKey(userID string) string { return "user_tokens:" + userID }

func newJTI() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x", bytes[:])
}

func (c Claims) String() string { return fmt.Sprintf("%s:%s", c.UserID, c.Role) }
