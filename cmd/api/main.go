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
	"github.com/eacm/api-guide-go-migration/internal/post"
	"github.com/eacm/api-guide-go-migration/internal/postgres"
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
	postgresCtx, cancelPostgres := context.WithTimeout(context.Background(), cfg.PostgresTimeout)
	postgresPool, err := postgres.NewPool(postgresCtx, cfg.PostgresURL)
	cancelPostgres()
	if err != nil {
		log.Fatalf("connect PostgreSQL: %v", err)
	}
	defer postgresPool.Close()

	restaurantRepo := restaurant.NewPostgresRepository(postgresPool)
	businessRepo := business.NewPostgresRepository(postgresPool)
	doctorRepo := doctor.NewPostgresRepository(postgresPool)
	marketRepo := market.NewPostgresRepository(postgresPool)
	recipeRepo := recipe.NewPostgresRepository(postgresPool)
	sanctuaryRepo := sanctuary.NewPostgresRepository(postgresPool)
	professionRepo := profession.NewPostgresRepository(postgresPool)
	profileRepo := professionalprofile.NewPostgresRepository(postgresPool)
	postRepo := post.NewPostgresRepository(postgresPool)
	reviewRepo := review.NewPostgresRepository(postgresPool)
	userRepo := user.NewPostgresRepository(postgresPool)
	savedRepo := saved.NewPostgresRepository(postgresPool)
	moderationRepo := moderation.NewPostgresRepository(postgresPool)

	var redisStore *auth.RedisStore
	var cacheInvalidator review.CacheInvalidator
	if cfg.JWTRefreshSecret != "" {
		redisStore = auth.NewRedisStore(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
		defer redisStore.Close()
		cacheInvalidator = review.NewRedisCacheInvalidator(redisStore)
	}

	authService := auth.NewService(auth.Config{
		Secret:        cfg.JWTSecret,
		RefreshSecret: cfg.JWTRefreshSecret,
		Issuer:        cfg.JWTIssuer,
		Audience:      cfg.JWTAudience,
		AccessTTL:     cfg.JWTAccessTTL,
		RefreshTTL:    cfg.JWTRefreshTTL,
	}, redisStore)
	var cacheAdmin httpapi.CacheAdmin
	if redisStore != nil {
		cacheAdmin = redisStore
	}
	var geocoder geocode.Geocoder
	if cfg.GoogleMapsAPIKey != "" {
		geocoder = geocode.NewGoogle(cfg.GoogleMapsAPIKey)
	}

	apiHandler := httpapi.NewHandlerWithCatalogAndReviewAndAuthAndCacheAndGeocoderAndReadCache(
		restaurantRepo, businessRepo, doctorRepo, marketRepo, recipeRepo, professionRepo,
		sanctuaryRepo, profileRepo, postRepo, reviewRepo, userRepo, authService,
		cacheInvalidator, cacheAdmin, geocoder, cfg.ReadCacheEnabled,
	)
	apiHandler = httpapi.WithHealthDependency(apiHandler, "postgres", func(ctx context.Context) error {
		return postgresPool.Ping(ctx)
	})
	if redisStore != nil {
		apiHandler = httpapi.WithHealthDependency(apiHandler, "redis", func(ctx context.Context) error {
			return redisStore.Ping(ctx)
		})
	}
	apiHandler = httpapi.WithSavedRestaurants(apiHandler, savedRepo, restaurantRepo, userRepo, authService)
	apiHandler = httpapi.WithSavedRecipes(apiHandler, savedRepo, recipeRepo, userRepo, authService)
	if cfg.ResetSMTPAddr != "" {
		mailer, err := httpapi.NewSMTPResetMailer(cfg.ResetSMTPAddr, cfg.ResetSMTPFrom)
		if err != nil {
			log.Fatalf("configure password reset mailer: %v", err)
		}
		apiHandler = httpapi.WithPasswordResetMailer(apiHandler, mailer)
	}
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

	log.Printf("PostgreSQL API listening on :%s", cfg.Port)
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
