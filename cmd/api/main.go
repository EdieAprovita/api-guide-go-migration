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
	"github.com/eacm/api-guide-go-migration/internal/mongodb"
	"github.com/eacm/api-guide-go-migration/internal/post"
	"github.com/eacm/api-guide-go-migration/internal/profession"
	"github.com/eacm/api-guide-go-migration/internal/professionalprofile"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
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
	authService := auth.NewService(auth.Config{Secret: cfg.JWTSecret, RefreshSecret: cfg.JWTRefreshSecret, Issuer: cfg.JWTIssuer, Audience: cfg.JWTAudience, AccessTTL: cfg.JWTAccessTTL, RefreshTTL: cfg.JWTRefreshTTL}, tokenStore)
	var cacheAdmin httpapi.CacheAdmin
	if redisStore != nil {
		cacheAdmin = redisStore
	}
	var geocoder geocode.Geocoder
	if cfg.GoogleMapsAPIKey != "" {
		geocoder = geocode.NewGoogle(cfg.GoogleMapsAPIKey)
	}

	apiHandler := httpapi.WithSecureCookies(httpapi.NewHandlerWithCatalogAndReviewAndAuthAndCacheAndGeocoderAndReadCache(restaurantRepo, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo, sanctuaryRepo, profileRepo, postRepo, reviewRepo, userRepo, authService, cacheInvalidator, cacheAdmin, geocoder, cfg.ReadCacheEnabled), cfg.SecureCookies)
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

	go func() {
		<-root.Done()
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("http shutdown: %v", err)
		}
	}()

	log.Printf("Go migration pilot listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
