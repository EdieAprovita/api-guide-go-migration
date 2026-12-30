package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/doctor"
	"github.com/eacm/api-guide-go-migration/internal/geocode"
	"github.com/eacm/api-guide-go-migration/internal/market"
	"github.com/eacm/api-guide-go-migration/internal/post"
	"github.com/eacm/api-guide-go-migration/internal/profession"
	"github.com/eacm/api-guide-go-migration/internal/professionalprofile"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
	"github.com/eacm/api-guide-go-migration/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	handler              http.Handler
	startedAt            time.Time
	restaurants          restaurant.Repository
	businesses           business.Repository
	doctors              doctor.Repository
	markets              market.Repository
	recipes              recipe.Repository
	professions          profession.Repository
	sanctuaries          sanctuary.Repository
	professionalProfiles professionalprofile.Repository
	posts                post.Repository
	reviews              review.Repository
	users                user.Repository
	authService          *auth.Service
	cacheInvalidator     review.CacheInvalidator
	cacheAdmin           CacheAdmin
	cacheReader          CacheReader
	cacheMonitorMu       sync.Mutex
	// Serializes local auth issuance with reset revocation and password consumption.
	resetSessionMu     sync.RWMutex
	cacheMonitorCancel context.CancelFunc
	cacheMonitoring    bool
	geocoder           geocode.Geocoder
	healthDependencies []healthDependency
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.handler.ServeHTTP(w, r)
}

type healthDependency struct {
	name  string
	check func(context.Context) error
}

type AuthDependencies struct {
	Users            user.Repository
	Service          *auth.Service
	CacheInvalidator review.CacheInvalidator
	CacheAdmin       CacheAdmin
	Geocoder         geocode.Geocoder
	ReadCacheEnabled bool
}

type secureCookiesContextKey struct{}

// WithSecureCookies configures cookie security without changing the constructor
// signatures used by existing tests and callers.
func WithSecureCookies(handler http.Handler, secure bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), secureCookiesContextKey{}, secure)
		handler.ServeHTTP(w, r.WithContext(ctx))
	})
}

func WithHealthDependency(handler http.Handler, name string, check func(context.Context) error) http.Handler {
	h, ok := handler.(*Handler)
	if !ok || name == "" || check == nil {
		return handler
	}
	h.healthDependencies = append(h.healthDependencies, healthDependency{name: name, check: check})
	return h
}

type CacheAdmin interface {
	Ping(context.Context) error
	Flush(context.Context) error
	DeleteByPattern(context.Context, string, int) (int, error)
	DeleteByTag(context.Context, string, int) (int, error)
	Stats(context.Context) (auth.CacheStats, error)
}

const dependencyTimeout = 5 * time.Second

func NewHandler(restaurants restaurant.Repository, businesses ...business.Repository) http.Handler {
	var businessRepo business.Repository
	if len(businesses) > 0 {
		businessRepo = businesses[0]
	}
	return newHandler(restaurants, businessRepo, nil, nil, nil)
}

func NewHandlerWithCatalog(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository) http.Handler {
	return newHandler(restaurants, businessRepo, doctorRepo, nil, nil)
}

func NewHandlerWithCatalogAndMarket(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository) http.Handler {
	return newHandler(restaurants, businessRepo, doctorRepo, marketRepo, nil)
}

func NewHandlerWithCatalogAndRecipe(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository) http.Handler {
	return newHandler(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo)
}

func NewHandlerWithCatalogAndProfession(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository) http.Handler {
	return newHandlerWithProfession(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo)
}

func NewHandlerWithCatalogAndSanctuary(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository) http.Handler {
	return newHandlerWithSanctuary(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo)
}

func NewHandlerWithCatalogAndProfessionalProfile(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository, profileRepo professionalprofile.Repository) http.Handler {
	return newHandlerWithProfessionalProfile(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo)
}

func NewHandlerWithCatalogAndPost(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository, profileRepo professionalprofile.Repository, postRepo post.Repository) http.Handler {
	return newHandlerWithPost(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo, postRepo)
}

func NewHandlerWithCatalogAndReview(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository, profileRepo professionalprofile.Repository, postRepo post.Repository, reviewRepo review.Repository) http.Handler {
	return newHandlerWithReview(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo, postRepo, reviewRepo)
}

func NewHandlerWithCatalogAndReviewAndAuth(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository, profileRepo professionalprofile.Repository, postRepo post.Repository, reviewRepo review.Repository, users user.Repository, authService *auth.Service, invalidators ...review.CacheInvalidator) http.Handler {
	var cacheInvalidator review.CacheInvalidator
	if len(invalidators) > 0 {
		cacheInvalidator = invalidators[0]
	}
	return newHandlerWithReview(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo, postRepo, reviewRepo, AuthDependencies{Users: users, Service: authService, CacheInvalidator: cacheInvalidator})
}

func NewHandlerWithCatalogAndReviewAndAuthAndCache(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository, profileRepo professionalprofile.Repository, postRepo post.Repository, reviewRepo review.Repository, users user.Repository, authService *auth.Service, cacheInvalidator review.CacheInvalidator, cacheAdmin CacheAdmin) http.Handler {
	return newHandlerWithReview(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo, postRepo, reviewRepo, AuthDependencies{Users: users, Service: authService, CacheInvalidator: cacheInvalidator, CacheAdmin: cacheAdmin})
}

func NewHandlerWithCatalogAndReviewAndAuthAndCacheAndGeocoder(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository, profileRepo professionalprofile.Repository, postRepo post.Repository, reviewRepo review.Repository, users user.Repository, authService *auth.Service, cacheInvalidator review.CacheInvalidator, cacheAdmin CacheAdmin, geocoder geocode.Geocoder) http.Handler {
	return NewHandlerWithCatalogAndReviewAndAuthAndCacheAndGeocoderAndReadCache(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo, postRepo, reviewRepo, users, authService, cacheInvalidator, cacheAdmin, geocoder, false)
}

func NewHandlerWithCatalogAndReviewAndAuthAndCacheAndGeocoderAndReadCache(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository, profileRepo professionalprofile.Repository, postRepo post.Repository, reviewRepo review.Repository, users user.Repository, authService *auth.Service, cacheInvalidator review.CacheInvalidator, cacheAdmin CacheAdmin, geocoder geocode.Geocoder, readCacheEnabled bool) http.Handler {
	return newHandlerWithReview(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo, postRepo, reviewRepo, AuthDependencies{Users: users, Service: authService, CacheInvalidator: cacheInvalidator, CacheAdmin: cacheAdmin, Geocoder: geocoder, ReadCacheEnabled: readCacheEnabled})
}

func newHandler(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository) http.Handler {
	return newHandlerWithProfession(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, nil)
}

func newHandlerWithProfession(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository) http.Handler {
	return newHandlerWithSanctuary(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, nil)
}

func newHandlerWithSanctuary(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository) http.Handler {
	return newHandlerWithProfessionalProfile(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, nil)
}

func newHandlerWithProfessionalProfile(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository, profileRepo professionalprofile.Repository) http.Handler {
	return newHandlerWithPost(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo, nil)
}

func newHandlerWithPost(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository, profileRepo professionalprofile.Repository, postRepo post.Repository) http.Handler {
	return newHandlerWithReview(restaurants, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo, postRepo, nil)
}

func newHandlerWithReview(restaurants restaurant.Repository, businessRepo business.Repository, doctorRepo doctor.Repository, marketRepo market.Repository, recipeRepo recipe.Repository, professionRepo profession.Repository, sanctuaryRepo sanctuary.Repository, profileRepo professionalprofile.Repository, postRepo post.Repository, reviewRepo review.Repository, authDeps ...AuthDependencies) http.Handler {
	var users user.Repository
	var authService *auth.Service
	var cacheInvalidator review.CacheInvalidator
	var cacheAdmin CacheAdmin
	var cacheReader CacheReader
	var geocoder geocode.Geocoder
	if len(authDeps) > 0 {
		users = authDeps[0].Users
		authService = authDeps[0].Service
		cacheInvalidator = authDeps[0].CacheInvalidator
		cacheAdmin = authDeps[0].CacheAdmin
		if authDeps[0].ReadCacheEnabled {
			if reader, ok := cacheAdmin.(CacheReader); ok {
				cacheReader = reader
			}
		}
		geocoder = authDeps[0].Geocoder
	}
	h := &Handler{startedAt: time.Now(), restaurants: restaurants, businesses: businessRepo, doctors: doctorRepo, markets: marketRepo, recipes: recipeRepo, professions: professionRepo, sanctuaries: sanctuaryRepo, professionalProfiles: profileRepo, posts: postRepo, reviews: reviewRepo, users: users, authService: authService, cacheInvalidator: cacheInvalidator, cacheAdmin: cacheAdmin, cacheReader: cacheReader, geocoder: geocoder}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.health)
	mux.HandleFunc("/health/ready", h.ready)
	mux.HandleFunc("/health/deep", h.deepHealth)
	mux.HandleFunc("/api-docs", h.apiDocs)
	mux.HandleFunc("/api-docs/openapi.yaml", h.apiDocs)
	mux.HandleFunc("/", h.apiRoot)
	mux.HandleFunc("/api/v1", h.apiVersion)
	mux.HandleFunc("/api/v1/users/register", h.registerUser)
	mux.HandleFunc("/api/v1/users/login", h.loginUser)
	mux.HandleFunc("/api/v1/users/profile", h.userProfile)
	mux.HandleFunc("/api/v1/users/profile/", h.updateUserProfileByID)
	mux.HandleFunc("/api/v1/cache/health", h.cacheHealth)
	mux.HandleFunc("/api/v1/cache/", h.cacheAdminRoute)
	mux.HandleFunc("/api/v1/users/forgot-password", h.forgotPassword)
	mux.HandleFunc("/api/v1/users/reset-password", h.resetPassword)
	mux.HandleFunc("/api/v1/users/logout", h.logoutUser)
	mux.HandleFunc("/api/v1/users/", h.userAdminByID)
	mux.HandleFunc("/api/v1/users", h.userCollection)
	mux.HandleFunc("/api/v1/auth/refresh-token", h.refreshToken)
	mux.HandleFunc("/api/v1/auth/logout", h.logout)
	mux.HandleFunc("/api/v1/auth/revoke-all-tokens", h.revokeAllTokens)
	mux.HandleFunc("/api/v1/restaurants", h.createRestaurant)
	mux.HandleFunc("/api/v1/restaurants/search", h.searchRestaurants)
	mux.HandleFunc("/api/v1/restaurants/", h.restaurantByID)
	mux.HandleFunc("/api/v1/businesses/", h.businessByID)
	mux.HandleFunc("/api/v1/businesses", h.businessCollection)
	mux.HandleFunc("/api/v1/doctors/", h.doctorByID)
	mux.HandleFunc("/api/v1/doctors", h.doctorCollection)
	mux.HandleFunc("/api/v1/markets/", h.marketByID)
	mux.HandleFunc("/api/v1/markets", h.marketCollection)
	mux.HandleFunc("/api/v1/recipes/", h.recipeByID)
	mux.HandleFunc("/api/v1/recipes", h.recipeCollection)
	mux.HandleFunc("/api/v1/professions/", h.professionByID)
	mux.HandleFunc("/api/v1/professions", h.professionCollection)
	mux.HandleFunc("/api/v1/sanctuaries/", h.sanctuaryByID)
	mux.HandleFunc("/api/v1/sanctuaries", h.sanctuaryCollection)
	mux.HandleFunc("/api/v1/professionalProfile/", h.professionalProfileByID)
	mux.HandleFunc("/api/v1/professionalProfile", h.professionalProfileCollection)
	mux.HandleFunc("/api/v1/posts", h.createPost)
	mux.HandleFunc("/api/v1/posts/like/", h.likePost)
	mux.HandleFunc("/api/v1/posts/unlike/", h.unlikePost)
	mux.HandleFunc("/api/v1/posts/comment/", h.commentPost)
	mux.HandleFunc("/api/v1/posts/", h.postByID)
	mux.HandleFunc("/api/v1/reviews/", h.reviewByID)
	root := http.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.routeCatalogMutation(w, r) {
			return
		}
		if h.routeCatalogReview(w, r) {
			return
		}
		mux.ServeHTTP(w, r)
	}))
	if h.cacheReader != nil {
		root = h.withReadCache(root)
	}
	h.handler = root
	return h
}

func (h *Handler) professionByID(w http.ResponseWriter, r *http.Request) {
	if collectionPath(r.URL.Path, "/api/v1/professions") {
		h.professionCollection(w, r)
		return
	}
	if h.professions == nil {
		writeError(w, http.StatusNotImplemented, "profession pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/professions/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Profession ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusNotFound, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.professions.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, profession.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Profession not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch profession")
		return
	}
	body, err := json.Marshal(map[string]any{
		"success": true,
		"message": "Profession fetched successfully",
		"data":    item,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable encode response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) reviewByID(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/helpful") {
		h.helpfulVote(w, r)
		return
	}
	if r.Method == http.MethodPut {
		h.updateReview(w, r)
		return
	}
	if r.Method == http.MethodDelete {
		h.deleteReview(w, r)
		return
	}
	if h.reviews == nil {
		writeError(w, http.StatusNotImplemented, "review pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/reviews/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Review ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid review ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.reviews.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, review.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Review not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch review")
		return
	}
	body, err := json.Marshal(map[string]any{
		"success": true,
		"data":    item,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable encode response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) postByID(w http.ResponseWriter, r *http.Request) {
	if collectionPath(r.URL.Path, "/api/v1/posts") {
		h.postCollection(w, r)
		return
	}
	if h.posts == nil {
		writeError(w, http.StatusNotImplemented, "post pilot is not configured")
		return
	}
	if r.Method == http.MethodPut {
		h.updatePost(w, r)
		return
	}
	if r.Method == http.MethodDelete {
		h.deletePost(w, r)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/posts/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Post ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusNotFound, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.posts.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, post.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Post not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch post")
		return
	}
	body, err := json.Marshal(map[string]any{
		"success": true,
		"message": "Post fetched successfully",
		"data":    item,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable encode response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) professionalProfileByID(w http.ResponseWriter, r *http.Request) {
	if collectionPath(r.URL.Path, "/api/v1/professionalProfile") {
		h.professionalProfileCollection(w, r)
		return
	}
	if h.professionalProfiles == nil {
		writeError(w, http.StatusNotImplemented, "professional profile pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/professionalProfile/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Profession Profile ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusNotFound, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.professionalProfiles.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, professionalprofile.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Professional profile not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch professional profile")
		return
	}
	body, err := json.Marshal(map[string]any{
		"success": true,
		"message": "Profession fetched successfully",
		"data":    item,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable encode response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) sanctuaryByID(w http.ResponseWriter, r *http.Request) {
	if collectionPath(r.URL.Path, "/api/v1/sanctuaries") {
		h.sanctuaryCollection(w, r)
		return
	}
	if h.sanctuaries == nil {
		writeError(w, http.StatusNotImplemented, "sanctuary pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/sanctuaries/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Sanctuary ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusNotFound, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.sanctuaries.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, sanctuary.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Sanctuary not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch sanctuary")
		return
	}
	body, err := json.Marshal(map[string]any{
		"success": true,
		"message": "sanctuary fetched successfully",
		"data":    item,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable encode response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) recipeByID(w http.ResponseWriter, r *http.Request) {
	if collectionPath(r.URL.Path, "/api/v1/recipes") {
		h.recipeCollection(w, r)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/reviews/stats") {
		h.recipeReviewStats(w, r)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/reviews") {
		h.recipeReviews(w, r)
		return
	}
	if h.recipes == nil {
		writeError(w, http.StatusNotImplemented, "recipe pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/recipes/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Recipe ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusNotFound, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.recipes.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, recipe.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Recipe not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch recipe")
		return
	}
	body, err := json.Marshal(map[string]any{
		"success": true,
		"message": "Recipe fetched successfully",
		"data":    item,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable encode response")
		return
	}
	etagBytes := sha256.Sum256(body)
	etag := fmt.Sprintf("\"%s\"", hex.EncodeToString(etagBytes[:]))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=60")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) recipeReviewStats(w http.ResponseWriter, r *http.Request) {
	if h.recipes == nil || h.reviews == nil {
		writeError(w, http.StatusNotImplemented, "recipe review stats pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/recipes/"), "/reviews/stats")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Recipe ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if _, err := h.recipes.FindByID(ctx, id); err != nil {
		if errors.Is(err, recipe.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Recipe not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch recipe")
		return
	}
	statsRepo, ok := h.reviews.(review.StatsRepository)
	if !ok {
		writeError(w, http.StatusNotImplemented, "review stats repository is not configured")
		return
	}
	stats, err := statsRepo.GetStats(ctx, "Recipe", id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable fetch recipe review stats")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": stats})
}

func (h *Handler) recipeReviews(w http.ResponseWriter, r *http.Request) {
	if h.recipes == nil || h.reviews == nil {
		writeError(w, http.StatusNotImplemented, "recipe reviews pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/recipes/"), "/reviews")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Recipe ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if _, err := h.recipes.FindByID(ctx, id); err != nil {
		if errors.Is(err, recipe.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Recipe not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch recipe")
		return
	}
	listRepo, ok := h.reviews.(review.ListRepository)
	if !ok {
		writeError(w, http.StatusNotImplemented, "review list repository is not configured")
		return
	}
	page := queryInt(r.URL.Query().Get("page"), 1)
	limit := queryInt(r.URL.Query().Get("limit"), 10)
	var rating *int
	if value := r.URL.Query().Get("rating"); value != "" {
		parsed := queryInt(value, 0)
		rating = &parsed
	}
	result, err := listRepo.ListByEntity(ctx, "Recipe", id, page, limit, rating, r.URL.Query().Get("sort"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable fetch recipe reviews")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": result.Data, "pagination": result.Pagination})
}

func (h *Handler) marketByID(w http.ResponseWriter, r *http.Request) {
	if isMarketCollectionPath(r.URL.Path) {
		h.marketCollection(w, r)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/reviews/stats") {
		h.marketReviewStats(w, r)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/reviews") {
		h.marketReviews(w, r)
		return
	}
	if h.markets == nil {
		writeError(w, http.StatusNotImplemented, "market pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/markets/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Market ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusNotFound, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.markets.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, market.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Market not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to fetch market")
		return
	}
	body, err := json.Marshal(map[string]any{"success": true, "message": "Market fetched successfully", "data": item})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to encode response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) marketReviews(w http.ResponseWriter, r *http.Request) {
	if h.markets == nil || h.reviews == nil {
		writeError(w, http.StatusNotImplemented, "market reviews pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/markets/"), "/reviews")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Market ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if _, err := h.markets.FindByID(ctx, id); err != nil {
		if errors.Is(err, market.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Market not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch market")
		return
	}
	listRepo, ok := h.reviews.(review.ListRepository)
	if !ok {
		writeError(w, http.StatusNotImplemented, "review list repository is not configured")
		return
	}
	page := queryInt(r.URL.Query().Get("page"), 1)
	limit := queryInt(r.URL.Query().Get("limit"), 10)
	var rating *int
	if value := r.URL.Query().Get("rating"); value != "" {
		parsed := queryInt(value, 0)
		rating = &parsed
	}
	sortField := r.URL.Query().Get("sort")
	result, err := listRepo.ListByEntity(ctx, "Market", id, page, limit, rating, sortField)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable fetch market reviews")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": result.Data, "pagination": result.Pagination})
}

func queryInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func (h *Handler) marketReviewStats(w http.ResponseWriter, r *http.Request) {
	if h.markets == nil || h.reviews == nil {
		writeError(w, http.StatusNotImplemented, "market review stats pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/markets/"), "/reviews/stats")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Market ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if _, err := h.markets.FindByID(ctx, id); err != nil {
		if errors.Is(err, market.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Market not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch market")
		return
	}
	statsRepo, ok := h.reviews.(review.StatsRepository)
	if !ok {
		writeError(w, http.StatusNotImplemented, "review stats repository is not configured")
		return
	}
	stats, err := statsRepo.GetStats(ctx, "Market", id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable fetch review stats")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": stats})
}

func (h *Handler) doctorByID(w http.ResponseWriter, r *http.Request) {
	if isDoctorCollectionPath(r.URL.Path) {
		h.doctorCollection(w, r)
		return
	}
	if h.doctors == nil {
		writeError(w, http.StatusNotImplemented, "doctor pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/doctors/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Doctor ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.doctors.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, doctor.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Doctor not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to fetch doctor")
		return
	}
	body, err := json.Marshal(map[string]any{
		"success": true,
		"message": "Doctor fetched successfully",
		"data":    item,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to encode response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) businessByID(w http.ResponseWriter, r *http.Request) {
	if collectionPath(r.URL.Path, "/api/v1/businesses") {
		h.businessCollection(w, r)
		return
	}
	if strings.Contains(r.URL.Path, "/add-review/") || strings.HasSuffix(r.URL.Path, "/reviews") {
		h.createBusinessReview(w, r)
		return
	}
	if r.Method == http.MethodPut {
		h.updateBusiness(w, r)
		return
	}
	if r.Method == http.MethodDelete {
		h.deleteBusiness(w, r)
		return
	}
	if h.businesses == nil {
		writeError(w, http.StatusNotImplemented, "business pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/businesses/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Business ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusNotFound, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.businesses.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, business.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Business not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to fetch business")
		return
	}
	body, err := json.Marshal(map[string]any{
		"success": true,
		"message": "Business fetched successfully",
		"data":    item,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to encode response")
		return
	}
	etagBytes := sha256.Sum256(body)
	etag := fmt.Sprintf("\"%s\"", hex.EncodeToString(etagBytes[:]))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=60")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if err := h.restaurants.Ready(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "service unavailable")
		return
	}
	for _, dependency := range h.healthDependencies {
		if err := dependency.check(ctx); err != nil {
			writeError(w, http.StatusServiceUnavailable, "service unavailable")
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
}

func (h *Handler) deepHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()

	storeConnected := h.restaurants != nil && h.restaurants.Ready(ctx) == nil
	status := "degraded"
	responseStatus := http.StatusServiceUnavailable
	services := make(map[string]bool, len(h.healthDependencies)+1)
	services["postgres"] = storeConnected
	if storeConnected {
		status = "healthy"
		responseStatus = http.StatusOK
	}
	for _, dependency := range h.healthDependencies {
		connected := dependency.check(ctx) == nil
		services[dependency.name] = connected
		if !connected {
			status = "degraded"
			responseStatus = http.StatusServiceUnavailable
		}
	}

	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	minutes := 0
	if !h.startedAt.IsZero() {
		minutes = int(time.Since(h.startedAt) / time.Minute)
	}

	writeJSON(w, responseStatus, map[string]any{
		"status":    status,
		"timestamp": time.Now().UTC().Format(time.RFC3339Nano),
		"uptime":    fmt.Sprintf("%d minutes", minutes),
		"services":  services,
		"memory": map[string]string{
			// runtime.MemStats.Sys is the portable approximation used for the rss contract.
			"rss":       formatMemoryMB(memory.Sys),
			"heapUsed":  formatMemoryMB(memory.HeapAlloc),
			"heapTotal": formatMemoryMB(memory.HeapSys),
		},
	})
}

func formatMemoryMB(bytes uint64) string {
	return fmt.Sprintf("%dMB", (bytes+1024*1024-1)/(1024*1024))
}

type credentials struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

var emailPattern = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)

func (h *Handler) registerUser(w http.ResponseWriter, r *http.Request) {
	h.resetSessionMu.RLock()
	defer h.resetSessionMu.RUnlock()
	if h.users == nil || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "auth pilot is not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var input credentials
	if err := decodeJSONBody(w, r, &input, 2048); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	input.Username = strings.TrimSpace(input.Username)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if !validRegistration(input) {
		writeError(w, http.StatusBadRequest, "invalid registration data")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if _, err := h.users.FindByEmail(ctx, input.Email); err == nil {
		writeError(w, http.StatusBadRequest, "User already exists")
		return
	} else if !errors.Is(err, user.ErrNotFound) {
		writeError(w, http.StatusInternalServerError, "unable to check user")
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to hash password")
		return
	}
	created, err := h.users.Create(ctx, user.User{Username: input.Username, Email: input.Email, Password: string(hashed), Role: "user", IsActive: true})
	if err != nil {
		if errors.Is(err, user.ErrConflict) {
			writeError(w, http.StatusBadRequest, "User already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "unable to create user")
		return
	}
	h.issueAuthResponse(w, r, http.StatusCreated, created)
}

func (h *Handler) loginUser(w http.ResponseWriter, r *http.Request) {
	h.resetSessionMu.RLock()
	defer h.resetSessionMu.RUnlock()
	if h.users == nil || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "auth pilot is not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var input credentials
	if err := decodeJSONBody(w, r, &input, 1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if !emailPattern.MatchString(input.Email) || input.Password == "" {
		writeError(w, http.StatusBadRequest, "invalid credentials")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.users.FindByEmail(ctx, input.Email)
	if err != nil || item.IsDeleted || !item.IsActive || bcrypt.CompareHashAndPassword([]byte(item.Password), []byte(input.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	h.issueAuthResponse(w, r, http.StatusOK, item)
}

func (h *Handler) userProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPut {
		h.updateUserProfile(w, r)
		return
	}
	if h.users == nil || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "auth pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	token := r.Header.Get("Authorization")
	if strings.HasPrefix(token, "Bearer ") {
		token = strings.TrimSpace(strings.TrimPrefix(token, "Bearer "))
	} else if cookie, err := r.Cookie("jwt"); err == nil {
		token = cookie.Value
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	claims, err := h.authService.VerifyAccess(ctx, token)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized to access this route")
		return
	}
	item, err := h.users.FindByID(ctx, claims.UserID)
	if errors.Is(err, user.ErrNotFound) {
		writeError(w, http.StatusNotFound, "User not found")
		return
	}
	if err != nil || item.IsDeleted || !item.IsActive {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	writeJSON(w, http.StatusOK, item.Public())
}

func (h *Handler) issueAuthResponse(w http.ResponseWriter, r *http.Request, status int, item user.User) {
	token, err := h.authService.Issue(item.ID.Hex(), item.Email, item.Role)
	var pair auth.TokenPair
	if h.authService.SessionEnabled() {
		pair, err = h.authService.IssuePair(r.Context(), item.ID.Hex(), item.Email, item.Role)
		if pair.AccessToken != "" {
			token = pair.AccessToken
		}
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to issue access token")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "jwt", Value: token, Path: "/", HttpOnly: true, Secure: secureCookiesForRequest(r) || requestIsHTTPS(r, false), SameSite: http.SameSiteLaxMode, MaxAge: int(h.authService.AccessTTL().Seconds())})
	response := item.Public()
	body := map[string]any{
		"_id":       response.ID.Hex(),
		"username":  response.Username,
		"email":     response.Email,
		"role":      response.Role,
		"isAdmin":   response.IsAdmin,
		"isActive":  response.IsActive,
		"isDeleted": response.IsDeleted,
		"photo":     response.Photo,
		"token":     token,
	}
	if pair.AccessToken != "" {
		body["accessToken"] = pair.AccessToken
		body["refreshToken"] = pair.RefreshToken
	}
	writeJSON(w, status, body)
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, target any, limit int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("request body must contain one JSON value")
	}
	return nil
}

func validRegistration(input credentials) bool {
	if len([]rune(input.Username)) < 2 || len([]rune(input.Username)) > 50 || !emailPattern.MatchString(input.Email) {
		return false
	}
	if _, err := mail.ParseAddress(input.Email); err != nil {
		return false
	}
	if len([]byte(input.Password)) < 8 || len([]byte(input.Password)) > 128 {
		return false
	}
	var lower, upper, digit, special bool
	for _, char := range input.Password {
		switch {
		case char >= 'a' && char <= 'z':
			lower = true
		case char >= 'A' && char <= 'Z':
			upper = true
		case char >= '0' && char <= '9':
			digit = true
		case strings.ContainsRune("@$!%*?&", char):
			special = true
		}
	}
	return lower && upper && digit && special
}

func (h *Handler) restaurantByID(w http.ResponseWriter, r *http.Request) {
	if strings.TrimSuffix(r.URL.Path, "/") == "/api/v1/restaurants/top-rated" {
		h.restaurantTopRated(w, r)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/reviews/stats") {
		h.restaurantReviewStats(w, r)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/reviews") {
		h.restaurantReviews(w, r)
		return
	}
	if r.Method == http.MethodPut {
		h.updateRestaurant(w, r)
		return
	}
	if r.Method == http.MethodDelete {
		h.deleteRestaurant(w, r)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/restaurants/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Restaurant ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := h.restaurants.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, restaurant.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Restaurant not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to fetch restaurant")
		return
	}
	if statsRepo, ok := h.reviews.(review.StatsRepository); ok {
		stats, err := statsRepo.GetStats(ctx, "Restaurant", id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Unable to fetch restaurant review summary")
			return
		}
		item.Rating = stats.AverageRating
		item.NumReviews = stats.TotalReviews
	}
	body, err := json.Marshal(map[string]any{
		"success": true,
		"message": "Restaurant fetched successfully",
		"data":    item,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to encode response")
		return
	}
	etagBytes := sha256.Sum256(body)
	etag := fmt.Sprintf("\"%s\"", hex.EncodeToString(etagBytes[:]))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=60")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) restaurantReviewStats(w http.ResponseWriter, r *http.Request) {
	if h.restaurants == nil || h.reviews == nil {
		writeError(w, http.StatusNotImplemented, "restaurant review stats pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/restaurants/"), "/reviews/stats")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Restaurant ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if _, err := h.restaurants.FindByID(ctx, id); err != nil {
		if errors.Is(err, restaurant.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Restaurant not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch restaurant")
		return
	}
	statsRepo, ok := h.reviews.(review.StatsRepository)
	if !ok {
		writeError(w, http.StatusNotImplemented, "review stats repository is not configured")
		return
	}
	stats, err := statsRepo.GetStats(ctx, "Restaurant", id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable fetch restaurant review stats")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": stats})
}

func (h *Handler) restaurantReviews(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		h.createRestaurantReview(w, r)
		return
	}
	if h.restaurants == nil || h.reviews == nil {
		writeError(w, http.StatusNotImplemented, "restaurant reviews pilot is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/restaurants/"), "/reviews")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Restaurant ID is required")
		return
	}
	if _, err := objectid.ObjectIDFromHex(id); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if _, err := h.restaurants.FindByID(ctx, id); err != nil {
		if errors.Is(err, restaurant.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Restaurant not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable fetch restaurant")
		return
	}
	listRepo, ok := h.reviews.(review.ListRepository)
	if !ok {
		writeError(w, http.StatusNotImplemented, "review list repository is not configured")
		return
	}
	page := queryInt(r.URL.Query().Get("page"), 1)
	limit := queryInt(r.URL.Query().Get("limit"), 10)
	var rating *int
	if value := r.URL.Query().Get("rating"); value != "" {
		parsed := queryInt(value, 0)
		rating = &parsed
	}
	result, err := listRepo.ListByEntity(ctx, "Restaurant", id, page, limit, rating, r.URL.Query().Get("sort"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable fetch restaurant reviews")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": result.Data, "pagination": result.Pagination})
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"success": false, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
