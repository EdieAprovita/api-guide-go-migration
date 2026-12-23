package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/config"
	"github.com/eacm/api-guide-go-migration/internal/doctor"
	"github.com/eacm/api-guide-go-migration/internal/geocode"
	"github.com/eacm/api-guide-go-migration/internal/httpapi"
	"github.com/eacm/api-guide-go-migration/internal/market"
	"github.com/eacm/api-guide-go-migration/internal/moderation"
	"github.com/eacm/api-guide-go-migration/internal/mongodb"
	"github.com/eacm/api-guide-go-migration/internal/post"
	"github.com/eacm/api-guide-go-migration/internal/profession"
	"github.com/eacm/api-guide-go-migration/internal/professionalprofile"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
	"github.com/eacm/api-guide-go-migration/internal/saved"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	root, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mongoClient, err := mongodb.NewClient(cfg.MongoURI, cfg.MongoTimeout)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := mongoClient.Disconnect(ctx); err != nil {
			log.Printf("mongo disconnect: %v", err)
		}
	}()
	var tokenStore auth.Store
	var redisStore *auth.RedisStore
	var cacheInvalidator review.CacheInvalidator
	if cfg.JWTRefreshSecret != "" {
		redisStore = auth.NewRedisStore(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
		pingCtx, cancel := context.WithTimeout(context.Background(), cfg.MongoTimeout)
		err := redisStore.Ping(pingCtx)
		cancel()
		if err != nil {
			log.Fatalf("redis unavailable: %v", err)
		}
		tokenStore = redisStore
		cacheInvalidator = review.NewRedisCacheInvalidator(redisStore)
		defer func() {
			if err := redisStore.Close(); err != nil {
				log.Printf("redis close: %v", err)
			}
		}()
	}

	restaurantRepo := restaurant.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	indexCtx, cancel := context.WithTimeout(context.Background(), cfg.MongoTimeout)
	if err := restaurantRepo.EnsureIndexes(indexCtx); err != nil {
		cancel()
		log.Fatalf("ensure restaurant indexes: %v", err)
	}
	cancel()
	businessRepo := business.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	doctorRepo := doctor.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	marketRepo := market.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	recipeRepo := recipe.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	professionRepo := profession.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	sanctuaryRepo := sanctuary.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	for _, item := range []struct {
		name string
		repo interface{ EnsureIndexes(context.Context) error }
	}{{"business", businessRepo}, {"doctor", doctorRepo}, {"market", marketRepo}, {"profession", professionRepo}, {"sanctuary", sanctuaryRepo}} {
		indexCtx, cancel := context.WithTimeout(context.Background(), cfg.MongoTimeout)
		err := item.repo.EnsureIndexes(indexCtx)
		cancel()
		if err != nil {
			log.Fatalf("ensure %s indexes: %v", item.name, err)
		}
	}
	profileRepo := professionalprofile.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	postRepo := post.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	reviewRepo := review.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	indexCtx, cancel = context.WithTimeout(context.Background(), cfg.MongoTimeout)
	if err := reviewRepo.EnsureIndexes(indexCtx); err != nil {
		cancel()
		log.Fatalf("ensure review indexes: %v", err)
	}
	cancel()
	userRepo := user.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	indexCtx, cancel = context.WithTimeout(context.Background(), cfg.MongoTimeout)
	if err := userRepo.EnsureIndexes(indexCtx); err != nil {
		cancel()
		log.Fatalf("ensure user indexes: %v", err)
	}
	cancel()
	savedRepo := saved.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	indexCtx, cancel = context.WithTimeout(context.Background(), cfg.MongoTimeout)
	if err := savedRepo.EnsureIndexes(indexCtx); err != nil {
		cancel()
		log.Fatalf("ensure saved restaurant indexes: %v", err)
	}
	cancel()
	authService := auth.NewService(auth.Config{Secret: cfg.JWTSecret, RefreshSecret: cfg.JWTRefreshSecret, Issuer: cfg.JWTIssuer, Audience: cfg.JWTAudience, AccessTTL: cfg.JWTAccessTTL, RefreshTTL: cfg.JWTRefreshTTL}, tokenStore)
	var cacheAdmin httpapi.CacheAdmin
	if redisStore != nil {
		cacheAdmin = redisStore
	}
	var geocoder geocode.Geocoder
	if cfg.GoogleMapsAPIKey != "" {
		geocoder = geocode.NewGoogle(cfg.GoogleMapsAPIKey)
	}

	apiHandler := httpapi.WithSavedRecipes(httpapi.WithSavedRestaurants(httpapi.WithSecureCookies(httpapi.NewHandlerWithCatalogAndReviewAndAuthAndCacheAndGeocoderAndReadCache(restaurantRepo, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo, postRepo, reviewRepo, userRepo, authService, cacheInvalidator, cacheAdmin, geocoder, cfg.ReadCacheEnabled), cfg.SecureCookies), savedRepo, restaurantRepo, userRepo, authService), savedRepo, recipeRepo, userRepo, authService)
	if cfg.ResetSMTPAddr != "" {
		resetMailer, err := httpapi.NewSMTPResetMailer(cfg.ResetSMTPAddr, cfg.ResetSMTPFrom)
		if err != nil {
			log.Fatalf("configure local password reset SMTP: %v", err)
		}
		apiHandler = httpapi.WithPasswordResetMailer(apiHandler, resetMailer)
	}
	moderationRepo := moderation.NewMongoRepositoryWithClient(mongoClient, cfg.MongoDatabase)
	indexCtx, cancel = context.WithTimeout(context.Background(), cfg.MongoTimeout)
	if err := moderationRepo.EnsureIndexes(indexCtx); err != nil {
		cancel()
		log.Fatalf("ensure review report indexes: %v", err)
	}
	cancel()
	apiHandler = httpapi.WithReviewReports(apiHandler, moderationRepo, reviewRepo, userRepo, authService)
	secureHandler := httpapi.NewSecurityMiddleware(httpapi.SecurityConfig{
		AllowedOrigins:    cfg.CORSOrigins,
		RequireHTTPS:      cfg.RequireHTTPS,
		TrustProxyHeaders: cfg.TrustProxyHeaders,
		MaxBodyBytes:      cfg.MaxBodyBytes,
		RateLimitMax:      cfg.RateLimitMax,
		RateLimitWindow:   cfg.RateLimitWindow,
	})(apiHandler)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           secureHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownDone := make(chan error, 1)
	go func() {
		<-root.Done()
		shutdownDone <- shutdownHTTPServer(server, cfg.ShutdownTimeout)
	}()

	log.Printf("Go migration pilot listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	if root.Err() != nil {
		if err := <-shutdownDone; err != nil {
			log.Printf("http shutdown: %v", err)
		}
	}
}

func shutdownHTTPServer(server *http.Server, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return server.Shutdown(ctx)
}
